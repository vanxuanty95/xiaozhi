// @title Xiaozhi Server API Documentation
// @version 1.0
// @description Xiaozhi server, including OTA and Vision interfaces
// @host localhost:8080
// @BasePath /api
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"xiaozhi-server-go/src/configs"
	"xiaozhi-server-go/src/configs/database"
	"xiaozhi-server-go/src/core/auth"
	"xiaozhi-server-go/src/core/auth/store"
	"xiaozhi-server-go/src/core/pool"
	"xiaozhi-server-go/src/core/transport"
	"xiaozhi-server-go/src/core/transport/websocket"
	"xiaozhi-server-go/src/core/utils"
	_ "xiaozhi-server-go/src/docs"
	"xiaozhi-server-go/src/httpsvr/ota"
	"xiaozhi-server-go/src/httpsvr/vision"
	"xiaozhi-server-go/src/task"

	cfg "xiaozhi-server-go/src/httpsvr/webapi"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/static"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	// Import all providers to ensure init functions are called
	_ "xiaozhi-server-go/src/core/providers/asr/deepgram"
	_ "xiaozhi-server-go/src/core/providers/asr/doubao"
	_ "xiaozhi-server-go/src/core/providers/asr/gosherpa"
	_ "xiaozhi-server-go/src/core/providers/asr/stepfun"
	_ "xiaozhi-server-go/src/core/providers/llm/coze"
	_ "xiaozhi-server-go/src/core/providers/llm/doubao"
	_ "xiaozhi-server-go/src/core/providers/llm/ollama"
	_ "xiaozhi-server-go/src/core/providers/llm/openai"
	_ "xiaozhi-server-go/src/core/providers/tts/deepgram"
	_ "xiaozhi-server-go/src/core/providers/tts/doubao"
	_ "xiaozhi-server-go/src/core/providers/tts/edge"
	_ "xiaozhi-server-go/src/core/providers/tts/gosherpa"
	_ "xiaozhi-server-go/src/core/providers/vlllm/ollama"
	_ "xiaozhi-server-go/src/core/providers/vlllm/openai"

	"github.com/gin-gonic/gin"
	"golang.org/x/sync/errgroup"
)

func LoadConfigAndLogger() (*configs.Config, *utils.Logger, error) {
	// Load .env file
	err := godotenv.Load()
	if err != nil {
		fmt.Println(".env file not found, using system environment variables")
	}

	// Initialize database connection
	_, _, err = database.InitDB()
	if err != nil {
		fmt.Printf("Database connection failed: %v\n", err)
	}
	// Load configuration, default use .config.yaml
	config, configPath, err := configs.LoadConfig(database.GetServerConfigDB())
	if err != nil {
		return nil, nil, err
	}

	// Initialize logging system
	logger, err := utils.NewLogger((*utils.LogCfg)(&config.Log))
	if err != nil {
		return nil, nil, err
	}
	logger.Info("[Log] [Initialize %s] Success", configPath)
	utils.DefaultLogger = logger
	logger.Info("Logging system initialized successfully, level:%s config file path: %s", config.Log.LogLevel, configPath)

	database.SetLogger(logger)
	//database.InsertDefaultConfigIfNeeded(database.GetDB())

	return config, logger, nil
}

// initAuthManager initializes authentication manager
func initAuthManager(config *configs.Config, logger *utils.Logger) (*auth.AuthManager, error) {

	// Create storage configuration
	storeConfig := &store.StoreConfig{
		Type:     config.Server.Auth.Store.Type,
		ExpiryHr: config.Server.Auth.Store.Expiry,
		Config:   make(map[string]interface{}),
	}

	// Create authentication manager
	authManager, err := auth.NewAuthManager(storeConfig, logger)
	if err != nil {
		return nil, fmt.Errorf("Failed to initialize authentication manager: %v", err)
	}

	return authManager, nil
}

