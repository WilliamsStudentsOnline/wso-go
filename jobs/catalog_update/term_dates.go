package catalog_update

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/WilliamsStudentsOnline/wso-go/lib/redis_util"
	"go.uber.org/zap"
)

const academicCalendarAPI = CatalogSiteURL + "/wp-json/wp/v2/pages?_fields=content&slug="

// first and last class days, and weekdays in between without classes
type TermDates struct {
	Start time.Time
	End   time.Time
	Skip  []time.Time
}

// calendar row descriptions, matched by prefix
var termDateRows = []struct {
	prefix string
	term   int
	start  bool
}{
	{"fall semester classes begin", 1, true},
	{"fall semester classes end", 1, false},
	{"winter study begins", 2, true},
	{"winter study ends", 2, false},
	{"spring semester classes begin", 3, true},
	{"spring semester classes end", 3, false},
}

var dayNumbers = regexp.MustCompile(`\d+`)

// catalog year is the spring year; "2026-2027-academic-calendar" is 2027
func FetchAcademicCalendar(year int) ([]byte, error) {
	httpClient := &http.Client{Timeout: 30 * time.Second}
	res, err := httpClient.Get(fmt.Sprintf("%s%d-%d-academic-calendar", academicCalendarAPI, year-1, year))
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("academic calendar returned HTTP %d for %d", res.StatusCode, year)
	}
	var pages []struct {
		Content struct {
			Rendered string `json:"rendered"`
		} `json:"content"`
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(body, &pages); err != nil {
		return nil, err
	}
	if len(pages) == 0 {
		return nil, fmt.Errorf("no academic calendar page for %d", year)
	}
	return []byte(pages[0].Content.Rendered), nil
}

// month cell is "March" or "March- April"; day cell is "10" or "20-4"
func rowRange(monthCell, dayCell string, year int) (time.Time, time.Time, bool) {
	var months []time.Month
	for _, name := range strings.Split(monthCell, "-") {
		if name = strings.TrimSpace(name); name == "" {
			continue
		}
		m, err := time.Parse("January", name)
		if err != nil {
			return time.Time{}, time.Time{}, false
		}
		months = append(months, m.Month())
	}
	days := dayNumbers.FindAllString(dayCell, -1)
	if len(months) == 0 || len(days) == 0 || len(days) > 2 {
		return time.Time{}, time.Time{}, false
	}
	date := func(m time.Month, day string) time.Time {
		d, _ := strconv.Atoi(day)
		y := year
		if m >= time.July {
			y--
		}
		return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	}
	first := date(months[0], days[0])
	return first, date(months[len(months)-1], days[len(days)-1]), true
}

func noClasses(desc string) bool {
	return strings.Contains(desc, "no classes") || strings.HasSuffix(desc, " break")
}

// keyed by strm; rows are Month | Date(s) | Day(s) | Description
func ParseTermDates(page []byte, year int) (map[int]TermDates, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(page)))
	if err != nil {
		return nil, err
	}
	out := map[int]TermDates{}
	var skips [][2]time.Time
	doc.Find("tr").Each(func(_ int, row *goquery.Selection) {
		cells := row.Find("td").Map(func(_ int, s *goquery.Selection) string {
			// collapses non-breaking spaces too
			return strings.Join(strings.Fields(s.Text()), " ")
		})
		if len(cells) < 4 {
			return
		}
		desc := strings.ToLower(cells[3])
		first, last, ok := rowRange(cells[0], cells[1], year)
		if !ok {
			return
		}
		if noClasses(desc) {
			skips = append(skips, [2]time.Time{first, last})
			return
		}
		for _, r := range termDateRows {
			if !strings.HasPrefix(desc, r.prefix) {
				continue
			}
			strm := 1000 + (year%100)*10 + r.term
			td := out[strm]
			// a range's first day starts a term, its last day ends one
			if r.start {
				td.Start = first
			} else {
				td.End = last
			}
			out[strm] = td
		}
	})
	for strm, td := range out {
		if td.Start.IsZero() || td.End.IsZero() || td.End.Before(td.Start) {
			delete(out, strm)
			continue
		}
		for _, s := range skips {
			for d := s[0]; !d.After(s[1]); d = d.AddDate(0, 0, 1) {
				if d.Before(td.Start) || d.After(td.End) {
					continue
				}
				if wd := d.Weekday(); wd == time.Saturday || wd == time.Sunday {
					continue
				}
				td.Skip = append(td.Skip, d)
			}
		}
		out[strm] = td
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no term dates found in the %d academic calendar", year)
	}
	return out, nil
}

// failures are logged; the catalog itself doesn't depend on them
func UpdateTermDates(client *redis_util.RedisClient, year int, log *zap.SugaredLogger) {
	page, err := FetchAcademicCalendar(year)
	if err != nil {
		log.Warnf("term dates %d: %v", year, err)
		return
	}
	dates, err := ParseTermDates(page, year)
	if err != nil {
		log.Warnf("term dates %d: %v", year, err)
		return
	}
	for strm, td := range dates {
		value := redis_util.CourseTermDates{
			Start: td.Start.Format(time.DateOnly),
			End:   td.End.Format(time.DateOnly),
			Skip:  []string{},
		}
		for _, d := range td.Skip {
			value.Skip = append(value.Skip, d.Format(time.DateOnly))
		}
		payload, err := json.Marshal(value)
		if err != nil {
			log.Warnf("term dates %d: %v", strm, err)
			continue
		}
		if err := client.Set(context.Background(), redis_util.GetCourseTermDatesKey(strm), string(payload)); err != nil {
			log.Warnf("term dates %d: %v", strm, err)
			continue
		}
		log.Infof("term dates %d: %s", strm, payload)
	}
}
