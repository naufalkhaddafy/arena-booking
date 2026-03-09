package services

import (
	"arena-sports/internal/models"
	"arena-sports/internal/repository"
	"errors"
)

type BookingService interface {
	CreateBooking(userID uint, req models.BookingCreate) (*models.Booking, error)
	ListUserBookings(userID uint) ([]models.Booking, error)
}

type bookingService struct {
	bookingRepo repository.BookingRepository
	courtRepo   repository.CourtRepository
}

func NewBookingService(bookingRepo repository.BookingRepository, courtRepo repository.CourtRepository) BookingService {
	return &bookingService{bookingRepo, courtRepo}
}

func (s *bookingService) CreateBooking(userID uint, req models.BookingCreate) (*models.Booking, error) {
	court, err := s.courtRepo.FindByID(req.CourtID)
	if err != nil {
		return nil, errors.New("court not found")
	}

	conflict, err := s.bookingRepo.CheckConflict(req.CourtID, req.StartTime, req.EndTime)
	if err != nil {
		return nil, errors.New("database error checking conflict")
	}
	if conflict {
		return nil, errors.New("court is already booked for this time slot")
	}

	durationHours := req.EndTime.Sub(req.StartTime).Hours()
	if durationHours <= 0 {
		return nil, errors.New("end time must be after start time")
	}
	totalPrice := court.Price * durationHours

	booking := models.Booking{
		UserID:     userID,
		CourtID:    req.CourtID,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
		TotalPrice: totalPrice,
		Status:     "confirmed",
	}

	err = s.bookingRepo.CreateBooking(&booking)
	return &booking, err
}

func (s *bookingService) ListUserBookings(userID uint) ([]models.Booking, error) {
	return s.bookingRepo.FindByUserID(userID)
}
