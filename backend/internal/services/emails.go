package services

import (
	"fmt"
	"strings"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

// The e-mails are plain text, written in English for the parents and the owner.
//
// Confirmations to parents never repeat the free text they typed (message):
// otherwise a spammer could enter a victim's address and an advert, and
// make the site send the advert. They only repeat the first name and the
// values chosen from lists (date, program).

const (
	longDate  = "Monday, January 2, 2006"
	shortTime = "3:04 PM"
)

type email struct {
	Subject string
	Text    string
}

// ---------- tour requests ----------

func tourOwnerEmail(t *models.TourRequest) email {
	var b strings.Builder
	b.WriteString("New tour request from the website.\n\n")
	field(&b, "Parent", t.ParentName)
	field(&b, "Email", t.Email)
	field(&b, "Phone", t.Phone)
	field(&b, "Preferred date", t.PreferredDate.Format(longDate))
	field(&b, "Preferred time", preferredTimeNames[t.PreferredTime])
	freeText(&b, "Message", t.Message)
	b.WriteString("\nReply to this email to contact the parent directly.\n")
	b.WriteString("The visit is not booked until you confirm a date with the parent.\n")
	return email{Subject: "New tour request – " + t.ParentName, Text: b.String()}
}

func tourParentEmail(t *models.TourRequest) email {
	when := t.PreferredDate.Format(longDate)
	if t.PreferredTime != models.TimeNoPreference {
		when += " (" + strings.ToLower(preferredTimeNames[t.PreferredTime]) + ")"
	}

	var b strings.Builder
	greeting(&b, t.ParentName)
	b.WriteString("Thank you for your interest in " + centerName + "!\n\n")
	b.WriteString("We received your request to visit on " + when + ".\n")
	b.WriteString("This date is not confirmed yet: we will contact you shortly to agree\n")
	b.WriteString("on a time that works for both of us.\n")
	footer(&b)
	return email{Subject: "We received your tour request – " + centerName, Text: b.String()}
}

// tourConfirmedEmail gives the parent the visit the owner confirmed, in
// Ohio time. ok is false for a tour without a confirmed date.
func tourConfirmedEmail(t *models.TourRequest) (e email, ok bool) {
	if t.ConfirmedAt == nil {
		return email{}, false
	}
	at := t.ConfirmedAt.In(centerLocation)
	day, hour := at.Format(longDate), at.Format(shortTime)

	var b strings.Builder
	greeting(&b, t.ParentName)
	b.WriteString("Good news: your visit to " + centerName + " is confirmed.\n\n")
	field(&b, "Date", day)
	field(&b, "Time", hour+" (Ohio time)")
	field(&b, "Address", centerAddress)
	b.WriteString("\nWe look forward to meeting you! If this time no longer works for you,\n")
	b.WriteString("just let us know.\n")
	footer(&b)
	return email{Subject: "Your visit is confirmed – " + day + " at " + hour, Text: b.String()}, true
}

// ---------- enrollment inquiries ----------

func enrollmentOwnerEmail(e *models.EnrollmentInquiry) email {
	program := programNames[e.Program]
	if ages, ok := programAges[e.Program]; ok {
		program += " (" + ages + ")"
	}

	var b strings.Builder
	b.WriteString("New enrollment inquiry from the website.\n\n")
	field(&b, "Parent", e.ParentName)
	field(&b, "Email", e.Email)
	field(&b, "Phone", e.Phone)
	field(&b, "Child", e.ChildFirstName+", "+formatAge(e.ChildAgeMonths))
	field(&b, "Program", program)
	field(&b, "Desired start", e.DesiredStartDate.Format(longDate))
	freeText(&b, "Message", e.Message)
	b.WriteString("\nReply to this email to contact the parent directly.\n")
	return email{
		Subject: fmt.Sprintf("New enrollment inquiry – %s (%s)", e.ChildFirstName, programNames[e.Program]),
		Text:    b.String(),
	}
}

func enrollmentParentEmail(e *models.EnrollmentInquiry) email {
	var b strings.Builder
	greeting(&b, e.ParentName)
	b.WriteString("Thank you for considering " + centerName + " for " + e.ChildFirstName + "!\n\n")
	b.WriteString("We received your inquiry for our " + programNames[e.Program] + " program, with a desired\n")
	b.WriteString("start date of " + e.DesiredStartDate.Format(longDate) + ". We will contact you shortly to\n")
	b.WriteString("talk about the next steps.\n")
	footer(&b)
	return email{Subject: "We received your enrollment inquiry – " + centerName, Text: b.String()}
}

// ---------- contact messages ----------

func contactOwnerEmail(m *models.ContactMessage) email {
	phone := "not provided"
	if m.Phone != nil {
		phone = *m.Phone
	}

	var b strings.Builder
	b.WriteString("New message from the website.\n\n")
	field(&b, "Name", m.Name)
	field(&b, "Email", m.Email)
	field(&b, "Phone", phone)
	freeText(&b, "Message", &m.Message)
	b.WriteString("\nReply to this email to answer " + firstName(m.Name) + " directly.\n")
	return email{Subject: "New message from the website – " + m.Name, Text: b.String()}
}

func contactSenderEmail(m *models.ContactMessage) email {
	var b strings.Builder
	greeting(&b, m.Name)
	b.WriteString("Thank you for contacting " + centerName + "!\n")
	b.WriteString("We received your message and will get back to you shortly.\n")
	footer(&b)
	return email{Subject: "We received your message – " + centerName, Text: b.String()}
}

// ---------- reviews ----------

func reviewOwnerEmail(r *models.Review) email {
	var b strings.Builder
	b.WriteString("A new review was posted on the website:\n\n")
	field(&b, "Name", r.AuthorName)
	field(&b, "Rating", fmt.Sprintf("%s (%d/5)", stars(r.Rating), r.Rating))
	freeText(&b, "Review", &r.Comment)
	b.WriteString("\nIt will appear on the website only after you approve it in the admin area.\n")
	return email{
		Subject: fmt.Sprintf("New review to approve – %d %s from %s", r.Rating, plural(r.Rating, "star"), r.AuthorName),
		Text:    b.String(),
	}
}

// ---------- shared pieces ----------

// field writes an aligned "Label:  value" line.
func field(b *strings.Builder, label, value string) {
	fmt.Fprintf(b, "%-16s %s\n", label+":", value)
}

// freeText writes a multi-line value under its label.
func freeText(b *strings.Builder, label string, value *string) {
	text := "(none)"
	if value != nil && *value != "" {
		text = *value
	}
	fmt.Fprintf(b, "%s:\n%s\n", label, text)
}

func greeting(b *strings.Builder, fullName string) {
	fmt.Fprintf(b, "Hi %s,\n\n", firstName(fullName))
}

func footer(b *strings.Builder) {
	fmt.Fprintf(b, "\nQuestions? Call us at %s or %s,\n%s, or simply reply to this email.\n\n%s\n%s\n",
		centerPhone1, centerPhone2, centerHours, centerName, centerAddress)
}

// firstName returns the first word of a name ("Jane Doe" → "Jane").
func firstName(fullName string) string {
	if fields := strings.Fields(fullName); len(fields) > 0 {
		return fields[0]
	}
	return fullName
}

// formatAge writes an age in months the way parents say it.
func formatAge(months int) string {
	if months == 0 {
		return "under 1 month"
	}
	if months < 12 {
		return fmt.Sprintf("%d %s", months, plural(months, "month"))
	}
	years, rest := months/12, months%12
	age := fmt.Sprintf("%d %s", years, plural(years, "year"))
	if rest > 0 {
		age += fmt.Sprintf(" %d %s", rest, plural(rest, "month"))
	}
	return age
}

func plural(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}

func stars(rating int) string {
	return strings.Repeat("★", rating) + strings.Repeat("☆", 5-rating)
}
