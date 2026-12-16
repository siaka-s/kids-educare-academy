package services

import (
	"context"
	"errors"
	"html"
	"strings"
	"testing"
	"time"

	"github.com/siaka-s/kids-educare-academy/backend/internal/mail"
	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

var testOwners = []string{"owner1@example.com", "owner2@example.com"}

const testSiteURL = "https://kidseducareacademy.net"

// fakeSender records the e-mails instead of sending them.
type fakeSender struct {
	sent []mail.Message
	err  error
	// ctxErr records whether the context was already done when Send ran.
	ctxErr []error
}

func (f *fakeSender) Send(ctx context.Context, msg mail.Message) error {
	f.ctxErr = append(f.ctxErr, ctx.Err())
	if f.err != nil {
		return f.err
	}
	f.sent = append(f.sent, msg)
	return nil
}

func newTestNotifications() (*Notifications, *fakeSender) {
	sender := &fakeSender{}
	return NewNotifications(sender, testOwners, testSiteURL), sender
}

func strPtr(s string) *string { return &s }

func testTour() *models.TourRequest {
	return &models.TourRequest{
		ID:            7,
		ParentName:    "Jane Doe",
		Email:         "jane@example.com",
		Phone:         "(614) 779-7283",
		PreferredDate: models.NewDate(2027, 1, 15),
		PreferredTime: models.TimeMorning,
		Message:       strPtr("SECRET-FREE-TEXT"),
	}
}

func testEnrollment() *models.EnrollmentInquiry {
	return &models.EnrollmentInquiry{
		ID:               8,
		ParentName:       "Jane Doe",
		Email:            "jane@example.com",
		Phone:            "(614) 779-7283",
		ChildFirstName:   "Lily",
		ChildAgeMonths:   14,
		Program:          models.ProgramToddler,
		DesiredStartDate: models.NewDate(2027, 3, 1),
		Message:          strPtr("SECRET-FREE-TEXT"),
	}
}

func testContact() *models.ContactMessage {
	return &models.ContactMessage{
		ID:      9,
		Name:    "Jane Doe",
		Email:   "jane@example.com",
		Message: "SECRET-FREE-TEXT",
	}
}

func testReview() *models.Review {
	return &models.Review{ID: 10, AuthorName: "Jane D.", Rating: 4, Comment: "Great staff!"}
}

// checkRouting checks the two e-mails of a request: the owner's first,
// then the confirmation.
func checkRouting(t *testing.T, sent []mail.Message, parentEmail string) {
	t.Helper()
	if len(sent) != 2 {
		t.Fatalf("sent %d e-mails, want 2 (owner + confirmation)", len(sent))
	}
	owner, parent := sent[0], sent[1]
	if strings.Join(owner.To, ",") != strings.Join(testOwners, ",") {
		t.Errorf("owner e-mail To = %v, want both owner addresses %v", owner.To, testOwners)
	}
	if owner.ReplyTo != parentEmail {
		t.Errorf("owner e-mail ReplyTo = %q, want the parent %q", owner.ReplyTo, parentEmail)
	}
	if len(parent.To) != 1 || parent.To[0] != parentEmail {
		t.Errorf("confirmation To = %v, want only %q", parent.To, parentEmail)
	}
	if parent.ReplyTo != testOwners[0] {
		t.Errorf("confirmation ReplyTo = %q, want the owner %q", parent.ReplyTo, testOwners[0])
	}
}

func mustContain(t *testing.T, what, text string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(text, p) {
			t.Errorf("%s does not contain %q:\n%s", what, p, text)
		}
	}
}

// The confirmation never repeats the free text: it would let a spammer
// send an advert to any address through the site.
func mustNotEcho(t *testing.T, msg mail.Message) {
	t.Helper()
	if strings.Contains(msg.Text, "SECRET-FREE-TEXT") || strings.Contains(msg.Subject, "SECRET-FREE-TEXT") ||
		strings.Contains(msg.HTML, "SECRET-FREE-TEXT") {
		t.Errorf("confirmation repeats the free-text message:\n%s", msg.Text)
	}
}

func TestTourCreatedEmails(t *testing.T) {
	n, sender := newTestNotifications()
	n.TourCreated(context.Background(), testTour())

	checkRouting(t, sender.sent, "jane@example.com")
	owner, parent := sender.sent[0], sender.sent[1]

	if owner.Subject != "New tour request – Jane Doe" {
		t.Errorf("owner subject = %q", owner.Subject)
	}
	mustContain(t, "owner e-mail", owner.Text,
		"Jane Doe", "jane@example.com", "(614) 779-7283",
		"Friday, January 15, 2027", "Morning", "SECRET-FREE-TEXT",
		"not booked until you confirm")

	mustContain(t, "confirmation", parent.Text,
		"Hi Jane,", "Friday, January 15, 2027 (morning)", "not confirmed yet",
		centerPhone1, centerPhone2, centerAddress)
	mustNotEcho(t, parent)
}

