package services

import "strings"

// Honeypot is a form field hidden from humans by CSS. People leave it
// empty; spam bots fill in every field they find. Every public form
// input embeds it, so its "website" field is part of the JSON body.
type Honeypot struct {
	Website string `json:"website"`
}

// IsBot reports whether the hidden field was filled in.
func (h Honeypot) IsBot() bool {
	return strings.TrimSpace(h.Website) != ""
}
