package user

import "time"

// internal/user/model.go
type User struct {
	ID        uint    `gorm:"primaryKey"`
	Email     string  `gorm:"uniqueIndex;not null;size:100"`
	Password  string  `gorm:"not null"`
	FullName  string  `gorm:"not null;size:50"`
	Phone     *string `gorm:"size:20"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