func TestTourConfirmationWithoutPreferredTime(t *testing.T) {
	n, sender := newTestNotifications()
	tour := testTour()
	tour.PreferredTime = models.TimeNoPreference
	tour.Message = nil
	n.TourCreated(context.Background(), tour)

	mustContain(t, "owner e-mail", sender.sent[0].Text, "Message:\n(none)")
	parent := sender.sent[1].Text
	mustContain(t, "confirmation", parent, "visit on Friday, January 15, 2027.\n")
	if strings.Contains(parent, "preference") {
		t.Errorf("confirmation mentions the missing preference:\n%s", parent)
	}
}

func TestTourConfirmedEmail(t *testing.T) {
	tests := []struct {
		name     string
		at       time.Time
		day, hhm string
	}{
		// 14:30 UTC in January is 9:30 AM in Ohio (EST, UTC-5).
		{"winter", time.Date(2027, time.January, 15, 14, 30, 0, 0, time.UTC), "Friday, January 15, 2027", "9:30 AM"},
		// 18:00 UTC in July is 2:00 PM in Ohio (EDT, UTC-4).
		{"summer", time.Date(2027, time.July, 1, 18, 0, 0, 0, time.UTC), "Thursday, July 1, 2027", "2:00 PM"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n, sender := newTestNotifications()
			tour := testTour()
			tour.Status = models.TourConfirmed
			tour.ConfirmedAt = &tt.at
			n.TourConfirmed(context.Background(), tour)

			if len(sender.sent) != 1 {
				t.Fatalf("sent %d e-mails, want 1 (parent only)", len(sender.sent))
			}
			msg := sender.sent[0]
			if len(msg.To) != 1 || msg.To[0] != "jane@example.com" {
				t.Errorf("To = %v, want only the parent", msg.To)
			}
			if msg.ReplyTo != testOwners[0] {
				t.Errorf("ReplyTo = %q, want the owner %q", msg.ReplyTo, testOwners[0])
			}
			if want := "Your visit is confirmed – " + tt.day + " at " + tt.hhm; msg.Subject != want {
				t.Errorf("subject = %q, want %q", msg.Subject, want)
			}
			mustContain(t, "confirmed e-mail", msg.Text,
				"Hi Jane,", "is confirmed", tt.day, tt.hhm+" (Ohio time)",
				centerAddress, centerPhone1, centerPhone2)
			mustNotEcho(t, msg)
		})
	}
}

// Without a confirmed date there is nothing to announce: no e-mail.
func TestTourConfirmedWithoutDateSendsNothing(t *testing.T) {
	n, sender := newTestNotifications()
	n.TourConfirmed(context.Background(), testTour())
	if len(sender.sent) != 0 {
		t.Errorf("sent %d e-mails, want none", len(sender.sent))
	}
}

func TestEnrollmentCreatedEmails(t *testing.T) {
	n, sender := newTestNotifications()
	n.EnrollmentCreated(context.Background(), testEnrollment())

	checkRouting(t, sender.sent, "jane@example.com")
	owner, parent := sender.sent[0], sender.sent[1]

	if owner.Subject != "New enrollment inquiry – Lily (Toddler Care)" {
		t.Errorf("owner subject = %q", owner.Subject)
	}
	mustContain(t, "owner e-mail", owner.Text,
		"Jane Doe", "Lily, 1 year 2 months", "Toddler Care (1–3 years)",
		"Monday, March 1, 2027", "SECRET-FREE-TEXT")

	mustContain(t, "confirmation", parent.Text,
		"Hi Jane,", "for Lily!", "Toddler Care program", "Monday, March 1, 2027")
	mustNotEcho(t, parent)
}

func TestEnrollmentProgramWithoutAges(t *testing.T) {
	n, sender := newTestNotifications()
	e := testEnrollment()
	e.Program = models.ProgramSummerCamp
	n.EnrollmentCreated(context.Background(), e)

	owner := sender.sent[0].Text
	mustContain(t, "owner e-mail", owner, "Summer Camp\n")
}

