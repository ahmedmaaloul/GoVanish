package config

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	ServerPort string `mapstructure:"SERVER_PORT"`
	RedisAddr  string `mapstructure:"REDIS_ADDR"`
	RedisPass  string `mapstructure:"REDIS_PASS"`
	RedisDB    int    `mapstructure:"REDIS_DB"`
	UploadPath string `mapstructure:"UPLOAD_PATH"`
}

func LoadConfig() (*Config, error) {
	viper.SetDefault("SERVER_PORT", "8080")
	viper.SetDefault("REDIS_ADDR", "localhost:6379")
	viper.SetDefault("REDIS_PASS", "")
	viper.SetDefault("REDIS_DB", 0)
	viper.SetDefault("UPLOAD_PATH", "./uploads")

	viper.AutomaticEnv() // Read from env variables

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	log.Printf("Config loaded: Port=%s, UploadPath=%s", config.ServerPort, config.UploadPath)
	return &config, nil
}
