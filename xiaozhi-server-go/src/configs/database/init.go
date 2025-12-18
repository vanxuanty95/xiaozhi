package database

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"xiaozhi-server-go/src/configs"
	"xiaozhi-server-go/src/models"

	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	xiaozhi_utils "xiaozhi-server-go/src/core/utils"

	gorm_logger "gorm.io/gorm/logger"
)

const (
	SystemConfigID = 1 // Unique ID for system configuration
	ModuleConfigID = 1 // Unique ID for module configuration
	ServerConfigID = 1 // Unique ID for server configuration
	ServerStatusID = 1 // Unique ID for server status
)

type DBLogger struct {
	logger *xiaozhi_utils.Logger
}

func (l *DBLogger) LogMode(level gorm_logger.LogLevel) gorm_logger.Interface {
	return &DBLogger{
		logger: l.logger,
	}
}

func (l *DBLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	l.logger.Info(msg, data...)
}

func (l *DBLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	l.logger.Warn(msg, data...)
}

func (l *DBLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	l.logger.Error(msg, data...)
}

func (l *DBLogger) Trace(
	ctx context.Context,
	begin time.Time,
	fc func() (sql string, rowsAffected int64),
	err error,
) {
	sql, rows := fc()
	elapsed := time.Since(begin)
	if err != nil {
		if strings.Contains(err.Error(), "record not found") {
			// Ignore record not found error
			return
		}
		l.logger.Error("sql trace error: %v", map[string]interface{}{
			"sql":     sql,
			"rows":    rows,
			"elapsed": elapsed,
			"err":     err,
		})
	} else {
		l.logger.Debug("sql trace: %v", map[string]interface{}{
			"sql":     sql,
			"rows":    rows,
			"elapsed": elapsed,
		})
	}
}

var (
	DB       *gorm.DB
	dbLogger *xiaozhi_utils.Logger
	dbType   string
)

func GetDB() *gorm.DB {
	if DB == nil {
		panic("Database not initialized, please call InitDB() first")
	}
	return DB
}

// GetTxDB gets a new transaction DB (requires manual Commit or Rollback)
func GetTxDB() *gorm.DB {
	if DB == nil {
		panic("Database not initialized, please call InitDB() first")
	}
	return DB.Begin()
}

// InitDB initializes database type and connects
func InitDB() (*gorm.DB, string, error) {
	var (
		db  *gorm.DB
		err error
	)

	dbURL := os.Getenv("DATABASE_URL")

	// MySQL: DATABASE_URL = mysql://user:pass@host:port/db (or mysqlx://)
	if dbURL != "" && (strings.HasPrefix(dbURL, "mysql://") || strings.HasPrefix(dbURL, "mysqlx://")) {
		dsn, err := parseMySQLURL(dbURL)
		if err != nil {
			return nil, "", fmt.Errorf("failed to parse MySQL connection string: %w", err)
		}
		dbType = "mysql"
		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err != nil {
			return nil, "", fmt.Errorf("failed to connect to MySQL database: %w", err)
		}
	} else {
		// Default to SQLite
		dbType = "sqlite"

		// Determine database path from environment variables or use defaults
		// Priority: DATABASE_PATH > DATA_DIR/config.db > /app/data/config.db (k8s) > ./config.db (local)
		path := getDatabasePath()
		fmt.Printf("Using SQLite database at: %s\n", path)

		// Ensure the directory exists
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return nil, "", fmt.Errorf("failed to create database directory: %w", err)
		}

		db, err = gorm.Open(sqlite.Open(path))
		if err != nil {
			return nil, "", fmt.Errorf("failed to connect to SQLite database: %w", err)
		}
	}

	// Auto-migrate all tables
	if err := migrateTables(db); err != nil {
		return nil, dbType, err
	}

	DB = db
	NewServerConfigDB(db)

	// Configure GORM logger to show SQL queries in debug mode
	// This will help debug conversation saving issues
	if dbLogger != nil {
		DB.Logger = &DBLogger{logger: dbLogger}
	}

	return db, dbType, nil
}

