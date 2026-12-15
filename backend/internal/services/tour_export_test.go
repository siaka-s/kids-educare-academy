package services

import (
	"context"
	"encoding/csv"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

func TestExportTours(t *testing.T) {
	confirmed := time.Date(2026, time.December, 20, 15, 30, 0, 0, time.UTC) // 10:30 in Ohio
	message := "=HYPERLINK(\"http://evil.example\")"
	store := &fakeTourAdminStore{tours: []models.TourRequest{
		{
			ParentName: "Zoé Martin", Email: "zoe@example.com", Phone: "+1 614-779-7283",
			PreferredDate: models.NewDate(2026, time.December, 20), PreferredTime: models.TimeMorning,
			Status: models.TourConfirmed, ConfirmedAt: &confirmed, Message: &message,
			CreatedAt: time.Date(2026, time.December, 1, 5, 0, 0, 0, time.UTC), // midnight in Ohio
		},
		{
			ParentName: "@Bob", Email: "bob@example.com", Phone: "6147531284",
			PreferredDate: models.NewDate(2027, time.January, 4), PreferredTime: models.TimeNoPreference,
			Status:    models.TourPending,
			CreatedAt: time.Date(2027, time.January, 1, 4, 59, 0, 0, time.UTC), // 11:59 PM, Dec 31 in Ohio
		},
	}}

	export, err := NewTourAdminService(store, nil).Export(context.Background(), " 2026-12 ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// December in Ohio: from Dec 1 00:00 (EST, UTC-5) to Jan 1 00:00.
	if want := time.Date(2026, time.December, 1, 5, 0, 0, 0, time.UTC); !store.from.Equal(want) {
		t.Errorf("from = %v, want %v", store.from.UTC(), want)
	}
	if want := time.Date(2027, time.January, 1, 5, 0, 0, 0, time.UTC); !store.to.Equal(want) {
		t.Errorf("to = %v, want %v", store.to.UTC(), want)
	}
	if export.Filename != "tour-requests-2026-12.csv" || export.Count != 2 {
		t.Errorf("filename %q, count %d", export.Filename, export.Count)
	}

	data := string(export.Data)
	if !strings.HasPrefix(data, "\xef\xbb\xbf") {
		t.Error("no UTF-8 byte order mark: Excel would garble accents")
	}
	if !strings.Contains(data, "\r\n") {
		t.Error("lines do not end with CRLF")
	}
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(data, "\xef\xbb\xbf"))).ReadAll()
	if err != nil {
		t.Fatalf("not valid CSV: %v", err)
	}
	want := [][]string{
		exportHeader,
		{"2026-12-01 00:00", "Zoé Martin", "zoe@example.com", "'+1 614-779-7283", "2026-12-20", "Morning",
			"Confirmed", "2026-12-20 10:30", "'" + message},
		{"2026-12-31 23:59", "'@Bob", "bob@example.com", "6147531284", "2027-01-04", "No preference",
			"Pending", "", ""},
	}
	if len(rows) != len(want) {
		t.Fatalf("%d rows, want %d: %q", len(rows), len(want), rows)
	}
	for i := range want {
		if strings.Join(rows[i], "|") != strings.Join(want[i], "|") {
			t.Errorf("row %d =\n  %q\nwant\n  %q", i, rows[i], want[i])
		}
	}
}

func TestExportToursSummerTime(t *testing.T) {
	store := &fakeTourAdminStore{}
	export, err := NewTourAdminService(store, nil).Export(context.Background(), "2027-07")
	if err != nil {
		t.Fatal(err)
	}
	// July: EDT, UTC-4.
	if want := time.Date(2027, time.July, 1, 4, 0, 0, 0, time.UTC); !store.from.Equal(want) {
		t.Errorf("from = %v, want %v", store.from.UTC(), want)
	}
	// An empty month is still a valid file, with its header.
	if export.Count != 0 || !strings.Contains(string(export.Data), "Parent name") {
		t.Errorf("empty export = %q", export.Data)
	}
}

func TestExportToursInvalidMonth(t *testing.T) {
	for _, month := range []string{"", "2026-13", "2026-1", "12-2026", "2026-12-01", "1999-12", "abc"} {
		store := &fakeTourAdminStore{}
		_, err := NewTourAdminService(store, nil).Export(context.Background(), month)
		var invalid *ValidationError
		if !errors.As(err, &invalid) || invalid.Fields["month"] == "" {
			t.Errorf("month %q: error = %v, want a ValidationError on month", month, err)
		}
		if !store.from.IsZero() {
			t.Errorf("month %q: store queried", month)
		}
	}
}

func TestSafeCell(t *testing.T) {
	tests := map[string]string{
		"Jane":         "Jane",
		"":             "",
		"=1+1":         "'=1+1",
		"+1 614":       "'+1 614",
		"-2":           "'-2",
		"@SUM(A1)":     "'@SUM(A1)",
		"\tx":          "'\tx",
		"\rx":          "'\rx",
		"a=b":          "a=b",
		"614-779-7283": "614-779-7283",
	}
	for in, want := range tests {
		if got := safeCell(in); got != want {
			t.Errorf("safeCell(%q) = %q, want %q", in, got, want)
		}
	}
}
