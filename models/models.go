package models

import (
	"time"

	"gorm.io/gorm"
)

type QueryLog struct {
	gorm.Model
	Query      string
	DurationMs float64
	ExecutedAt time.Time
}
