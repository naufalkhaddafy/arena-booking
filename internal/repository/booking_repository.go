package repository

import (
	"arena-sports/internal/models"
	"time"

	"gorm.io/gorm"
)

type BookingRepository interface {
	CreateBooking(booking *models.Booking) error
	FindByUserID(userID uint) ([]models.Booking, error)
	CheckConflict(courtID uint, start, end time.Time) (bool, error)
}

type bookingRepository struct {
	db *gorm.DB
}

func NewBookingRepository(db *gorm.DB) BookingRepository {
	return &bookingRepository{db}
}

func (r *bookingRepository) CreateBooking(booking *models.Booking) error {
	return r.db.Create(booking).Error
}

func (r *bookingRepository) FindByUserID(userID uint) ([]models.Booking, error) {
	var bookings []models.Booking
	err := r.db.Where("user_id = ?", userID).Order("start_time desc").Find(&bookings).Error
	return bookings, err
}

func (r *bookingRepository) CheckConflict(courtID uint, start, end time.Time) (bool, error) {
	var count int64
	err := r.db.Model(&models.Booking{}).
		Where("court_id = ?", courtID).
		Where("status = ?", "confirmed").
		Where("start_time < ? AND end_time > ?", end, start).
		Count(&count).Error

	return count > 0, err
}
