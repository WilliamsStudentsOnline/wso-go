package daily_messages_update

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/WilliamsStudentsOnline/wso-go/jobs/wms"
)

const FeedURL = "https://events.williams.edu/wp-json/wms/events/v1/list/dm"

func Update(client *http.Client, url, outDir, todayLink string, now time.Time) error {
	raw, err := wms.Fetch(client, url)
	if err != nil {
		return err
	}

	date := now.In(eastern).Format("2006-01-02")
	out, skipped, err := Normalize(raw, date, now)
	if err != nil {
		return fmt.Errorf("normalize: %w", err)
	}
	b, err := json.Marshal(out)
	if err != nil {
		return err
	}

	dest := filepath.Join(outDir, out.Date+".json")
	if err := wms.AtomicWrite(dest, b); err != nil {
		return fmt.Errorf("write %s: %w", dest, err)
	}
	if todayLink != "" {
		target, err := filepath.Rel(filepath.Dir(todayLink), dest)
		if err != nil {
			return err
		}
		if err := wms.AtomicSymlink(target, todayLink); err != nil {
			return fmt.Errorf("link %s: %w", todayLink, err)
		}
	}
	for _, err := range skipped {
		log.Printf("skipped: %v", err)
	}
	return nil
}

func UpdateDay(client *http.Client, feedURL, outDir, date string, now time.Time) error {
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return fmt.Errorf("bad date %q: %w", date, err)
	}
	u, err := url.Parse(feedURL)
	if err != nil {
		return err
	}
	q := u.Query()
	q.Set("start_date", date)
	u.RawQuery = q.Encode()

	raw, err := wms.Fetch(client, u.String())
	if err != nil {
		return err
	}
	out, skipped, err := Normalize(raw, date, now)
	if err != nil {
		return fmt.Errorf("normalize: %w", err)
	}
	// feedDate would pick other run dates of multi-day messages
	out.Date = date

	dest := filepath.Join(outDir, date+".json")
	if countMessages(out) == 0 && hasMessages(dest) {
		log.Printf("%s: upstream returned nothing, keeping existing file", date)
		return nil
	}
	b, err := json.Marshal(out)
	if err != nil {
		return err
	}
	if err := wms.AtomicWrite(dest, b); err != nil {
		return fmt.Errorf("write %s: %w", dest, err)
	}
	for _, err := range skipped {
		log.Printf("%s skipped: %v", date, err)
	}
	return nil
}

func UpdateRange(client *http.Client, feedURL, outDir string, from, to time.Time, pause time.Duration, now time.Time) []error {
	var errs []error
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		if d.After(from) {
			time.Sleep(pause)
		}
		date := d.Format("2006-01-02")
		if err := UpdateDay(client, feedURL, outDir, date, now); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", date, err))
		}
	}
	return errs
}

func countMessages(out Export) int {
	n := 0
	for _, c := range out.Categories {
		n += len(c.Messages)
	}
	return n
}

func hasMessages(path string) bool {
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var existing Export
	return json.Unmarshal(b, &existing) == nil && countMessages(existing) > 0
}