func TestContactCreatedEmails(t *testing.T) {
	n, sender := newTestNotifications()
	n.ContactCreated(context.Background(), testContact())

	checkRouting(t, sender.sent, "jane@example.com")
	owner, parent := sender.sent[0], sender.sent[1]

	if owner.Subject != "New message from the website – Jane Doe" {
		t.Errorf("owner subject = %q", owner.Subject)
	}
	mustContain(t, "owner e-mail", owner.Text,
		"New message from the website\n", "jane@example.com", "not provided",
		"SECRET-FREE-TEXT", "answer Jane directly")

	mustContain(t, "confirmation", parent.Text, "Hi Jane,", "received your message")
	mustNotEcho(t, parent)
}

func TestContactOwnerEmailWithPhone(t *testing.T) {
	n, sender := newTestNotifications()
	m := testContact()
	m.Phone = strPtr("+1 614 779 7283")
	n.ContactCreated(context.Background(), m)

	mustContain(t, "owner e-mail", sender.sent[0].Text, "+1 614 779 7283")
}

func TestReviewCreatedNotifiesOnlyTheOwner(t *testing.T) {
	n, sender := newTestNotifications()
	n.ReviewCreated(context.Background(), testReview())

	if len(sender.sent) != 1 {
		t.Fatalf("sent %d e-mails, want 1 (a review has no e-mail address)", len(sender.sent))
	}
	owner := sender.sent[0]
	if strings.Join(owner.To, ",") != strings.Join(testOwners, ",") {
		t.Errorf("To = %v, want %v", owner.To, testOwners)
	}
	if owner.ReplyTo != "" {
		t.Errorf("ReplyTo = %q, want empty", owner.ReplyTo)
	}
	if owner.Subject != "New review to approve – 4 stars from Jane D." {
		t.Errorf("subject = %q", owner.Subject)
	}
	mustContain(t, "owner e-mail", owner.Text,
		"★★★★☆ (4/5)", "Great staff!", "only after you approve it")
}

func TestReviewSubjectSingularStar(t *testing.T) {
	r := testReview()
	r.Rating = 1
	if got := reviewOwnerEmail(r).Subject; got != "New review to approve – 1 star from Jane D." {
		t.Errorf("subject = %q", got)
	}
}

// The e-mail must leave even when the visitor closes the page, which
// cancels the request context.
func TestSendIgnoresRequestCancellation(t *testing.T) {
	n, sender := newTestNotifications()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	n.ReviewCreated(ctx, testReview())

	if len(sender.ctxErr) != 1 || sender.ctxErr[0] != nil {
		t.Errorf("context seen by Send: %v, want not cancelled", sender.ctxErr)
	}
}

func TestFormatAge(t *testing.T) {
	tests := map[int]string{
		0:   "under 1 month",
		1:   "1 month",
		11:  "11 months",
		12:  "1 year",
		13:  "1 year 1 month",
		14:  "1 year 2 months",
		24:  "2 years",
		61:  "5 years 1 month",
		216: "18 years",
	}
	for months, want := range tests {
		if got := formatAge(months); got != want {
			t.Errorf("formatAge(%d) = %q, want %q", months, got, want)
		}
	}
}

func TestFirstName(t *testing.T) {
	tests := map[string]string{"Jane Doe": "Jane", "Jane": "Jane", "  Mary  Ann Lee": "Mary", "": ""}
	for in, want := range tests {
		if got := firstName(in); got != want {
			t.Errorf("firstName(%q) = %q, want %q", in, got, want)
		}
	}
}

// Every program and preferred time has a display name: a missing one
// would leave a blank in the e-mails.
func TestDisplayNamesAreComplete(t *testing.T) {
	programs := []models.Program{
		models.ProgramInfant, models.ProgramToddler, models.ProgramPreschool,
		models.ProgramSchoolAge, models.ProgramBeforeAfterSchool, models.ProgramSummerCamp,
	}
	for _, p := range programs {
		if programNames[p] == "" {
			t.Errorf("program %q has no display name", p)
		}
	}
	for _, pt := range []models.PreferredTime{models.TimeMorning, models.TimeAfternoon, models.TimeNoPreference} {
		if preferredTimeNames[pt] == "" {
			t.Errorf("preferred time %q has no display name", pt)
		}
	}
}

// ---------- services and notifications ----------

// fakeNotifier records which notifications the services sent.
type fakeNotifier struct {
	calls     []string
	confirmed []*models.TourRequest
}

