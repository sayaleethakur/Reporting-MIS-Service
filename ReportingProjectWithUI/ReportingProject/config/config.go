package config

import (
	"fmt"
	"path/filepath"
	"runtime"

	"github.com/spf13/viper"
)

// Configurations holds all environment configurations for the Reporting Service.
type Configurations struct {
	LogLevel string      `json:"logLevel"`
	Postgres PostgresCfg `mapstructure:"postgres"`
	App      AppCfg      `mapstructure:"app"`
}

// PostgresCfg defines connection fields for PostgreSQL database pool.
type PostgresCfg struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	Database string `json:"database"`
	SSLMode  string `json:"sslMode"`
}

// AppCfg defines global settings for HTTP server.
type AppCfg struct {
	Port string `json:"port"`
}

var Config *Configurations

// GetConfig reads config.json from local data folder or etc/config depending on environment.
func GetConfig() Configurations {
	if Config != nil {
		return *Config
	}

	var configPath string

	_, b, _, _ := runtime.Caller(0)
	basepath := filepath.Dir(b)

	// if os.Getenv("GO_ENV") != "local" {
	// 	configPath = "/etc/config"
	// } else {
	// }
	configPath = filepath.Join(basepath, "data")

	viper.AddConfigPath(configPath)
	viper.SetConfigName("config")
	viper.SetConfigType("json")

	readErr := viper.ReadInConfig()
	if readErr != nil {
		fmt.Printf("[ERROR] parsing JSON config file: %s\n", readErr.Error())
	}

	var configJson Configurations

	unmarshalErr := viper.Unmarshal(&configJson)
	if unmarshalErr != nil {
		fmt.Printf("[ERROR] unmarshal JSON config: %s\n", unmarshalErr.Error())
	}

	Config = &configJson

	return configJson
}
