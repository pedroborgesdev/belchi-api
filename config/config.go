package config

import (
	"os"

	"github.com/joho/godotenv"

	"erp/logger"
)

type Config struct {
	HTTPPort string

	DBHOST    string
	DBPORT    string
	DBUSER    string
	DBNAME    string
	DBPWD     string
	DBSSLMODE string

	UploadPath string
}

var AppConfig Config

func LoadAppConfig() error {

	err := godotenv.Load()
	if err != nil {
		logger.Log("DEBUG", "Error on read .env file", []logger.LogDetail{
			{Key: "Error", Value: err.Error()},
		})
	}

	AppConfig = Config{
		HTTPPort: getEnvStr("HTTPPort", "9090"),

		DBHOST:    getEnvStr("DBHOST", "localhost"),
		DBPORT:    getEnvStr("DBPORT", "5432"),
		DBUSER:    getEnvStr("DBUSER", "postgres"),
		DBNAME:    getEnvStr("DBNAME", "bellchi"),
		DBPWD:     getEnvStr("DBPWD", "s1ea021274"),
		DBSSLMODE: getEnvStr("DBSSLMODE", "disable"),

		UploadPath: getEnvStr("UploadPath", "uploads/"),
	}

	logger.Log("ENV", "Defined environment variables", []logger.LogDetail{
		{Key: "HTTPPort", Value: AppConfig.HTTPPort},
		{Key: "DBHOST", Value: AppConfig.DBHOST},
		{Key: "DBPORT", Value: AppConfig.DBPORT},
		{Key: "DBUSER", Value: AppConfig.DBUSER},
		{Key: "DBNAME", Value: AppConfig.DBNAME},
		{Key: "DBPWD", Value: AppConfig.DBPWD},
		{Key: "DBSSLMODE", Value: AppConfig.DBSSLMODE},
	})
	return nil
}

func getEnvStr(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