func (f *fakeNotifier) TourCreated(_ context.Context, t *models.TourRequest) {
	f.calls = append(f.calls, "tour")
}
func (f *fakeNotifier) TourConfirmed(_ context.Context, t *models.TourRequest) {
	f.calls = append(f.calls, "tour confirmed")
	f.confirmed = append(f.confirmed, t)
}
func (f *fakeNotifier) EnrollmentCreated(_ context.Context, _ *models.EnrollmentInquiry) {
	f.calls = append(f.calls, "enrollment")
}
func (f *fakeNotifier) ContactCreated(_ context.Context, _ *models.ContactMessage) {
	f.calls = append(f.calls, "contact")
}
func (f *fakeNotifier) ReviewCreated(_ context.Context, _ *models.Review) {
	f.calls = append(f.calls, "review")
}

func TestServicesNotifyAfterSaving(t *testing.T) {
	ctx := context.Background()
	notify := &fakeNotifier{}

	tours := NewTourService(&fakeTourStore{}, notify)
	tours.now = newTestTourService(nil).now
	if _, err := tours.Create(ctx, validTourInput()); err != nil {
		t.Fatalf("tour: %v", err)
	}

	enrollments := NewEnrollmentService(&fakeEnrollmentStore{}, notify)
	enrollments.now = newTestEnrollmentService(nil).now
	if _, err := enrollments.Create(ctx, validEnrollmentInput()); err != nil {
		t.Fatalf("enrollment: %v", err)
	}

	if _, err := NewContactService(&fakeContactStore{}, notify).Create(ctx, validContactInput()); err != nil {
		t.Fatalf("contact: %v", err)
	}

	review := ReviewInput{AuthorName: "Jane D.", Rating: intPtr(5), Comment: "Wonderful teachers."}
	if _, err := NewReviewService(&fakeReviewStore{}, notify).Create(ctx, review); err != nil {
		t.Fatalf("review: %v", err)
	}

	if got := strings.Join(notify.calls, ","); got != "tour,enrollment,contact,review" {
		t.Errorf("notifications = %q, want one per request", got)
	}
}

func TestNoNotificationWhenNotSaved(t *testing.T) {
	ctx := context.Background()

	// Invalid input: nothing saved, nothing sent.
	notify := &fakeNotifier{}
	in := validTourInput()
	in.Email = "not-an-email"
	tours := NewTourService(&fakeTourStore{}, notify)
	tours.now = newTestTourService(nil).now
	if _, err := tours.Create(ctx, in); err == nil {
		t.Fatal("invalid input accepted")
	}

	// Database error: nothing saved, nothing sent.
	failing := NewTourService(&fakeTourStore{err: errors.New("db down")}, notify)
	failing.now = tours.now
	if _, err := failing.Create(ctx, validTourInput()); err == nil {
		t.Fatal("database error not returned")
	}

	if len(notify.calls) != 0 {
		t.Errorf("notifications sent for unsaved requests: %v", notify.calls)
	}
}

// A failed e-mail never fails the request: it is already saved and the
// owner will see it in the admin area.
func TestEmailFailureDoesNotFailTheRequest(t *testing.T) {
	sender := &fakeSender{err: errors.New("provider down")}
	notify := NewNotifications(sender, testOwners, testSiteURL)

	_, err := NewContactService(&fakeContactStore{}, notify).Create(context.Background(), validContactInput())
	if err != nil {
		t.Fatalf("Create failed because of the e-mail: %v", err)
	}
	if len(sender.ctxErr) != 2 {
		t.Errorf("Send called %d times, want 2 (owner + confirmation)", len(sender.ctxErr))
	}
}

// Names end up in e-mail subjects: a line break could add a header.
func TestNamesMustBeASingleLine(t *testing.T) {
	ctx := context.Background()
	const bad = "Jane\nBcc: victim@example.com"

	check := func(t *testing.T, err error, field string) {
		t.Helper()
		var invalid *ValidationError
		if !errors.As(err, &invalid) {
			t.Fatalf("error = %v, want a ValidationError", err)
		}
		if _, ok := invalid.Fields[field]; !ok {
			t.Errorf("fields = %v, want an error on %q", invalid.Fields, field)
		}
	}

	t.Run("tour parent_name", func(t *testing.T) {
		in := validTourInput()
		in.ParentName = bad
		_, err := newTestTourService(&fakeTourStore{}).Create(ctx, in)
		check(t, err, "parent_name")
	})
	t.Run("enrollment parent_name", func(t *testing.T) {
		in := validEnrollmentInput()
		in.ParentName = bad
		_, err := newTestEnrollmentService(&fakeEnrollmentStore{}).Create(ctx, in)
		check(t, err, "parent_name")
	})
	t.Run("enrollment child_first_name", func(t *testing.T) {
		in := validEnrollmentInput()
		in.ChildFirstName = "Lily\tRose"
		_, err := newTestEnrollmentService(&fakeEnrollmentStore{}).Create(ctx, in)
		check(t, err, "child_first_name")
	})
	t.Run("contact name", func(t *testing.T) {
		in := validContactInput()
		in.Name = bad
		_, err := NewContactService(&fakeContactStore{}, nil).Create(ctx, in)
		check(t, err, "name")
	})
	t.Run("review author_name", func(t *testing.T) {
		in := ReviewInput{AuthorName: "Jane\r\nD.", Rating: intPtr(5), Comment: "Wonderful teachers."}
		_, err := NewReviewService(&fakeReviewStore{}, nil).Create(ctx, in)
		check(t, err, "author_name")
	})
}

