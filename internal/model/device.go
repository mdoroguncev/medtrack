package model

import "time"

type Device struct {
	ID        int64
	Serial    string
	Model     string
	Status    string
	CreatedAt time.Time
}

const DeviceAvailable = "available"
const DeviceInUse = "in_use"
const DeviceMaintenance = "maintenance"
