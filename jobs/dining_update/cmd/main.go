package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/WilliamsStudentsOnline/wso-go/config"
	"github.com/WilliamsStudentsOnline/wso-go/jobs/dining_update"
)

func main() {
	var outDir string
	var todayLink string
	var vendorInfoPath string
	var force bool
	var dateStr string
	var configPath string

	flag.StringVar(&outDir, "outdir", "./menus", "directory to write YYYY-MM-DD.json menu files")
	flag.StringVar(&todayLink, "today", "", "path to symlink for today's menu (optional)")
	flag.StringVar(&vendorInfoPath, "vi", "", "path to vendor info YAML file (default: embedded)")
	flag.BoolVar(&force, "force", false, "force refresh even if today's file already exists")
	flag.StringVar(&dateStr, "date", "", "fetch week containing YYYY/MM/DD (default: today)")
	flag.StringVar(&configPath, "config", "", "config file; enables wso-gpu summaries when gpu_url is set")

	flag.Parse()

	// parse date
	var fetchDate time.Time
	if dateStr == "" {
		fetchDate = time.Now()
	} else {
		var err error
		fetchDate, err = time.Parse("2006/01/02", dateStr)
		if err != nil {
			log.Fatalf("Invalid -date. Expected YYYY/MM/DD. Got: %s", dateStr)
		}
	}

	if err := os.MkdirAll(outDir, 0755); err != nil {
		log.Fatalf("Unable to create output directory: %v", err)
	}

	// find todays date for symlink update
	today := time.Now().Format("2006-01-02")
	todayFile := filepath.Join(outDir, today+".json")

	refresh := force
	if _, err := os.Stat(todayFile); err != nil {
		refresh = true
	}

	if refresh {
		if err := dining_update.UpdateDining(outDir, vendorInfoPath, fetchDate); err != nil {
			log.Fatalf("Error updating dining menus: %v", err)
		}
	}

	// update symlink so dining.json is accurate
	if todayLink != "" {
		_ = os.Remove(todayLink)
		if err := os.Symlink(todayFile, todayLink); err != nil {
			log.Fatalf("Failed to update symlink: %v", err)
		}
	}

	if configPath != "" {
		summarize(configPath, todayFile)
	}

	log.Println("Done.")
}

// best effort (retried hourly)
func summarize(configPath, todayFile string) {
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		log.Printf("Skipping summaries, config: %v", err)
		return
	}
	if cfg.GPUURL == "" {
		return
	}
	client, err := dining_update.GPUClient(cfg.GPUCAFile)
	if err != nil {
		log.Printf("Skipping summaries, gpu client: %v", err)
		return
	}
	if err := dining_update.AddSummaries(client, cfg.GPUURL, cfg.Secrets.GPUToken, todayFile); err != nil {
		log.Printf("Dining summaries failed: %v", err)
	}
}
