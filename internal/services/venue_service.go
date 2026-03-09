package services

import (
	"arena-sports/internal/models"
	"arena-sports/internal/repository"
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type VenueService interface {
	CreateVenue(req models.VenueCreate) (*models.Venue, error)
	ListVenues(page, limit int) ([]models.Venue, int64, error)
	GetVenue(id uint) (*models.Venue, error)
	CreateCourt(req models.CourtCreate) (*models.Court, error)
	ListCourtsByVenue(venueID uint) ([]models.Court, error)
}

type venueService struct {
	venueRepo repository.VenueRepository
	courtRepo repository.CourtRepository
	redis     *redis.Client
}

func NewVenueService(venueRepo repository.VenueRepository, courtRepo repository.CourtRepository, redis *redis.Client) VenueService {
	return &venueService{venueRepo, courtRepo, redis}
}

func (s *venueService) CreateVenue(req models.VenueCreate) (*models.Venue, error) {
	venue := models.Venue{
		Name:        req.Name,
		Description: req.Description,
		Location:    req.Location,
	}

	err := s.venueRepo.CreateVenue(&venue)
	if err == nil {
		s.redis.FlushAll(context.Background()) // Invalidate cache
	}
	return &venue, err
}

func (s *venueService) ListVenues(page, limit int) ([]models.Venue, int64, error) {
	cacheKey := "venues:page:" + strconv.Itoa(page) + ":limit:" + strconv.Itoa(limit)
	
	cachedData, err := s.redis.Get(context.Background(), cacheKey).Result()
	if err == nil {
		var result struct {
			Venues []models.Venue `json:"venues"`
			Total  int64          `json:"total"`
		}
		if json.Unmarshal([]byte(cachedData), &result) == nil {
			return result.Venues, result.Total, nil
		}
	}

	venues, total, err := s.venueRepo.FindAll(page, limit)
	if err != nil {
		return nil, 0, err
	}

	resultToCache := struct {
		Venues []models.Venue `json:"venues"`
		Total  int64          `json:"total"`
	}{
		Venues: venues,
		Total:  total,
	}

	if cacheBytes, err := json.Marshal(resultToCache); err == nil {
		s.redis.Set(context.Background(), cacheKey, cacheBytes, 10*time.Minute)
	}

	return venues, total, nil
}

func (s *venueService) GetVenue(id uint) (*models.Venue, error) {
	return s.venueRepo.FindByID(id)
}

func (s *venueService) CreateCourt(req models.CourtCreate) (*models.Court, error) {
	court := models.Court{
		Name:    req.Name,
		VenueID: req.VenueID,
		Price:   req.Price,
	}
	err := s.courtRepo.CreateCourt(&court)
	return &court, err
}

func (s *venueService) ListCourtsByVenue(venueID uint) ([]models.Court, error) {
	return s.courtRepo.FindByVenueID(venueID)
}
