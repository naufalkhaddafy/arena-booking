package models

import (
	"time"

	"gorm.io/gorm"
)

type Court struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"type:varchar(100);not null" json:"name"`
	VenueID   uint           `gorm:"not null" json:"venue_id"`
	Price     float64        `gorm:"type:decimal(10,2);not null" json:"price"`
	Bookings  []Booking      `gorm:"foreignKey:CourtID" json:"bookings,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type CourtCreate struct {
	Name    string  `json:"name" validate:"required"`
	VenueID uint    `json:"venue_id" validate:"required"`
	Price   float64 `json:"price" validate:"required,min=0"`
}
