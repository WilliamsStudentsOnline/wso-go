package events_update

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/WilliamsStudentsOnline/wso-go/jobs/wms"
)

var testNow = time.Date(2026, 12, 1, 9, 0, 0, 0, wms.Eastern)

func day(s string) time.Time {
	d, _ := time.Parse(dateLayout, s)
	return d
}

func item(id int, title, start, end string) string {
	return fmt.Sprintf(`{"ID": %d, "type": "event", "title": %q, "venue": "Chapin",
		"meta": {"_EventStartDate": [{"value": %q}], "_EventEndDate": [{"value": %q}]}}`, id, title, start, end)
}

func feed(items ...string) string {
	return "[" + strings.Join(items, ",") + "]"
}

func serve(t *testing.T, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func readDay(t *testing.T, dir, date string) Day {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, date+".json"))
	require.NoError(t, err)
	var d Day
	require.NoError(t, json.Unmarshal(b, &d))
	return d
}

func ids(d Day) []int {
	out := []int{}
	for _, m := range d.Events {
		out = append(out, m.ID)
	}
	return out
}

func TestNormalizeSkipsItemsWithoutStart(t *testing.T) {
	raw := feed(
		item(1, "ok", "2026-12-02 10:00:00", "2026-12-02 11:00:00"),
		`{"ID": 2, "type": "event", "title": "no meta"}`,
		`{"ID": 3, "type": "announcement", "title": "notice"}`,
		`{"ID": "bad"}`,
	)
	events, skipped, err := Normalize([]byte(raw))
	require.NoError(t, err)
	require.Len(t, events, 1)
	assert.Equal(t, 1, events[0].ID)
	assert.Len(t, skipped, 3)

	_, _, err = Normalize([]byte(`<head><body> This object may be found <a HREF="https://sorry.williams.edu/www/">here</a> </body>`))
	assert.Error(t, err)
}

func TestBucketSpansAndOrder(t *testing.T) {
	raw := feed(
		item(1, "late", "2026-12-02 19:00:00", "2026-12-02 20:00:00"),
		item(2, "early", "2026-12-02 09:00:00", "2026-12-02 10:00:00"),
		item(3, "weekend", "2026-12-04 18:00:00", "2026-12-06 12:00:00"),
		item(4, "exhibit", "2026-11-01 10:00:00", "2027-01-31 17:00:00"),
		item(5, "to midnight", "2026-12-03 22:00:00", "2026-12-04 00:00:00"),
		item(6, "started earlier", "2026-11-30 10:00:00", "2026-12-02 12:00:00"),
	)
	events, _, err := Normalize([]byte(raw))
	require.NoError(t, err)
	days := Bucket(events, day("2026-12-01"), day("2026-12-06"))

	assert.Len(t, days, 6)
	assert.Equal(t, []int{4, 6}, idsOf(days["2026-12-01"]))
	assert.Equal(t, []int{4, 6, 2, 1}, idsOf(days["2026-12-02"]))
	assert.Equal(t, []int{4, 5}, idsOf(days["2026-12-03"]))
	assert.Equal(t, []int{4, 3}, idsOf(days["2026-12-04"]))
	assert.Equal(t, []int{4, 3}, idsOf(days["2026-12-06"]))
	_, outside := days["2026-11-30"]
	assert.False(t, outside)
}

func idsOf(list []wms.Message) []int {
	return ids(Day{Events: list})
}

