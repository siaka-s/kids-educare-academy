package services

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"net/url"
	"strings"
)

// HTML version of the e-mails: assets/email.html, filled with a content.
// html/template escapes every value, so a name or a message typed by a
// visitor is shown as text and can never change the e-mail.

//go:embed assets/email.html
var emailHTMLSource string

//go:embed assets/email-logo.png
var emailLogo []byte

var emailTemplate = template.Must(template.New("email").Parse(emailHTMLSource))

// logoContentID names the logo inside the e-mail (src="cid:…").
const logoContentID = "logo@kidseducareacademy.net"

// emailColors is the site palette (CLAUDE.md, section 5). E-mails cannot
// read the site's CSS variables, so the colors are written here, once.
// template.CSS: fixed values of ours, safe in style attributes.
var emailColors = struct {
	Sky, SkySoft, PinkSoft, Blue, Slate, Muted, Border template.CSS
}{
	Sky:      "#4FB3E8", // sky blue: decoration only, never text
	SkySoft:  "#EEF8FD", // page background
	PinkSoft: "#FDEEF4", // details box
	Blue:     "#1D6FA5", // titles, links, buttons (white text: 5.4:1)
	Slate:    "#1F2937", // main text
	Muted:    "#4B5563", // labels and footer (7.6:1 on white)
	Border:   "#E5E7EB",
}

// emailFonts: Fredoka and Nunito load in few mail apps, so each has
// rounded system fallbacks.
var emailFonts = struct{ Title, Text template.CSS }{
	Title: `'Fredoka', 'Trebuchet MS', 'Segoe UI', Helvetica, Arial, sans-serif`,
	Text:  `'Nunito', 'Segoe UI', Helvetica, Arial, sans-serif`,
}

// centerMapsURL opens the center's address in Google Maps.
var centerMapsURL = "https://www.google.com/maps/search/?api=1&query=" + url.QueryEscape(centerName+", "+centerAddress)

// telURL turns a displayed phone number into a tel: link ("+1 614-779-7283"
// → "tel:+16147797283"). Only used with our own constant numbers.
func telURL(phone string) template.URL {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' || r == '+' {
			return r
		}
		return -1
	}, phone)
	return template.URL("tel:" + digits)
}

type htmlFreeText struct {
	Label string
	Lines []string
}

type htmlButton struct {
	Label string
	URL   template.URL // fixed addresses of ours: tel:, https://
}

type htmlCenter struct {
	Name, Address, Hours string
	Phone1, Phone2       string
	Phone1Tel, Phone2Tel template.URL
}

type htmlData struct {
	Title, Preheader string
	ForParent        bool
	Greeting         string
	Intro, Outro     []string
	Fields           []row
	Free             *htmlFreeText
	Button           *htmlButton
	Center           htmlCenter
	SiteURL          string // from the configuration (http or https, checked at startup)
	SiteLabel        string // SiteURL without "https://"
	LogoCID          string
	C                any
	Fonts            any
}

// html writes the HTML version of c. siteURL is the public address of the
// site, used for the admin button and the footer link.
func (c content) html(siteURL string) (string, error) {
	data := htmlData{
		Title:     c.Title,
		ForParent: c.ForParent,
		Greeting:  c.Greeting,
		Intro:     c.Intro,
		Outro:     c.Outro,
		Fields:    c.Fields,
		Center: htmlCenter{
			Name: centerName, Address: centerAddress, Hours: centerHours,
			Phone1: centerPhone1, Phone2: centerPhone2,
			Phone1Tel: telURL(centerPhone1), Phone2Tel: telURL(centerPhone2),
		},
		SiteURL:   siteURL,
		SiteLabel: strings.TrimPrefix(strings.TrimPrefix(siteURL, "https://"), "http://"),
		LogoCID:   logoContentID,
		C:         emailColors,
		Fonts:     emailFonts,
	}

	// The preview line shown next to the subject in the inbox.
	data.Preheader = c.Subject
	if c.ForParent && len(c.Intro) > 0 {
		data.Preheader = c.Intro[0]
	}

	if c.Free != nil {
		data.Free = &htmlFreeText{Label: c.Free.Label, Lines: strings.Split(strings.ReplaceAll(c.Free.Value, "\r\n", "\n"), "\n")}
	}

	switch {
	case c.Button != nil:
		data.Button = &htmlButton{Label: c.Button.Label, URL: template.URL(c.Button.URL)}
	case c.ForParent:
		data.Button = &htmlButton{Label: "Call us", URL: telURL(centerPhone1)}
	case c.AdminPath != "":
		// html/template still checks this link: only http and https pass.
		data.Button = &htmlButton{Label: "Open the admin area", URL: template.URL(safeHTTPURL(siteURL + c.AdminPath))}
	}

	var b bytes.Buffer
	if err := emailTemplate.Execute(&b, data); err != nil {
		return "", fmt.Errorf("render e-mail: %w", err)
	}
	return b.String(), nil
}

// safeHTTPURL returns u if it is an http or https address, "#" otherwise.
func safeHTTPURL(u string) string {
	parsed, err := url.Parse(u)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		return "#"
	}
	return u
}
