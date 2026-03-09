package repository

import (
	"arena-sports/internal/models"

	"gorm.io/gorm"
)

type CourtRepository interface {
	CreateCourt(court *models.Court) error
	FindByVenueID(venueID uint) ([]models.Court, error)
	FindByID(id uint) (*models.Court, error)
}

type courtRepository struct {
	db *gorm.DB
}

func NewCourtRepository(db *gorm.DB) CourtRepository {
	return &courtRepository{db}
}

func (r *courtRepository) CreateCourt(court *models.Court) error {
	return r.db.Create(court).Error
}

func (r *courtRepository) FindByVenueID(venueID uint) ([]models.Court, error) {
	var courts []models.Court
	err := r.db.Where("venue_id = ?", venueID).Find(&courts).Error
	return courts, err
}

func (r *courtRepository) FindByID(id uint) (*models.Court, error) {
	var court models.Court
	err := r.db.First(&court, id).Error
	if err != nil {
		return nil, err
	}
	return &court, nil
}
