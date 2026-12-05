package dining_update

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func AddSummaries(client *http.Client, gpuURL, token, path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var menu ExportDining
	if err := json.Unmarshal(raw, &menu); err != nil {
		return err
	}
	if hasSummaries(menu) {
		return nil
	}

	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(gpuURL, "/")+"/api/v1/dining/summaries", bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("wso-gpu: %s: %s", resp.Status, bytes.TrimSpace(msg))
	}
	var out struct {
		Data struct {
			// hall -> meal -> summary
			Summaries map[string]map[string]string `json:"summaries"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return err
	}

	n := 0
	for hall, meals := range out.Data.Summaries {
		for name, summary := range meals {
			if meal := menu.Vendors[hall].Meals[name]; meal != nil {
				meal.Summary = summary
				n++
			}
		}
	}
	if n == 0 {
		return nil
	}
	return writeJSON(path, menu)
}

func hasSummaries(menu ExportDining) bool {
	for _, v := range menu.Vendors {
		for _, m := range v.Meals {
			if m != nil && m.Summary != "" {
				return true
			}
		}
	}
	return false
}

// atomic replace
func writeJSON(path string, v any) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".dining-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := json.NewEncoder(tmp).Encode(v); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0644); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
