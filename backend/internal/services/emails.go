package services

import (
	"fmt"
	"strings"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

// The e-mails are written in English for the parents and the owner. Each
// one is described once (a content); it is then written as a plain-text
// version (text below) and an HTML version (email_html.go).
//
// Confirmations to parents never repeat the free text they typed (message):
// otherwise a spammer could enter a victim's address and an advert, and
// make the site send the advert. They only repeat the first name and the
// values chosen from lists (date, program).

const (
	longDate  = "Monday, January 2, 2006"
	shortTime = "3:04 PM"
)

// Admin pages linked from the owner's e-mails.
const (
	adminToursPath       = "/admin/tours"
	adminEnrollmentsPath = "/admin/enrollments"
	adminMessagesPath    = "/admin/messages"
	adminReviewsPath     = "/admin/reviews"
)

// content is what an e-mail says, independent of its format.
type content struct {
	Subject string
	Title   string // heading of the HTML version (first line of the owner's text version)

	// ForParent: an e-mail to a parent (greeting, contact footer); otherwise
	// a notification to the owner, with a button to the admin area.
	ForParent bool
	Greeting  string // first name, for "Hi Jane,"

	Intro  []string // paragraphs before the details
	Fields []row    // details, as "label: value"
	Free   *freeText
	Outro  []string // paragraphs after the details

	AdminPath string  // owner's e-mails: the admin page to open
	Button    *button // parents' e-mails: optional, defaults to "Call us"
}

type row struct{ Label, Value string }

// freeText is a multi-line value typed by a parent (owner's e-mails only).
type freeText struct {
	Label string
	Value string
}

// button links to a fixed address of ours (never to a value typed by a visitor).
type button struct{ Label, URL string }

// ---------- tour requests ----------

func tourOwnerEmail(t *models.TourRequest) content {
	return content{
		Subject: "New tour request – " + t.ParentName,
		Title:   "New tour request",
		Fields: []row{
			{"Parent", t.ParentName},
			{"Email", t.Email},
			{"Phone", t.Phone},
			{"Preferred date", t.PreferredDate.Format(longDate)},
			{"Preferred time", preferredTimeNames[t.PreferredTime]},
		},
		Free: newFreeText("Message", t.Message),
		Outro: []string{
			"Reply to this email to contact the parent directly.",
			"The visit is not booked until you confirm a date with the parent.",
		},
		AdminPath: adminToursPath,
	}
}

func tourParentEmail(t *models.TourRequest) content {
	when := t.PreferredDate.Format(longDate)
	if t.PreferredTime != models.TimeNoPreference {
		when += " (" + strings.ToLower(preferredTimeNames[t.PreferredTime]) + ")"
	}
	return content{
		Subject:   "We received your tour request – " + centerName,
		Title:     "We received your tour request",
		ForParent: true,
		Greeting:  firstName(t.ParentName),
		Intro: []string{
			"Thank you for your interest in " + centerName + "!",
			"We received your request to visit on " + when + ".",
			"This date is not confirmed yet: we will contact you shortly to agree on a time that works for both of us.",
		},
	}
}

// tourConfirmedEmail gives the parent the visit the owner confirmed, in
// Ohio time. ok is false for a tour without a confirmed date.
func tourConfirmedEmail(t *models.TourRequest) (c content, ok bool) {
	if t.ConfirmedAt == nil {
		return content{}, false
	}
	at := t.ConfirmedAt.In(centerLocation)
	day, hour := at.Format(longDate), at.Format(shortTime)
	return content{
		Subject:   "Your visit is confirmed – " + day + " at " + hour,
		Title:     "Your visit is confirmed",
		ForParent: true,
		Greeting:  firstName(t.ParentName),
		Intro:     []string{"Good news: your visit to " + centerName + " is confirmed."},
		Fields: []row{
			{"Date", day},
			{"Time", hour + " (Ohio time)"},
			{"Address", centerAddress},
		},
		Outro:  []string{"We look forward to meeting you! If this time no longer works for you, just let us know."},
		Button: &button{Label: "Get directions", URL: centerMapsURL},
	}, true
}

// ---------- enrollment inquiries ----------

func enrollmentOwnerEmail(e *models.EnrollmentInquiry) content {
	program := programNames[e.Program]
	if ages, ok := programAges[e.Program]; ok {
		program += " (" + ages + ")"
	}
	return content{
		Subject: fmt.Sprintf("New enrollment inquiry – %s (%s)", e.ChildFirstName, programNames[e.Program]),
		Title:   "New enrollment inquiry",
		Fields: []row{
			{"Parent", e.ParentName},
			{"Email", e.Email},
			{"Phone", e.Phone},
			{"Child", e.ChildFirstName + ", " + formatAge(e.ChildAgeMonths)},
			{"Program", program},
			{"Desired start", e.DesiredStartDate.Format(longDate)},
		},
		Free:      newFreeText("Message", e.Message),
		Outro:     []string{"Reply to this email to contact the parent directly."},
		AdminPath: adminEnrollmentsPath,
	}
}

func enrollmentParentEmail(e *models.EnrollmentInquiry) content {
	return content{
		Subject:   "We received your enrollment inquiry – " + centerName,
		Title:     "We received your enrollment inquiry",
		ForParent: true,
		Greeting:  firstName(e.ParentName),
		Intro: []string{
			"Thank you for considering " + centerName + " for " + e.ChildFirstName + "!",
			"We received your inquiry for our " + programNames[e.Program] + " program, with a desired start date of " +
				e.DesiredStartDate.Format(longDate) + ". We will contact you shortly to talk about the next steps.",
		},
	}
}

// ---------- contact messages ----------

func contactOwnerEmail(m *models.ContactMessage) content {
	phone := "not provided"
	if m.Phone != nil {
		phone = *m.Phone
	}
	return content{
		Subject: "New message from the website – " + m.Name,
		Title:   "New message from the website",
		Fields: []row{
			{"Name", m.Name},
			{"Email", m.Email},
			{"Phone", phone},
		},
		Free:      newFreeText("Message", &m.Message),
		Outro:     []string{"Reply to this email to answer " + firstName(m.Name) + " directly."},
		AdminPath: adminMessagesPath,
	}
}

func contactSenderEmail(m *models.ContactMessage) content {
	return content{
		Subject:   "We received your message – " + centerName,
		Title:     "We received your message",
		ForParent: true,
		Greeting:  firstName(m.Name),
		Intro: []string{
			"Thank you for contacting " + centerName + "!",
			"We received your message and will get back to you shortly.",
		},
	}
}

// ---------- reviews ----------

func reviewOwnerEmail(r *models.Review) content {
	return content{
		Subject: fmt.Sprintf("New review to approve – %d %s from %s", r.Rating, plural(r.Rating, "star"), r.AuthorName),
		Title:   "New review to approve",
		Intro:   []string{"A new review was posted on the website:"},
		Fields: []row{
			{"Name", r.AuthorName},
			{"Rating", fmt.Sprintf("%s (%d/5)", stars(r.Rating), r.Rating)},
		},
		Free:      newFreeText("Review", &r.Comment),
		Outro:     []string{"It will appear on the website only after you approve it in the admin area."},
		AdminPath: adminReviewsPath,
	}
}

// ---------- plain-text version ----------

// text writes the plain-text version of c.
func (c content) text() string {
	var b strings.Builder
	if c.ForParent {
		fmt.Fprintf(&b, "Hi %s,\n\n", c.Greeting)
	} else {
		b.WriteString(c.Title + "\n\n")
	}
	for _, p := range c.Intro {
		b.WriteString(p + "\n")
	}
	if len(c.Intro) > 0 && (len(c.Fields) > 0 || c.Free != nil) {
		b.WriteString("\n")
	}
	for _, f := range c.Fields {
		fmt.Fprintf(&b, "%-16s %s\n", f.Label+":", f.Value)
	}
	if c.Free != nil {
		fmt.Fprintf(&b, "%s:\n%s\n", c.Free.Label, c.Free.Value)
	}
	if len(c.Outro) > 0 {
		b.WriteString("\n")
		for _, p := range c.Outro {
			b.WriteString(p + "\n")
		}
	}
	if c.ForParent {
		fmt.Fprintf(&b, "\nQuestions? Call us at %s or %s,\n%s, or simply reply to this email.\n\n%s\n%s\n",
			centerPhone1, centerPhone2, centerHours, centerName, centerAddress)
	}
	return b.String()
}

// ---------- shared pieces ----------

func newFreeText(label string, value *string) *freeText {
	text := "(none)"
	if value != nil && *value != "" {
		text = *value
	}
	return &freeText{Label: label, Value: text}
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
