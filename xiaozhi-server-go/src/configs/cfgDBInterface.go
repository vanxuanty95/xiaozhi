package configs

import (
	"gorm.io/gorm"
)

type ConfigDBInterface interface {
	GetDB() *gorm.DB
	InitServerConfig(cfgStr string) error
	UpdateServerConfig(cfgStr string) error
	LoadServerConfig() (string, error)
	LoadProviderData(providerType string, userID uint) map[string]string
	LoadMCPConfig() (string, error)
	UpdateMCPConfig(mcpConfig string) error
}