func StartTransportServer(
	config *configs.Config,
	logger *utils.Logger,
	authManager *auth.AuthManager,
	g *errgroup.Group,
	groupCtx context.Context,
) (*transport.TransportManager, error) {
	// Initialize resource pool manager
	poolManager, err := pool.NewPoolManager(config, logger)
	if err != nil {
		logger.Error(fmt.Sprintf("Failed to initialize resource pool manager: %v", err))
		return nil, fmt.Errorf("Failed to initialize resource pool manager: %v", err)
	}

	// Initialize task manager
	taskMgr := task.NewTaskManager(task.ResourceConfig{
		MaxWorkers:        12,
		MaxTasksPerClient: 20,
	})
	taskMgr.Start()

	// Create transport manager
	transportManager := transport.NewTransportManager(config, logger)

	// Create connection handler factory
	handlerFactory := transport.NewDefaultConnectionHandlerFactory(
		config,
		poolManager,
		taskMgr,
		logger,
	)

	// Enable different transport layers based on configuration
	enabledTransports := make([]string, 0)

	// Check WebSocket transport layer configuration
	if config.Transport.WebSocket.Enabled {
		wsTransport := websocket.NewWebSocketTransport(config, logger)
		wsTransport.SetConnectionHandler(handlerFactory)
		transportManager.RegisterTransport("websocket", wsTransport)
		enabledTransports = append(enabledTransports, "WebSocket")
		logger.Debug("WebSocket transport layer registered")
	}

	if len(enabledTransports) == 0 {
		return nil, fmt.Errorf("No transport layer enabled")
	}

	logger.Info("[Transport] [Enabled %v]", enabledTransports)

	// Start transport layer service
	g.Go(func() error {
		// Listen for close signal
		go func() {
			<-groupCtx.Done()
			logger.Info("Received close signal, starting to close all transport layers...")
			if err := transportManager.StopAll(); err != nil {
				logger.Error("Failed to close transport layers: %v", err)
			} else {
				logger.Info("All transport layers closed gracefully")
			}
		}()

		// Use transport manager to start service
		if err := transportManager.StartAll(groupCtx); err != nil {
			if groupCtx.Err() != nil {
				return nil // Normal shutdown
			}
			logger.Error("Transport layer failed to run %v", err)
			return err
		}
		return nil
	})

	logger.Debug("Transport layer service started successfully")
	return transportManager, nil
}

func StartHttpServer(
	config *configs.Config,
	logger *utils.Logger,
	g *errgroup.Group,
	groupCtx context.Context,
) (*http.Server, error) {
	// Initialize Gin engine
	if config.Log.LogLevel == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.Default()
	router.SetTrustedProxies([]string{"0.0.0.0"})

	// Configure global CORS middleware
	corsConfig := cors.Config{
		AllowOrigins: []string{"*"}, // Should specify specific domain in production
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Accept",
			"Authorization",
			"X-Requested-With",
			"Cache-Control",
			"X-File-Name",
			"client-id",
			"device-id",
		},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}
	// Apply global CORS middleware
	router.Use(cors.New(corsConfig))

	logger.Debug("Global CORS middleware configured, supports OPTIONS preflight requests")

	// All API routes are mounted under /api prefix
	apiGroup := router.Group("/api")

	// Static resource service, frontend accesses /web/xxx
	router.Use(static.Serve("/", static.LocalFile("./web", true)))

	// History route fallback, only handles GET requests under /web
	router.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		if strings.HasPrefix(path, "/api") || strings.HasPrefix(path, "/swagger") {
			c.JSON(404, gin.H{"error": "api Not found"})
			return
		}

		c.File("./web/index.html")
	})

	// Start OTA service
	otaService := ota.NewDefaultOTAService(config.Web.Websocket)
	if err := otaService.Start(groupCtx, router, apiGroup); err != nil {
		logger.Error("OTA service failed to start", err)
		return nil, err
	}

	// Start Vision service
	visionService, err := vision.NewDefaultVisionService(config, logger)
	if err != nil {
		logger.Error("Vision service failed to initialize %v", err)
		return nil, err
	}
	if err := visionService.Start(groupCtx, router, apiGroup); err != nil {
		logger.Error("Vision service failed to start %v", err)
		return nil, err
	}

	cfgServer, err := cfg.NewDefaultAdminService(config, logger)
	if err != nil {
		logger.Error("Admin service failed to initialize %v", err)
		return nil, err
	}
	if err := cfgServer.Start(groupCtx, router, apiGroup); err != nil {
		logger.Error("Admin service failed to start %v", err)
		return nil, err
	}

	userServer, err := cfg.NewDefaultUserService(config, logger)
	if err != nil {
		logger.Error("User service failed to initialize %v", err)
		return nil, err
	}
	if err := userServer.Start(groupCtx, router, apiGroup); err != nil {
		logger.Error("User service failed to start %v", err)
		return nil, err
	}

	// YouTube MP3 streaming endpoint for MP3-only devices (e.g. ESP32 Helix MP3 decoder).
	ytStreamService, err := cfg.NewYouTubeStreamService(config, logger)
	if err != nil {
		logger.Error("YouTube stream service failed to initialize %v", err)
		return nil, err
	}
	if err := ytStreamService.Start(groupCtx, router, apiGroup); err != nil {
		logger.Error("YouTube stream service failed to start %v", err)
		return nil, err
	}

	// Device music HTTP backend: /stream_pcm + /audio/*
	musicBackendService, err := cfg.NewMusicBackendService(config, logger)
	if err != nil {
		logger.Error("Music backend service failed to initialize %v", err)
		return nil, err
	}
	if err := musicBackendService.Start(groupCtx, router, apiGroup); err != nil {
		logger.Error("Music backend service failed to start %v", err)
		return nil, err
	}

	// Start system configuration service
	systemConfigService := cfg.NewSystemConfigService(logger, database.GetDB())
	systemConfigService.RegisterRoutes(apiGroup)

	// HTTP Server (supports graceful shutdown)
	httpServer := &http.Server{
		Addr:    ":" + strconv.Itoa(config.Web.Port),
		Handler: router,
	}

	// Register Swagger documentation routes
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	g.Go(func() error {
		logger.Info("Gin service started, access address: http://localhost:%d", config.Web.Port)

		// Listen for close signal in a separate goroutine
		go func() {
			<-groupCtx.Done()

			// Create shutdown timeout context
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()

			if err := httpServer.Shutdown(shutdownCtx); err != nil {
				logger.Error("HTTP service failed to close %v", err)
			} else {
				logger.Info("HTTP service closed gracefully")
			}
		}()

		// ListenAndServe returns ErrServerClosed when closed normally
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("HTTP service failed to start %v", err)
			return err
		}
		return nil
	})

	return httpServer, nil
}

