package models

import (
	"time"

	"gorm.io/gorm"
)

type Booking struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	UserID     uint           `gorm:"not null" json:"user_id"`
	CourtID    uint           `gorm:"not null" json:"court_id"`
	StartTime  time.Time      `gorm:"not null" json:"start_time"`
	EndTime    time.Time      `gorm:"not null" json:"end_time"`
	TotalPrice float64        `gorm:"type:decimal(10,2);not null" json:"total_price"`
	Status     string         `gorm:"type:varchar(20);default:'confirmed'" json:"status"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

type BookingCreate struct {
	CourtID   uint      `json:"court_id" validate:"required"`
	StartTime time.Time `json:"start_time" validate:"required"`
	EndTime   time.Time `json:"end_time" validate:"required,gtfield=StartTime"`
}