// allEmails sends one of each e-mail and returns them.
func allEmails(t *testing.T) []mail.Message {
	t.Helper()
	n, sender := newTestNotifications()
	ctx := context.Background()
	n.TourCreated(ctx, testTour())
	confirmed := testTour()
	at := time.Date(2027, time.January, 15, 14, 30, 0, 0, time.UTC)
	confirmed.ConfirmedAt = &at
	n.TourConfirmed(ctx, confirmed)
	n.EnrollmentCreated(ctx, testEnrollment())
	n.ContactCreated(ctx, testContact())
	n.ReviewCreated(ctx, testReview())
	if len(sender.sent) != 8 {
		t.Fatalf("sent %d e-mails, want 8", len(sender.sent))
	}
	return sender.sent
}

// Every e-mail has an HTML version with the logo, and every link survived
// html/template's checks (a refused link becomes "ZgotmplZ").
func TestEmailsHaveHTMLAndLogo(t *testing.T) {
	for _, msg := range allEmails(t) {
		if msg.HTML == "" {
			t.Errorf("%q: no HTML version", msg.Subject)
			continue
		}
		if len(msg.Images) != 1 || msg.Images[0].ContentID != logoContentID || len(msg.Images[0].Data) == 0 {
			t.Errorf("%q: logo not attached: %+v", msg.Subject, msg.Images)
		}
		mustContain(t, msg.Subject, msg.HTML, `src="cid:`+logoContentID+`"`, centerAddress, testSiteURL)
		if strings.Contains(msg.HTML, "ZgotmplZ") {
			t.Errorf("%q: a value was refused by html/template:\n%s", msg.Subject, msg.HTML)
		}
	}
}

func TestEmailButtons(t *testing.T) {
	sent := allEmails(t)
	tests := []struct {
		index int
		want  string
	}{
		{0, `href="` + testSiteURL + `/admin/tours"`},          // tour, owner
		{1, `href="tel:+16147797283"`},                         // tour, parent: Call us
		{2, `href="https://www.google.com/maps/search/?api=1`}, // tour confirmed: directions
		{3, `href="` + testSiteURL + `/admin/enrollments"`},    // enrollment, owner
		{5, `href="` + testSiteURL + `/admin/messages"`},       // contact, owner
		{7, `href="` + testSiteURL + `/admin/reviews"`},        // review, owner
	}
	// Compared once decoded, as a mail app reads it ("+" is written "&#43;").
	for _, tt := range tests {
		mustContain(t, sent[tt.index].Subject, html.UnescapeString(sent[tt.index].HTML), tt.want)
	}
	// Parents' e-mails show both phone numbers as links.
	mustContain(t, "parent e-mail", html.UnescapeString(sent[1].HTML), `href="tel:+16147797283"`, `href="tel:+16147531284"`)
}

// A name or message containing HTML is shown as text, never run.
func TestEmailHTMLEscapesVisitorInput(t *testing.T) {
	n, sender := newTestNotifications()
	m := testContact()
	m.Name = `Eve <script>alert(1)</script>`
	m.Message = "Hello\n<a href=\"https://evil.example\">click</a>"
	n.ContactCreated(context.Background(), m)

	for _, msg := range sender.sent {
		if strings.Contains(msg.HTML, "<script>") || strings.Contains(msg.HTML, `<a href="https://evil.example"`) {
			t.Errorf("%q: visitor input not escaped:\n%s", msg.Subject, msg.HTML)
		}
	}
	owner := sender.sent[0].HTML
	mustContain(t, "owner e-mail", owner, "Eve &lt;script&gt;", "Hello<br>&lt;a href=")
}
