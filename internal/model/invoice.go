package model

import "time"

type Invoice struct {
	ID           int64
	SessionID    int64
	TotalMinutes int
	AvgHeartRate float64
	DistanceKm   float64
	AlertsCount  int
	TotalAmount  float64
	CreatedAt    time.Time
}
