package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"
	_ "time/tzdata"

	"github.com/WilliamsStudentsOnline/wso-go/jobs/events_update"
	"github.com/WilliamsStudentsOnline/wso-go/jobs/wms"
)

const (
	backfillChunkDays = 30
	requestPause      = time.Second
)

func main() {
	var outDir string
	var url string
	var from string
	var to string
	var days int

	flag.StringVar(&outDir, "outdir", "./events", "directory to write YYYY-MM-DD.json files")
	flag.StringVar(&url, "url", events_update.FeedURL, "events feed URL")
	flag.StringVar(&from, "from", "", "backfill start date YYYY-MM-DD; only this range is fetched")
	flag.StringVar(&to, "to", "", "backfill end date YYYY-MM-DD (default: from)")
	flag.IntVar(&days, "days", 60, "days after today to rewrite on a normal run")

	flag.Parse()

	if err := os.MkdirAll(outDir, 0755); err != nil {
		log.Fatalf("Unable to create output directory: %v", err)
	}

	client := &http.Client{Timeout: 60 * time.Second}
	now := time.Now()

	if from != "" {
		if to == "" {
			to = from
		}
		start, err := time.Parse("2006-01-02", from)
		if err != nil {
			log.Fatalf("Bad -from: %v", err)
		}
		end, err := time.Parse("2006-01-02", to)
		if err != nil {
			log.Fatalf("Bad -to: %v", err)
		}
		errs := events_update.Backfill(client, url, outDir, start, end, backfillChunkDays, requestPause, now)
		for _, err := range errs {
			log.Printf("Error: %v", err)
		}
		if len(errs) > 0 {
			log.Fatalf("%d range(s) failed", len(errs))
		}
		log.Println("Done.")
		return
	}

	today := now.In(wms.Eastern)
	start := time.Date(today.Year(), today.Month(), today.Day()-1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 0, days+1)
	if err := events_update.UpdateRange(client, url, outDir, start, end, now); err != nil {
		log.Fatalf("Error updating events: %v", err)
	}
	log.Println("Done.")
}
