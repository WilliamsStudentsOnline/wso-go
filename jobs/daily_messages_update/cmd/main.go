package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"
	_ "time/tzdata"

	"github.com/WilliamsStudentsOnline/wso-go/jobs/daily_messages_update"
)

const requestPause = time.Second

func main() {
	var outDir string
	var todayLink string
	var url string
	var from string
	var to string
	var ahead int

	flag.StringVar(&outDir, "outdir", "./daily_messages", "directory to write YYYY-MM-DD.json files")
	flag.StringVar(&todayLink, "today", "", "path to symlink for today's messages (optional)")
	flag.StringVar(&url, "url", daily_messages_update.FeedURL, "daily messages feed URL")
	flag.StringVar(&from, "from", "", "backfill start date YYYY-MM-DD; only this range is fetched")
	flag.StringVar(&to, "to", "", "backfill end date YYYY-MM-DD (default: from)")
	flag.IntVar(&ahead, "ahead", 3, "also write this many upcoming days after today")

	flag.Parse()

	if err := os.MkdirAll(outDir, 0755); err != nil {
		log.Fatalf("Unable to create output directory: %v", err)
	}

	client := &http.Client{Timeout: 20 * time.Second}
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
		errs := daily_messages_update.UpdateRange(client, url, outDir, start, end, requestPause, now)
		for _, err := range errs {
			log.Printf("Error: %v", err)
		}
		if len(errs) > 0 {
			log.Fatalf("%d day(s) failed", len(errs))
		}
		log.Println("Done.")
		return
	}

	if err := daily_messages_update.Update(client, url, outDir, todayLink, now); err != nil {
		log.Fatalf("Error updating daily messages: %v", err)
	}

	if ahead > 0 {
		eastern, err := time.LoadLocation("America/New_York")
		if err != nil {
			log.Fatalf("Unable to load timezone: %v", err)
		}
		today := now.In(eastern)
		tomorrow := time.Date(today.Year(), today.Month(), today.Day()+1, 0, 0, 0, 0, time.UTC)
		time.Sleep(requestPause)
		// upcoming days are best effort; today's file is what the timer must keep fresh
		for _, err := range daily_messages_update.UpdateRange(client, url, outDir, tomorrow, tomorrow.AddDate(0, 0, ahead-1), requestPause, now) {
			log.Printf("Upcoming: %v", err)
		}
	}

	log.Println("Done.")
}
