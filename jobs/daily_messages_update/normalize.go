package daily_messages_update

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/WilliamsStudentsOnline/wso-go/jobs/wms"
)

var eastern = wms.Eastern

type (
	Message    = wms.Message
	Author     = wms.Author
	Department = wms.Department
	Event      = wms.Event
)

type Export struct {
	Date       string     `json:"date"`
	UpdateTime string     `json:"updateTime"`
	Categories []Category `json:"categories"`
}

type Category struct {
	Name     string    `json:"name"`
	Messages []Message `json:"messages"`
}

func Normalize(raw []byte, date string, now time.Time) (Export, []error, error) {
	out := Export{
		Date:       date,
		UpdateTime: now.In(eastern).Format(time.RFC3339),
		Categories: []Category{},
	}

	trimmed := bytes.TrimSpace(raw)
	if bytes.HasPrefix(trimmed, []byte("[")) {
		var empty []json.RawMessage
		if err := json.Unmarshal(trimmed, &empty); err != nil {
			return Export{}, nil, err
		}
		if len(empty) != 0 {
			return Export{}, nil, fmt.Errorf("expected object or empty array, got array of %d", len(empty))
		}
		return out, nil, nil
	}

	var skipped []error
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	if err := expectDelim(dec, '{'); err != nil {
		return Export{}, nil, err
	}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return Export{}, nil, err
		}
		name, ok := tok.(string)
		if !ok {
			return Export{}, nil, fmt.Errorf("unexpected category key %v", tok)
		}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return Export{}, nil, fmt.Errorf("category %q: %w", name, err)
		}
		items, err := categoryItems(value)
		if err != nil {
			skipped = append(skipped, fmt.Errorf("category %q: %w", name, err))
			continue
		}
		cat := Category{Name: wms.CleanText(name), Messages: make([]Message, 0, len(items))}
		for i, item := range items {
			var r wms.RawMessage
			if err := json.Unmarshal(item, &r); err != nil {
				skipped = append(skipped, fmt.Errorf("category %q item %d: %w", name, i, err))
				continue
			}
			cat.Messages = append(cat.Messages, wms.NormalizeMessage(r))
		}
		out.Categories = append(out.Categories, cat)
	}
	if err := expectDelim(dec, '}'); err != nil {
		return Export{}, nil, err
	}
	out.Date = feedDate(out, date)
	return out, skipped, nil
}

func feedDate(out Export, fallback string) string {
	counts := map[string]int{}
	for _, c := range out.Categories {
		for _, m := range c.Messages {
			for _, d := range m.RunDates {
				counts[d]++
			}
		}
	}
	day, err := time.Parse("2006-01-02", fallback)
	if err != nil {
		return fallback
	}
	prev := day.AddDate(0, 0, -1).Format("2006-01-02")
	best := fallback
	for d, n := range counts {
		if d != fallback && d != prev {
			continue
		}
		if n > counts[best] || (n == counts[best] && best != fallback && d < best) {
			best = d
		}
	}
	return best
}

func categoryItems(value json.RawMessage) ([]json.RawMessage, error) {
	if !wms.IsObject(value) {
		var items []json.RawMessage
		err := json.Unmarshal(value, &items)
		return items, err
	}
	var byKey map[string]json.RawMessage
	if err := json.Unmarshal(value, &byKey); err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(byKey))
	for k := range byKey {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if len(keys[i]) != len(keys[j]) {
			return len(keys[i]) < len(keys[j])
		}
		return keys[i] < keys[j]
	})
	items := make([]json.RawMessage, 0, len(keys))
	for _, k := range keys {
		items = append(items, byKey[k])
	}
	return items, nil
}

func expectDelim(dec *json.Decoder, want json.Delim) error {
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	if d, ok := tok.(json.Delim); !ok || d != want {
		return fmt.Errorf("expected %q, got %v", want, tok)
	}
	return nil
}
