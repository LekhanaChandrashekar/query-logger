package main

import (
	"query-logger/agent"
	"query-logger/config"
	"query-logger/models"
)

func main() {
	config.ConnectDatabase()

	config.DB.AutoMigrate(&models.QueryLog{})

	agent.RunAndLog("SELECT * FROM query_logs")
	agent.RunAndLog("SELECT * FROM query_logs WHERE duration_ms > 0")
}
