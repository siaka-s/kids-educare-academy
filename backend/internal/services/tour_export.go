package services

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"strings"
	"time"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

// exportTimeLayout is how dates and times are written in the report:
// spreadsheets recognize it and sort it correctly.
const exportTimeLayout = "2006-01-02 15:04"

// utf8BOM tells Excel the file is UTF-8, so names like "Zoé" show right.
const utf8BOM = "\xef\xbb\xbf"

// TourExport is the monthly report of tour requests, as a CSV file.
type TourExport struct {
	Filename string // tour-requests-2026-12.csv
	Count    int    // tour requests in the report
	Data     []byte
}

var exportHeader = []string{
	"Received (Ohio time)", "Parent name", "Email", "Phone",
	"Preferred day", "Preferred time", "Status",
	"Confirmed date and time (Ohio time)", "Message",
}

var preferredTimeLabels = map[models.PreferredTime]string{
	models.TimeMorning:      "Morning",
	models.TimeAfternoon:    "Afternoon",
	models.TimeNoPreference: "No preference",
}

var tourStatusLabels = map[models.TourStatus]string{
	models.TourPending:   "Pending",
	models.TourConfirmed: "Confirmed",
	models.TourDeclined:  "Declined",
}

// Export returns every tour request received during month ("2026-12"),
// in Ohio time, whatever its status, as a CSV file for Excel or Google Sheets.
func (s *TourAdminService) Export(ctx context.Context, month string) (*TourExport, error) {
	month = strings.TrimSpace(month)
	start, err := time.ParseInLocation("2006-01", month, centerLocation)
	if err != nil || start.Year() < 2000 || start.Year() > 2100 {
		v := newValidator()
		v.add("month", "Choose a month, like 2026-12.")
		return nil, v.err()
	}

	tours, err := s.store.ListToursReceivedBetween(ctx, start, start.AddDate(0, 1, 0))
	if err != nil {
		return nil, fmt.Errorf("export tour requests of %s: %w", month, err)
	}

	var buf bytes.Buffer
	buf.WriteString(utf8BOM)
	w := csv.NewWriter(&buf)
	w.UseCRLF = true // what Excel expects
	_ = w.Write(exportHeader)
	for _, t := range tours {
		confirmed := ""
		if t.ConfirmedAt != nil {
			confirmed = t.ConfirmedAt.In(centerLocation).Format(exportTimeLayout)
		}
		message := ""
		if t.Message != nil {
			message = *t.Message
		}
		_ = w.Write([]string{
			t.CreatedAt.In(centerLocation).Format(exportTimeLayout),
			safeCell(t.ParentName),
			safeCell(t.Email),
			safeCell(t.Phone),
			t.PreferredDate.String(),
			preferredTimeLabels[t.PreferredTime],
			tourStatusLabels[t.Status],
			confirmed,
			safeCell(message),
		})
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, fmt.Errorf("write tour report: %w", err)
	}

	return &TourExport{
		Filename: "tour-requests-" + month + ".csv",
		Count:    len(tours),
		Data:     buf.Bytes(),
	}, nil
}

// safeCell stops a spreadsheet from running what a parent typed as a
// formula (CSV injection): a cell starting with = + - @ or a tab/return
// gets a leading apostrophe, which makes Excel read it as text.
func safeCell(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}