// parseMySQLURL parses MySQL connection URL and returns DSN string
// Supports formats: mysql://user:password@host:port/database
func parseMySQLURL(url string) (string, error) {
	// Remove mysql:// or mysqlx:// prefix
	url = strings.TrimPrefix(url, "mysql://")
	url = strings.TrimPrefix(url, "mysqlx://")

	// Parse user:password@host:port/database
	parts := strings.Split(url, "@")
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid MySQL URL format")
	}

	userPass := parts[0]
	hostDB := parts[1]

	// Parse user:password
	var user, password string
	if strings.Contains(userPass, ":") {
		up := strings.Split(userPass, ":")
		user = up[0]
		password = strings.Join(up[1:], ":") // Handle passwords with colons
	} else {
		user = userPass
		password = ""
	}

	// Parse host:port/database
	var host, port, database string
	var query string
	if strings.Contains(hostDB, "/") {
		hd := strings.Split(hostDB, "/")
		database = hd[1]
		// Strip optional query string from database name, if present.
		if strings.Contains(database, "?") {
			parts := strings.SplitN(database, "?", 2)
			database = parts[0]
			query = parts[1]
		}
		hostPort := hd[0]

		if strings.Contains(hostPort, ":") {
			hp := strings.Split(hostPort, ":")
			host = hp[0]
			port = hp[1]
		} else {
			host = hostPort
			port = "3306"
		}
	} else {
		// No database specified, use default
		if strings.Contains(hostDB, ":") {
			hp := strings.Split(hostDB, ":")
			host = hp[0]
			port = hp[1]
		} else {
			host = hostDB
			port = "3306"
		}
		database = "xiaozhi"
	}

	// Build DSN: user:password@tcp(host:port)/database?charset=utf8mb4&parseTime=True&loc=Local
	defaultParams := "charset=utf8mb4&parseTime=True&loc=Local"
	if query != "" {
		// Keep user's query string, but also ensure required defaults exist.
		// We just append defaults if they aren't already present.
		q := query
		if !strings.Contains(strings.ToLower(q), "charset=") {
			q = q + "&charset=utf8mb4"
		}
		if !strings.Contains(strings.ToLower(q), "parsetime=") {
			q = q + "&parseTime=True"
		}
		if !strings.Contains(strings.ToLower(q), "loc=") {
			q = q + "&loc=Local"
		}
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?%s", user, password, host, port, database, q)
		return dsn, nil
	}
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?%s", user, password, host, port, database, defaultParams)
	return dsn, nil
}

// getDatabasePath determines the database file path from environment variables or defaults
func getDatabasePath() string {
	// 1. Check DATABASE_PATH environment variable (most explicit)
	if dbPath := os.Getenv("DATABASE_PATH"); dbPath != "" {
		return dbPath
	}

	// 2. Check DATABASE_URL environment variable (parse sqlite:// format)
	if dbURL := os.Getenv("DATABASE_URL"); dbURL != "" {
		// Handle sqlite:///path/to/db format
		if strings.HasPrefix(dbURL, "sqlite://") {
			path := strings.TrimPrefix(dbURL, "sqlite://")
			// Remove leading slash if present (sqlite:///app/data -> /app/data)
			if strings.HasPrefix(path, "/") {
				return path
			}
			return "/" + path
		}
		// If it's already a path, use it directly
		return dbURL
	}

	// 3. Check DATA_DIR environment variable
	if dataDir := os.Getenv("DATA_DIR"); dataDir != "" {
		return filepath.Join(dataDir, "config.db")
	}

	// 4. Default to /app/data/config.db for k8s deployments
	// Check if /app/data directory exists (indicates k8s environment)
	if _, err := os.Stat("/app/data"); err == nil {
		return "/app/data/config.db"
	}

	// 5. Fall back to ./config.db for local development
	return "./config.db"
}

func SetLogger(logger *xiaozhi_utils.Logger) {
	dbLogger = logger
	DB.Logger = &DBLogger{logger: logger}

	var version string
	if dbType == "mysql" {
		DB.Raw("SELECT VERSION()").Scan(&version)
		logger.Info("MySQL database connected successfully, version: %s", version)
	} else {
		DB.Raw("SELECT sqlite_version()").Scan(&version)
		logger.Info("SQLite database connected successfully, version: %s", version)
	}
}

// migrateTables auto-migrates model table structures
func migrateTables(db *gorm.DB) error {
	err := db.AutoMigrate(
		&models.LLMConfig{},
		&models.TTSConfig{},
		&models.ASRConfig{},
		&models.VLLLMConfig{},
		&models.User{},
		&models.Agent{},
		&models.AgentDialog{},
		&models.Device{},
		&models.AuthClient{},
		&models.ServerStatus{},
		&models.ServiceCredential{},
		&models.TrustedContact{},
	)
	return err
}

// InsertDefaultConfigIfNeeded inserts default configuration on first startup
func InsertDefaultConfigIfNeeded(db *gorm.DB) error {
	config := configs.Cfg
	if err := InitProviders(db, config); err != nil {
		return fmt.Errorf("failed to initialize provider configuration: %v", err)
	}
	if err := InitAdminUser(db, config); err != nil {
		return fmt.Errorf("failed to initialize admin user: %v", err)
	}
	return nil
}
