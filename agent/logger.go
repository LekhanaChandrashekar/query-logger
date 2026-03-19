package agent

import (
	"fmt"
	"time"

	"query-logger/config"
	"query-logger/models"
)

func RunAndLog(query string) {
	start := time.Now()

	var results []map[string]interface{}
	config.DB.Raw(query).Scan(&results)

	duration := time.Since(start).Seconds() * 1000

	log := models.QueryLog{
		Query:      query,
		DurationMs: duration,
		ExecutedAt: time.Now(),
	}

	config.DB.Create(&log)

	fmt.Println("Query:", query)
	fmt.Printf("Duration: %.2f ms\n", duration)
	fmt.Println("Results:", results)
	fmt.Println("Log saved to database! ")
	fmt.Println("----------------------------")
}
