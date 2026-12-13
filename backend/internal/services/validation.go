// Package services contains the business rules of the API.
package services

import (
	"net/mail"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // embeds time zones, so America/New_York works on any server
	"unicode"
	"unicode/utf8"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

// centerLocation is the time zone of the center (Etna, Ohio).
var centerLocation = mustLoadLocation("America/New_York")

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// ValidationError lists the invalid fields of a request, with a message
// for each one that can be shown to the parent.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return "invalid input" }

// validator collects field errors.
type validator struct {
	fields map[string]string
}

func newValidator() *validator {
	return &validator{fields: map[string]string{}}
}

// add records the first error of a field.
func (v *validator) add(field, message string) {
	if _, exists := v.fields[field]; !exists {
		v.fields[field] = message
	}
}

// err returns a *ValidationError when at least one field is invalid.
func (v *validator) err() error {
	if len(v.fields) == 0 {
		return nil
	}
	return &ValidationError{Fields: v.fields}
}

func (v *validator) requiredText(field, value string, minLen, maxLen int, label string) {
	n := utf8.RuneCountInString(value)
	switch {
	case n == 0:
		v.add(field, "Please enter "+label+".")
	case n < minLen || n > maxLen:
		v.add(field, "Please enter "+label+" between "+itoa(minLen)+" and "+itoa(maxLen)+" characters.")
	}
}

// singleLine refuses line breaks and other control characters in a field
// meant to hold one line (a name). Such a value ends up in e-mail headers.
func (v *validator) singleLine(field, value string) {
	for _, r := range value {
		if unicode.IsControl(r) {
			v.add(field, "Please use a single line, without special characters.")
			return
		}
	}
}

func (v *validator) optionalText(field, value string, maxLen int) {
	if utf8.RuneCountInString(value) > maxLen {
		v.add(field, "Please keep this under "+itoa(maxLen)+" characters.")
	}
}

func (v *validator) email(field, value string) {
	if value == "" {
		v.add(field, "Please enter your email address.")
		return
	}
	if !isValidEmail(value) {
		v.add(field, "Please enter a valid email address.")
	}
}

func (v *validator) phone(field, value string, required bool) {
	if value == "" {
		if required {
			v.add(field, "Please enter your phone number.")
		}
		return
	}
	if !isValidPhone(value) {
		v.add(field, "Please enter a valid phone number.")
	}
}

// upcomingDate parses a "YYYY-MM-DD" date that must fall between today
// (in the center's time zone) and maxYears from now.
func (v *validator) upcomingDate(field, raw string, now time.Time, maxYears int, missing string) models.Date {
	if raw == "" {
		v.add(field, missing)
		return models.Date{}
	}
	d, err := models.ParseDate(raw)
	if err != nil {
		v.add(field, "Please choose a valid date.")
		return models.Date{}
	}
	today := models.DateIn(now, centerLocation)
	switch {
	case d.Before(today):
		v.add(field, "Please choose a date from today onward.")
	case today.AddYears(maxYears).Before(d):
		v.add(field, "Please choose a date within the next "+itoa(12*maxYears)+" months.")
	}
	return d
}

func isValidEmail(value string) bool {
	if len(value) > 254 {
		return false
	}
	addr, err := mail.ParseAddress(value)
	// Reject forms like "Name <a@b.com>": only a bare address is accepted.
	if err != nil || addr.Address != value {
		return false
	}
	at := strings.LastIndex(value, "@")
	return strings.Contains(value[at+1:], ".")
}

// isValidPhone accepts 10 to 15 digits, with spaces, +, (, ), - and . as separators.
func isValidPhone(value string) bool {
	digits := 0
	for _, r := range value {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case strings.ContainsRune(" +()-.", r):
		default:
			return false
		}
	}
	return digits >= 10 && digits <= 15
}

// clean removes leading and trailing spaces.
func clean(s string) string { return strings.TrimSpace(s) }

// optional returns nil for an empty string, so the column stays NULL.
func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func itoa(n int) string { return strconv.Itoa(n) }
