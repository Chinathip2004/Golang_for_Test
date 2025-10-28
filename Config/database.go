package Config

import (
	"fmt"

	"gorm.io/gorm"
)

var DB *gorm.DB

type DBConfig struct {
	Host string
	Port int

	DBName string
}



func BuildDBConfig() *DBConfig {
	dbConfig := DBConfig{
		Host:   "127.0.0.1",
		Port:   1433,
		DBName: "fisrtgolang",
	}
	return &dbConfig
}

func DbURL(dbConfig *DBConfig) string {
	return fmt.Sprintf(
		"sqlserver://localhost:1433?database=firstgolang&integratedSecurity=true",
		dbConfig.Host,
		dbConfig.Port,
		dbConfig.DBName,
	)
}
