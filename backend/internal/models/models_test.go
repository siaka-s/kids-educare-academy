package models

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestDateJSON(t *testing.T) {
	d := NewDate(2027, time.January, 10)

	out, err := json.Marshal(d)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(out) != `"2027-01-10"` {
		t.Errorf("marshal = %s, want \"2027-01-10\"", out)
	}

	var back Date
	if err := json.Unmarshal(out, &back); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if back != d {
		t.Errorf("round trip = %v, want %v", back, d)
	}
}

func TestDateUnmarshalInvalid(t *testing.T) {
	for _, input := range []string{`"10/01/2027"`, `"2027-02-30"`, `20270110`, `""`} {
		var d Date
		if err := json.Unmarshal([]byte(input), &d); err == nil {
			t.Errorf("Unmarshal(%s) succeeded, want an error", input)
		}
	}
}

func TestDateScanKeepsCalendarDay(t *testing.T) {
	// A DATE read late in the evening in Ohio must stay on the same day.
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skipf("time zone data unavailable: %v", err)
	}
	var d Date
	if err := d.Scan(time.Date(2027, time.March, 5, 23, 30, 0, 0, ny)); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if d.String() != "2027-03-05" {
		t.Errorf("scan = %s, want 2027-03-05", d)
	}
	if err := d.Scan("2027-03-05"); err == nil {
		t.Error("scan of a string succeeded, want an error")
	}
}

func TestEnumsValid(t *testing.T) {
	tests := []struct {
		name  string
		valid bool
		got   bool
	}{
		{"tour pending", true, TourPending.Valid()},
		{"tour unknown", false, TourStatus("approved").Valid()},
		{"time morning", true, TimeMorning.Valid()},
		{"time unknown", false, PreferredTime("evening").Valid()},
		{"request handled", true, RequestHandled.Valid()},
		{"request unknown", false, RequestStatus("pending").Valid()},
		{"review approved", true, ReviewApproved.Valid()},
		{"review unknown", false, ReviewStatus("new").Valid()},
		{"program summer camp", true, ProgramSummerCamp.Valid()},
		{"program unknown", false, Program("college").Valid()},
		{"program empty", false, Program("").Valid()},
	}
	for _, tt := range tests {
		if tt.got != tt.valid {
			t.Errorf("%s: Valid() = %v, want %v", tt.name, tt.got, tt.valid)
		}
	}
}

func TestSecretsNeverInJSON(t *testing.T) {
	user, _ := json.Marshal(AdminUser{Username: "robyn", PasswordHash: "secret-hash"})
	session, _ := json.Marshal(AdminSession{TokenHash: []byte("secret-token")})
	for _, out := range []string{string(user), string(session)} {
		if strings.Contains(out, "secret") {
			t.Errorf("JSON contains a secret: %s", out)
		}
	}
}
