package dining_update

import (
	"encoding/json"
	"encoding/pem"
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
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("wso-gpu called for an already summarized menu")
	}))
	defer srv.Close()
	path := writeMenu(t, menuWith("Halal Jerk Chicken"))

	require.NoError(t, AddSummaries(srv.Client(), srv.URL, "tok", path))
}

func TestAddSummariesLeavesMenuOnError(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	}))
	defer srv.Close()
	path := writeMenu(t, menuWith(""))
	before, _ := os.ReadFile(path)

	assert.Error(t, AddSummaries(srv.Client(), srv.URL, "bad", path))

	after, _ := os.ReadFile(path)
	assert.Equal(t, before, after)
}

func summariesTLSServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":200,"data":{"summaries":{"driscoll":{"dinner":"Tacos"}}}}`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestGPUClientTrustsCAFile(t *testing.T) {
	srv := summariesTLSServer(t)
	caFile := filepath.Join(t.TempDir(), "wso-gpu.crt")
	require.NoError(t, os.WriteFile(caFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw}), 0644))
	path := writeMenu(t, menuWith(""))

	client, err := GPUClient(caFile)
	require.NoError(t, err)
	require.NoError(t, AddSummaries(client, srv.URL, "tok", path))

	assert.Equal(t, "Tacos", readMenu(t, path).Vendors["driscoll"].Meals["dinner"].Summary)
}

func TestGPUClientRejectsUntrusted(t *testing.T) {
	srv := summariesTLSServer(t)
	client, err := GPUClient("")
	require.NoError(t, err)

	assert.Error(t, AddSummaries(client, srv.URL, "tok", writeMenu(t, menuWith(""))))
}

func TestGPUClientBadCAFile(t *testing.T) {
	caFile := filepath.Join(t.TempDir(), "wso-gpu.crt")
	require.NoError(t, os.WriteFile(caFile, []byte("not a cert"), 0644))

	_, err := GPUClient(caFile)
	assert.Error(t, err)
}

func TestAddSummariesRefusesPlainHTTP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("token sent over plain http")
	}))
	defer srv.Close()

	assert.Error(t, AddSummaries(srv.Client(), srv.URL, "tok", writeMenu(t, menuWith(""))))
}