func GracefulShutdown(cancel context.CancelFunc, logger *utils.Logger, g *errgroup.Group) {
	// Listen for system signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigChan)

	// Wait for signal
	sig := <-sigChan
	logger.Info("Received system signal: %v, starting graceful shutdown", sig)

	// Cancel context, notify all services to start closing
	cancel()

	// Wait for all services to close, set timeout protection
	done := make(chan error, 1)
	go func() {
		done <- g.Wait()
	}()

	select {
	case err := <-done:
		if err != nil {
			logger.Error("Error occurred during service shutdown %v", err)
			os.Exit(1)
		}
		logger.Info("All services closed gracefully")
	case <-time.After(15 * time.Second):
		logger.Error("Service shutdown timeout, forcing exit")
		os.Exit(1)
	}
}

func startServices(
	config *configs.Config,
	logger *utils.Logger,
	authManager *auth.AuthManager,
	g *errgroup.Group,
	groupCtx context.Context,
) error {
	// Start transport layer service
	if _, err := StartTransportServer(config, logger, authManager, g, groupCtx); err != nil {
		return fmt.Errorf("Failed to start transport layer service: %w", err)
	}

	// Start HTTP service
	if _, err := StartHttpServer(config, logger, g, groupCtx); err != nil {
		return fmt.Errorf("Failed to start HTTP service: %w", err)
	}

	return nil
}

func main() {
	// Load configuration and initialize logging system
	config, logger, err := LoadConfigAndLogger()
	if err != nil {
		fmt.Println("Failed to load configuration or initialize logging system:", err)
		os.Exit(1)
	}

	// Initialize authentication manager
	authManager, err := initAuthManager(config, logger)
	if err != nil {
		logger.Error("Failed to initialize authentication manager:", err)
		os.Exit(1)
	}

	// Create cancellable context
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Use errgroup to manage two services
	g, groupCtx := errgroup.WithContext(ctx)

	// Start all services
	if err := startServices(config, logger, authManager, g, groupCtx); err != nil {
		logger.Error("Failed to start services:%v", err)
		cancel()
		os.Exit(1)
	}

	// Start graceful shutdown handler
	GracefulShutdown(cancel, logger, g)

	// Close authentication manager
	if authManager != nil {
		authManager.Close()
	}

	logger.Info("Program exited successfully")
	logger.Close()
}
