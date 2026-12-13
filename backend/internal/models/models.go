// Package models defines the data structures shared by every layer.
// Each struct matches one table of migrations/00001_create_initial_schema.sql.
package models

import "time"

// TourStatus is the state of a tour request.
type TourStatus string

const (
	TourPending   TourStatus = "pending"
	TourConfirmed TourStatus = "confirmed"
	TourDeclined  TourStatus = "declined"
)

// Valid reports whether s is a known tour status.
func (s TourStatus) Valid() bool {
	return s == TourPending || s == TourConfirmed || s == TourDeclined
}

// PreferredTime is the part of the day a parent prefers for a tour.
type PreferredTime string

const (
	TimeMorning      PreferredTime = "morning"
	TimeAfternoon    PreferredTime = "afternoon"
	TimeNoPreference PreferredTime = "no_preference"
)

// Valid reports whether p is a known preferred time.
func (p PreferredTime) Valid() bool {
	return p == TimeMorning || p == TimeAfternoon || p == TimeNoPreference
}

// RequestStatus is the state of an enrollment inquiry or a contact message.
type RequestStatus string

const (
	RequestNew     RequestStatus = "new"
	RequestHandled RequestStatus = "handled"
)

// Valid reports whether s is a known request status.
func (s RequestStatus) Valid() bool {
	return s == RequestNew || s == RequestHandled
}

// ReviewStatus is the moderation state of a review.
type ReviewStatus string

const (
	ReviewPending  ReviewStatus = "pending"
	ReviewApproved ReviewStatus = "approved"
	ReviewRejected ReviewStatus = "rejected"
)

// Valid reports whether s is a known review status.
func (s ReviewStatus) Valid() bool {
	return s == ReviewPending || s == ReviewApproved || s == ReviewRejected
}

// Program is one of the programs offered by the center.
type Program string

const (
	ProgramInfant            Program = "infant"
	ProgramToddler           Program = "toddler"
	ProgramPreschool         Program = "preschool"
	ProgramSchoolAge         Program = "school_age"
	ProgramBeforeAfterSchool Program = "before_after_school"
	ProgramSummerCamp        Program = "summer_camp"
)

// Valid reports whether p is a known program.
func (p Program) Valid() bool {
	switch p {
	case ProgramInfant, ProgramToddler, ProgramPreschool,
		ProgramSchoolAge, ProgramBeforeAfterSchool, ProgramSummerCamp:
		return true
	}
	return false
}

// MaxChildAgeMonths is the oldest age accepted for an enrollment (18 years).
const MaxChildAgeMonths = 216

// TourRequest is a row of tour_requests.
type TourRequest struct {
	ID            int64         `json:"id"`
	ParentName    string        `json:"parent_name"`
	Email         string        `json:"email"`
	Phone         string        `json:"phone"`
	PreferredDate Date          `json:"preferred_date"`
	PreferredTime PreferredTime `json:"preferred_time"`
	Message       *string       `json:"message"`
	Status        TourStatus    `json:"status"`
	ConfirmedAt   *time.Time    `json:"confirmed_at"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
}

// EnrollmentInquiry is a row of enrollment_inquiries.
type EnrollmentInquiry struct {
	ID               int64         `json:"id"`
	ParentName       string        `json:"parent_name"`
	Email            string        `json:"email"`
	Phone            string        `json:"phone"`
	ChildFirstName   string        `json:"child_first_name"`
	ChildAgeMonths   int           `json:"child_age_months"`
	Program          Program       `json:"program"`
	DesiredStartDate Date          `json:"desired_start_date"`
	Message          *string       `json:"message"`
	Status           RequestStatus `json:"status"`
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
}

// ContactMessage is a row of contact_messages.
type ContactMessage struct {
	ID        int64         `json:"id"`
	Name      string        `json:"name"`
	Email     string        `json:"email"`
	Phone     *string       `json:"phone"`
	Message   string        `json:"message"`
	Status    RequestStatus `json:"status"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

// Review is a row of reviews.
type Review struct {
	ID         int64        `json:"id"`
	AuthorName string       `json:"author_name"`
	Rating     int          `json:"rating"`
	Comment    string       `json:"comment"`
	Status     ReviewStatus `json:"status"`
	CreatedAt  time.Time    `json:"created_at"`
	UpdatedAt  time.Time    `json:"updated_at"`
}

// AdminUser is a row of admin_users. The password hash never leaves the API.
type AdminUser struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// AdminSession is a row of admin_sessions. Only the token hash is stored.
type AdminSession struct {
	ID          int64     `json:"-"`
	TokenHash   []byte    `json:"-"`
	AdminUserID int64     `json:"-"`
	ExpiresAt   time.Time `json:"expires_at"`
	CreatedAt   time.Time `json:"-"`
	UpdatedAt   time.Time `json:"-"`
}
