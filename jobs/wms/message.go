package wms

import (
	"fmt"
	"html"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	nethtml "golang.org/x/net/html"
)

var Eastern = mustLoadLocation("America/New_York")

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

type Message struct {
	ID            int          `json:"id"`
	Type          string       `json:"type"`
	Title         string       `json:"title"`
	Summary       string       `json:"summary"`
	Body          string       `json:"body"`
	BodyHTML      string       `json:"bodyHtml"`
	URL           string       `json:"url"`
	MoreURL       string       `json:"moreUrl"`
	TicketURL     string       `json:"ticketUrl"`
	ImageURL      string       `json:"imageUrl"`
	Audiences     []string     `json:"audiences"`
	RunDates      []string     `json:"runDates"`
	Author        Author       `json:"author"`
	Departments   []Department `json:"departments"`
	Organizations string       `json:"organizations"`
	Category      string       `json:"category"`
	Event         *Event       `json:"event"`
}

type Author struct {
	Name       string `json:"name"`
	Email      string `json:"email"`
	Department string `json:"department"`
}

type Department struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type Event struct {
	Start         string `json:"start"`
	End           string `json:"end"`
	AllDay        bool   `json:"allDay"`
	TimeFormatted string `json:"timeFormatted"`
	Venue         string `json:"venue"`
	Room          string `json:"room"`
}

func NormalizeMessage(r RawMessage) Message {
	m := Message{
		ID:        int(r.ID),
		Type:      string(r.Type),
		Title:     CleanText(string(r.Title)),
		Summary:   htmlToText(string(r.DmText)),
		Body:      htmlToText(string(r.Content)),
		BodyHTML:  strings.TrimSpace(string(r.Content)),
		URL:       stripTracking(string(r.Permalink)),
		MoreURL:   strings.TrimSpace(string(r.WebsiteURL)),
		TicketURL: strings.TrimSpace(string(r.TicketURL)),
		ImageURL:  strings.TrimSpace(string(r.ThumbURLFull)),
		Author: Author{
			Name:       CleanText(string(r.Author)),
			Email:      strings.TrimSpace(string(r.AuthorEmail)),
			Department: CleanText(string(r.LdapDepartment)),
		},
		Organizations: CleanText(string(r.Orgs)),
		Category:      CleanText(string(r.Terms.Category)),
		Audiences:     append([]string{}, r.Terms.Audience...),
		RunDates:      []string{},
		Departments:   []Department{},
	}
	sort.Strings(m.Audiences)

	for i := 0; ; i++ {
		v, ok := r.Meta[fmt.Sprintf("acf_daily_message_run_dates_%d", i)]
		if !ok {
			break
		}
		if d, err := time.Parse("20060102", v); err == nil {
			m.RunDates = append(m.RunDates, d.Format("2006-01-02"))
		}
	}

	for slug, name := range r.DeptsArr {
		m.Departments = append(m.Departments, Department{Slug: slug, Name: CleanText(name)})
	}
	sort.Slice(m.Departments, func(i, j int) bool { return m.Departments[i].Slug < m.Departments[j].Slug })

	if r.Type != "announcement" {
		m.Event = normalizeEvent(r)
	}
	return m
}

func normalizeEvent(r RawMessage) *Event {
	allDay := strings.Trim(string(r.AllDay), `"`)
	return &Event{
		Start:         parseEventTime(r.Meta["_EventStartDate"]),
		End:           parseEventTime(r.Meta["_EventEndDate"]),
		AllDay:        allDay == "1" || allDay == "true",
		TimeFormatted: CleanText(string(r.TimeFormatted)),
		Venue:         CleanText(string(r.Venue)),
		Room:          CleanText(string(r.VenueRoom)),
	}
}

func parseEventTime(v string) string {
	t, err := time.ParseInLocation("2006-01-02 15:04:05", v, Eastern)
	if err != nil || t.Year() < 1900 {
		return ""
	}
	return t.Format(time.RFC3339)
}

func stripTracking(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return strings.TrimSpace(raw)
	}
	q := u.Query()
	for k := range q {
		if strings.HasPrefix(k, "utm_") {
			q.Del(k)
		}
	}
	u.RawQuery = q.Encode()
	u.Fragment = ""
	return u.String()
}

var spaceRun = regexp.MustCompile(`[ \t\x{a0}]+`)

func CleanText(s string) string {
	s = html.UnescapeString(s)
	s = strings.ReplaceAll(s, "\u200b", "")
	return strings.TrimSpace(spaceRun.ReplaceAllString(s, " "))
}

var blockTags = map[string]bool{
	"p": true, "div": true, "li": true, "ul": true, "ol": true, "br": true,
	"h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
	"blockquote": true, "tr": true,
}

func htmlToText(s string) string {
	root, err := nethtml.Parse(strings.NewReader(s))
	if err != nil {
		return CleanText(s)
	}
	var b strings.Builder
	var walk func(n *nethtml.Node)
	walk = func(n *nethtml.Node) {
		if isMoreLink(n) || (n.Type == nethtml.ElementNode && (n.Data == "script" || n.Data == "style")) {
			return
		}
		if n.Type == nethtml.TextNode {
			b.WriteString(strings.ReplaceAll(n.Data, "\n", " "))
		}
		block := n.Type == nethtml.ElementNode && blockTags[n.Data]
		if block {
			b.WriteString("\n")
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
		if block && n.Data != "br" {
			b.WriteString("\n\n")
		}
	}
	walk(root)

	var paras []string
	var cur []string
	flush := func() {
		if len(cur) > 0 {
			paras = append(paras, strings.Join(cur, "\n"))
			cur = nil
		}
	}
	for _, line := range strings.Split(b.String(), "\n") {
		line = CleanText(line)
		if line == "" {
			flush()
			continue
		}
		cur = append(cur, line)
	}
	flush()
	return strings.Join(paras, "\n\n")
}

func isMoreLink(n *nethtml.Node) bool {
	if n.Type != nethtml.ElementNode || n.Data != "a" {
		return false
	}
	for _, a := range n.Attr {
		if a.Key == "class" && strings.Contains(a.Val, "more-link") {
			return true
		}
	}
	return false
}
