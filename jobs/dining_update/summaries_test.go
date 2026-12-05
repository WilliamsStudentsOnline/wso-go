package dining_update

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeMenu(t *testing.T, menu ExportDining) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "2026-12-05.json")
	raw, err := json.Marshal(menu)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, raw, 0644))
	return path
}

func readMenu(t *testing.T, path string) ExportDining {
	t.Helper()
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	var menu ExportDining
	require.NoError(t, json.Unmarshal(raw, &menu))
	return menu
}

func menuWith(summary string) ExportDining {
	return ExportDining{Vendors: map[string]Vendor{
		"driscoll": {Name: "Driscoll", Meals: map[string]*Meal{
			"dinner": {Name: "dinner", Summary: summary},
			"lunch":  {Name: "lunch"},
		}},
	}}
}

func TestAddSummariesWritesMeals(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v1/dining/summaries", r.URL.Path)
		assert.Equal(t, "Bearer tok", r.Header.Get("Authorization"))
		w.Write([]byte(`{"status":200,"data":{"summaries":{"driscoll":{"dinner":"Halal Jerk Chicken, BBQ Pulled Pork"},"mission":{"dinner":"Tacos"}}}}`))
	}))
	defer srv.Close()
	path := writeMenu(t, menuWith(""))

	require.NoError(t, AddSummaries(srv.Client(), srv.URL+"/", "tok", path))

	meals := readMenu(t, path).Vendors["driscoll"].Meals
	assert.Equal(t, "Halal Jerk Chicken, BBQ Pulled Pork", meals["dinner"].Summary)
	assert.Empty(t, meals["lunch"].Summary)
}

func TestAddSummariesSkipsSummarizedMenu(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("wso-gpu called for an already summarized menu")
	}))
	defer srv.Close()
	path := writeMenu(t, menuWith("Halal Jerk Chicken"))

	require.NoError(t, AddSummaries(srv.Client(), srv.URL, "tok", path))
}

func TestAddSummariesLeavesMenuOnError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	}))
	defer srv.Close()
	path := writeMenu(t, menuWith(""))
	before, _ := os.ReadFile(path)

	assert.Error(t, AddSummaries(srv.Client(), srv.URL, "bad", path))

	after, _ := os.ReadFile(path)
	assert.Equal(t, before, after)
}
