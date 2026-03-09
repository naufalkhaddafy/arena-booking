package repository

import (
	"arena-sports/internal/models"

	"gorm.io/gorm"
)

type VenueRepository interface {
	CreateVenue(venue *models.Venue) error
	FindAll(page, limit int) ([]models.Venue, int64, error)
	FindByID(id uint) (*models.Venue, error)
}

type venueRepository struct {
	db *gorm.DB
}

func NewVenueRepository(db *gorm.DB) VenueRepository {
	return &venueRepository{db}
}

func (r *venueRepository) CreateVenue(venue *models.Venue) error {
	return r.db.Create(venue).Error
}

func (r *venueRepository) FindAll(page, limit int) ([]models.Venue, int64, error) {
	var venues []models.Venue
	var total int64

	offset := (page - 1) * limit

	r.db.Model(&models.Venue{}).Count(&total)

	err := r.db.Preload("Courts").Limit(limit).Offset(offset).Find(&venues).Error
	if err != nil {
		return nil, 0, err
	}

	return venues, total, nil
}

func (r *venueRepository) FindByID(id uint) (*models.Venue, error) {
	var venue models.Venue
	err := r.db.Preload("Courts").First(&venue, id).Error
	if err != nil {
		return nil, err
	}
	return &venue, nil
}
