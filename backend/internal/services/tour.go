package services

import (
	"context"
	"fmt"
	"time"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

// TourStore saves tour requests. The repository implements it.
type TourStore interface {
	CreateTour(ctx context.Context, tour *models.TourRequest) error
}

// TourInput is the tour request form sent by a parent.
type TourInput struct {
	Honeypot
	ParentName    string `json:"parent_name"`
	Email         string `json:"email"`
	Phone         string `json:"phone"`
	PreferredDate string `json:"preferred_date"`
	PreferredTime string `json:"preferred_time"`
	Message       string `json:"message"`
}

// TourService handles tour requests.
type TourService struct {
	store  TourStore
	notify Notifier
	now    func() time.Time
}

// NewTourService returns a TourService saving to store and telling notify.
func NewTourService(store TourStore, notify Notifier) *TourService {
	return &TourService{store: store, notify: notify, now: time.Now}
}

// Create validates a tour request and saves it as pending.
// A tour is never confirmed automatically: the owner confirms it later.
func (s *TourService) Create(ctx context.Context, in TourInput) (*models.TourRequest, error) {
	tour, err := s.validate(in)
	if err != nil {
		return nil, err
	}
	if err := s.store.CreateTour(ctx, tour); err != nil {
		return nil, fmt.Errorf("create tour request: %w", err)
	}
	if s.notify != nil {
		s.notify.TourCreated(ctx, tour)
	}
	return tour, nil
}

func (s *TourService) validate(in TourInput) (*models.TourRequest, error) {
	v := newValidator()

	parentName := clean(in.ParentName)
	email := clean(in.Email)
	phone := clean(in.Phone)
	message := clean(in.Message)

	v.requiredText("parent_name", parentName, 2, 100, "your name")
	v.singleLine("parent_name", parentName)
	v.email("email", email)
	v.phone("phone", phone, true)
	v.optionalText("message", message, 1000)

	preferredTime := models.PreferredTime(clean(in.PreferredTime))
	if preferredTime == "" {
		preferredTime = models.TimeNoPreference
	}
	if !preferredTime.Valid() {
		v.add("preferred_time", "Please choose morning, afternoon or no preference.")
	}

	preferredDate := v.upcomingDate("preferred_date", clean(in.PreferredDate), s.now(), 1,
		"Please choose a date for your visit.")

	if err := v.err(); err != nil {
		return nil, err
	}
	return &models.TourRequest{
		ParentName:    parentName,
		Email:         email,
		Phone:         phone,
		PreferredDate: preferredDate,
		PreferredTime: preferredTime,
		Message:       optional(message),
		Status:        models.TourPending,
	}, nil
}