func TestUpdateRangeRewritesWindowOnly(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "2026-11-01.json")
	require.NoError(t, os.WriteFile(archive, []byte(`{"date":"2026-11-01","events":[{"id":9}]}`), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "2026-12-03.json"), []byte(`{"date":"2026-12-03","events":[{"id":9}]}`), 0644))

	var query string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery
		_, _ = w.Write([]byte(feed(item(1, "talk", "2026-12-02 16:00:00", "2026-12-02 17:00:00"))))
	}))
	defer srv.Close()

	require.NoError(t, UpdateRange(srv.Client(), srv.URL, dir, day("2026-12-01"), day("2026-12-03"), testNow))
	assert.Contains(t, query, "start_date=2026-11-17")
	assert.Contains(t, query, "end_date=2026-12-04")

	assert.Equal(t, []int{}, ids(readDay(t, dir, "2026-12-01")))
	assert.Equal(t, []int{1}, ids(readDay(t, dir, "2026-12-02")))
	assert.Equal(t, []int{}, ids(readDay(t, dir, "2026-12-03")))
	assert.Equal(t, "2026-12-01T09:00:00-05:00", readDay(t, dir, "2026-12-02").UpdateTime)

	b, err := os.ReadFile(archive)
	require.NoError(t, err)
	assert.Contains(t, string(b), `"id":9`)
}

func TestUpdateRangeWritesNothingOnBadFeed(t *testing.T) {
	cases := map[string]string{
		"outage page":  `<head><body> This object may be found <a HREF="https://sorry.williams.edu/www/">here</a> </body>`,
		"empty window": `[]`,
		"truncated":    feed(item(1, "a", "2026-12-02 10:00:00", ""), item(2, "b", "2026-12-02 11:00:00", "")),
	}
	perPage = 2
	t.Cleanup(func() { perPage = 500 })
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			kept := filepath.Join(dir, "2026-12-02.json")
			require.NoError(t, os.WriteFile(kept, []byte("old"), 0644))

			srv := serve(t, body)
			err := UpdateRange(srv.Client(), srv.URL, dir, day("2026-12-01"), day("2026-12-03"), testNow)
			assert.Error(t, err)

			b, _ := os.ReadFile(kept)
			assert.Equal(t, "old", string(b))
			entries, _ := os.ReadDir(dir)
			assert.Len(t, entries, 1)
		})
	}
}

func TestBackfillChunksAndContinues(t *testing.T) {
	dir := t.TempDir()
	var starts []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := r.URL.Query().Get("start_date")
		starts = append(starts, start)
		if len(starts) == 2 {
			http.Error(w, "boom", http.StatusBadGateway)
			return
		}
		_, _ = w.Write([]byte(feed(
			item(1, "a", "2026-10-02 10:00:00", ""),
			item(2, "b", "2026-10-25 10:00:00", ""),
		)))
	}))
	defer srv.Close()

	errs := Backfill(srv.Client(), srv.URL, dir, day("2026-10-01"), day("2026-10-25"), 10, 0, testNow)
	assert.Equal(t, []string{"2026-09-17", "2026-09-27", "2026-10-07"}, starts)
	require.Len(t, errs, 1)
	assert.Contains(t, errs[0].Error(), "2026-10-11..2026-10-20")

	assert.Equal(t, []int{1}, ids(readDay(t, dir, "2026-10-02")))
	assert.Equal(t, []int{2}, ids(readDay(t, dir, "2026-10-25")))
	_, err := os.Stat(filepath.Join(dir, "2026-10-15.json"))
	assert.True(t, os.IsNotExist(err))
}

func TestNormalizeCategory(t *testing.T) {
	raw := feed(
		`{"ID": 1, "title": "talk", "terms": {"event_category": [{"slug": "academic", "name": "Academic/&#8203;Teaching/&#8203;Research"}]},
			"meta": {"_EventStartDate": [{"value": "2026-12-02 16:00:00"}]}}`,
		`{"ID": 2, "title": "walk", "terms": [], "meta": {"_EventStartDate": [{"value": "2026-12-02 17:00:00"}]}}`,
	)
	events, _, err := Normalize([]byte(raw))
	require.NoError(t, err)
	require.Len(t, events, 2)
	assert.Equal(t, "Academic/Teaching/Research", events[0].Category)
	assert.Equal(t, "", events[1].Category)
}
