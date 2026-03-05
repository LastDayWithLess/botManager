package models

import "time"

type ManagerDTO struct {
	UserID      int64
	Username    string
	IsActive    bool
	IsAvailable bool
}

type Manager struct {
	ID          int
	UserID      int64
	Username    string
	IsActive    bool
	IsAvailable bool
	AddedAt     time.Time
}

type RegistrationStates struct {
	UserID   int64
	State    int
	Username string
	FullName string
	Company  string
	Position string
	Phone    string
}

type UserDTO struct {
	UserID   int64
	Username string
	FullName string
	Company  string
	Position string
	Phone    string
}

type User struct {
	ID           int
	UserID       int64
	Username     string
	FullName     string
	Company      string
	Position     string
	Phone        string
	RegisteredAt time.Time
	Status       string
}
