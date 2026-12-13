package services

import "github.com/siaka-s/kids-educare-academy/backend/internal/models"

// Center information, written once and used in every e-mail.
const (
	centerName    = "Kids Educare Academy"
	centerAddress = "12958 National Rd SW, Unit C, Etna, OH 43062"
	centerPhone1  = "+1 614-779-7283"
	centerPhone2  = "+1 614-753-1284"
	centerHours   = "Monday to Friday, 7:00 AM to 6:00 PM"
)

// programNames are the short names of the programs.
var programNames = map[models.Program]string{
	models.ProgramInfant:            "Infant Care",
	models.ProgramToddler:           "Toddler Care",
	models.ProgramPreschool:         "Preschool & Pre-K",
	models.ProgramSchoolAge:         "School-Age",
	models.ProgramBeforeAfterSchool: "Before & After School",
	models.ProgramSummerCamp:        "Summer Camp",
}

// programAges are the age ranges shown next to a program name.
var programAges = map[models.Program]string{
	models.ProgramInfant:    "0–18 months",
	models.ProgramToddler:   "1–3 years",
	models.ProgramPreschool: "3–5 years",
	models.ProgramSchoolAge: "5 years and up",
}

var preferredTimeNames = map[models.PreferredTime]string{
	models.TimeMorning:      "Morning",
	models.TimeAfternoon:    "Afternoon",
	models.TimeNoPreference: "No preference",
}
