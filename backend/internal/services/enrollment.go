package services

import (
	"context"
	"fmt"
	"time"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

// EnrollmentStore saves enrollment inquiries. The repository implements it.
type EnrollmentStore interface {
	CreateEnrollment(ctx context.Context, e *models.EnrollmentInquiry) error
}

// EnrollmentInput is the enrollment inquiry form sent by a parent.
// Only the minimum about the child is collected: first name and age.
type EnrollmentInput struct {
	Honeypot
	ParentName       string `json:"parent_name"`
	Email            string `json:"email"`
	Phone            string `json:"phone"`
	ChildFirstName   string `json:"child_first_name"`
	ChildAgeMonths   *int   `json:"child_age_months"` // pointer: tells "missing" from 0
	Program          string `json:"program"`
	DesiredStartDate string `json:"desired_start_date"`
	Message          string `json:"message"`
}

// EnrollmentService handles enrollment inquiries.
type EnrollmentService struct {
	store  EnrollmentStore
	notify Notifier
	now    func() time.Time
}

// NewEnrollmentService returns an EnrollmentService saving to store and telling notify.
func NewEnrollmentService(store EnrollmentStore, notify Notifier) *EnrollmentService {
	return &EnrollmentService{store: store, notify: notify, now: time.Now}
}

// Create validates an enrollment inquiry and saves it with the status "new".
func (s *EnrollmentService) Create(ctx context.Context, in EnrollmentInput) (*models.EnrollmentInquiry, error) {
	v := newValidator()

	parentName := clean(in.ParentName)
	email := clean(in.Email)
	phone := clean(in.Phone)
	childFirstName := clean(in.ChildFirstName)
	program := models.Program(clean(in.Program))
	message := clean(in.Message)

	v.requiredText("parent_name", parentName, 2, 100, "your name")
	v.singleLine("parent_name", parentName)
	v.email("email", email)
	v.phone("phone", phone, true)
	v.requiredText("child_first_name", childFirstName, 1, 50, "your child's first name")
	v.singleLine("child_first_name", childFirstName)
	v.optionalText("message", message, 1000)

	switch {
	case in.ChildAgeMonths == nil:
		v.add("child_age_months", "Please select your child's age.")
	case *in.ChildAgeMonths < 0 || *in.ChildAgeMonths > models.MaxChildAgeMonths:
		v.add("child_age_months", "Please select a valid age.")
	}

	if program == "" {
		v.add("program", "Please choose a program.")
	} else if !program.Valid() {
		v.add("program", "Please choose one of our programs.")
	}

	startDate := v.upcomingDate("desired_start_date", clean(in.DesiredStartDate), s.now(), 2,
		"Please choose a start date.")

	if err := v.err(); err != nil {
		return nil, err
	}

	inquiry := &models.EnrollmentInquiry{
		ParentName:       parentName,
		Email:            email,
		Phone:            phone,
		ChildFirstName:   childFirstName,
		ChildAgeMonths:   *in.ChildAgeMonths,
		Program:          program,
		DesiredStartDate: startDate,
		Message:          optional(message),
		Status:           models.RequestNew,
	}
	if err := s.store.CreateEnrollment(ctx, inquiry); err != nil {
		return nil, fmt.Errorf("create enrollment inquiry: %w", err)
	}
	if s.notify != nil {
		s.notify.EnrollmentCreated(ctx, inquiry)
	}
	return inquiry, nil
}
