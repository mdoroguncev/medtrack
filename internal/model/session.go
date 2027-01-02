package model

import "time"

type MonitoringSession struct {
	ID        int64
	UserID    int64
	DeviceID  int64
	Status    string
	StartedAt time.Time
	EndedAt   *time.Time
	CreatedAt time.Time
}

const SessionActive = "active"
const SessionCompleted = "completed"
const SessionCanceled = "cancelled"
