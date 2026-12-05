package events_update

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"path/filepath"
	"sort"
	"time"

	"github.com/WilliamsStudentsOnline/wso-go/jobs/wms"
)

const (
	FeedURL     = "https://events.williams.edu/wp-json/wms/events/v1/list"
	MaxSpanDays = 14
	dateLayout  = "2006-01-02"
)

var perPage = 500

type Day struct {
	Date       string        `json:"date"`
	UpdateTime string        `json:"updateTime"`
	Events     []wms.Message `json:"events"`
}

func Normalize(raw []byte) ([]wms.Message, []error, error) {
	trimmed := bytes.TrimSpace(raw)
	if !bytes.HasPrefix(trimmed, []byte("[")) {
		return nil, nil, fmt.Errorf("expected JSON array, got %q", snippet(trimmed))
	}
	var items []json.RawMessage
	if err := json.Unmarshal(trimmed, &items); err != nil {
		return nil, nil, err
	}
	var out []wms.Message
	var skipped []error
	for i, item := range items {
		var r wms.RawMessage
		if err := json.Unmarshal(item, &r); err != nil {
			skipped = append(skipped, fmt.Errorf("item %d: %w", i, err))
			continue
		}
		m := wms.NormalizeMessage(r)
		if m.Event == nil || m.Event.Start == "" {
			skipped = append(skipped, fmt.Errorf("item %d (id %d): no start time", i, m.ID))
			continue
		}
		out = append(out, m)
	}
	return out, skipped, nil
}

func snippet(b []byte) []byte {
	if len(b) > 80 {
		return b[:80]
	}
	return b
}

func eventDays(e *wms.Event) []string {
	start, err := time.Parse(time.RFC3339, e.Start)
	if err != nil {
		return nil
	}
	start = start.In(wms.Eastern)
	end, err := time.Parse(time.RFC3339, e.End)
	if err != nil || !end.After(start) {
		end = start
	}
	end = end.In(wms.Eastern)
	// midnight end belongs to previous day
	if end.After(start) && end.Hour() == 0 && end.Minute() == 0 && end.Second() == 0 {
		end = end.Add(-time.Second)
	}
	first := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, time.UTC)
	last := time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, time.UTC)
	if last.Sub(first) >= MaxSpanDays*24*time.Hour {
		return []string{first.Format(dateLayout)}
	}
	var days []string
	for d := first; !d.After(last); d = d.AddDate(0, 0, 1) {
		days = append(days, d.Format(dateLayout))
	}
	return days
}

func Bucket(events []wms.Message, from, to time.Time) map[string][]wms.Message {
	days := map[string][]wms.Message{}
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		days[d.Format(dateLayout)] = []wms.Message{}
	}
	for _, m := range events {
		for _, d := range eventDays(m.Event) {
			if list, ok := days[d]; ok {
				days[d] = append(list, m)
			}
		}
	}
	for _, list := range days {
		sort.SliceStable(list, func(i, j int) bool {
			a, b := list[i], list[j]
			if a.Event.Start != b.Event.Start {
				return a.Event.Start < b.Event.Start
			}
			if a.Title != b.Title {
				return a.Title < b.Title
			}
			return a.ID < b.ID
		})
	}
	return days
}

func UpdateRange(client *http.Client, feedURL, outDir string, from, to, now time.Time) error {
	if to.Before(from) {
		return fmt.Errorf("range ends before it starts")
	}
	u, err := url.Parse(feedURL)
	if err != nil {
		return err
	}
	q := u.Query()
	// catch multi-day events that started earlier
	q.Set("start_date", from.AddDate(0, 0, -MaxSpanDays).Format(dateLayout))
	q.Set("end_date", to.AddDate(0, 0, 1).Format(dateLayout))
	q.Set("per_page", fmt.Sprint(perPage))
	u.RawQuery = q.Encode()

	raw, err := wms.Fetch(client, u.String())
	if err != nil {
		return err
	}
	events, skipped, err := Normalize(raw)
	if err != nil {
		return fmt.Errorf("normalize: %w", err)
	}
	if len(events)+len(skipped) >= perPage {
		return fmt.Errorf("got %d items, feed may be truncated", len(events)+len(skipped))
	}
	days := Bucket(events, from, to)
	total := 0
	for _, list := range days {
		total += len(list)
	}
	if total == 0 {
		return fmt.Errorf("no events between %s and %s, keeping existing files", from.Format(dateLayout), to.Format(dateLayout))
	}

	updateTime := now.In(wms.Eastern).Format(time.RFC3339)
	for date, list := range days {
		b, err := json.Marshal(Day{Date: date, UpdateTime: updateTime, Events: list})
		if err != nil {
			return err
		}
		dest := filepath.Join(outDir, date+".json")
		if err := wms.AtomicWrite(dest, b); err != nil {
			return fmt.Errorf("write %s: %w", dest, err)
		}
	}
	for _, err := range skipped {
		log.Printf("skipped: %v", err)
	}
	return nil
}

func Backfill(client *http.Client, feedURL, outDir string, from, to time.Time, chunkDays int, pause time.Duration, now time.Time) []error {
	var errs []error
	for start := from; !start.After(to); start = start.AddDate(0, 0, chunkDays) {
		if start.After(from) {
			time.Sleep(pause)
		}
		end := start.AddDate(0, 0, chunkDays-1)
		if end.After(to) {
			end = to
		}
		if err := UpdateRange(client, feedURL, outDir, start, end, now); err != nil {
			errs = append(errs, fmt.Errorf("%s..%s: %w", start.Format(dateLayout), end.Format(dateLayout), err))
		}
	}
	return errs
}
