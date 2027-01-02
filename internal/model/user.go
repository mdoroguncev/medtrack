package model

import "time"

type User struct {
	ID           int64
	Email        string
	PasswordHash string
	FullName     string
	Role         string
	CreatedAt    time.Time
}

const RoleUser = "user"
const RoleAdmin = "admin"
