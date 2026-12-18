package models

import "time"

type Link struct {
	Code         string `gorm:"primaryKey"`
	TargetURL    string
	RedirectMode string
	StatusCode   int
	DelaySeconds int
	Message      string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
