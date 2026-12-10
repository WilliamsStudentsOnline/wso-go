package catalog_update_test

import (
	"os"
	"testing"
	"time"

	. "github.com/WilliamsStudentsOnline/wso-go/jobs/catalog_update"
	testify "github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseTermDates(t *testing.T) {
	assert := testify.New(t)
	// catalog.williams.edu 2026-2027 academic calendar (2026-12)
	page, err := os.ReadFile("testdata/academic-calendar-2027.html")
	require.NoError(t, err)
	dates, err := ParseTermDates(page, 2027)
	require.NoError(t, err)

	day := func(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }
	fall := dates[1271]
	assert.Equal(day(2026, time.September, 10), fall.Start)
	assert.Equal(day(2026, time.December, 11), fall.End)
	// reading period and Thanksgiving weekdays; Mountain Day is TBA
	assert.Equal([]time.Time{
		day(2026, time.October, 12), day(2026, time.October, 13),
		day(2026, time.November, 25), day(2026, time.November, 26), day(2026, time.November, 27),
	}, fall.Skip)

	winter := dates[1272]
	assert.Equal(day(2027, time.January, 5), winter.Start)
	assert.Equal(day(2027, time.January, 29), winter.End)
	assert.Equal([]time.Time{day(2027, time.January, 18)}, winter.Skip)

	spring := dates[1273]
	assert.Equal(day(2027, time.February, 3), spring.Start)
	assert.Equal(day(2027, time.May, 14), spring.End)
	// Claiming Williams, Winter Carnival Friday, and spring break across March and April
	require.Len(t, spring.Skip, 12)
	assert.Equal(day(2027, time.February, 4), spring.Skip[0])
	assert.Equal(day(2027, time.February, 19), spring.Skip[1])
	assert.Equal(day(2027, time.March, 22), spring.Skip[2])
	assert.Equal(day(2027, time.April, 2), spring.Skip[11])

	_, err = ParseTermDates([]byte("<table><tr><td>May</td><td>1</td><td>Friday</td><td>Something else</td></tr></table>"), 2027)
	assert.Error(err)
}
