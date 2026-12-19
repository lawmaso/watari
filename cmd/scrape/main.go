package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"watari/internal/models"
	"watari/internal/scraper"
)

func main() {
	verbose := flag.Bool("v", false, "whether user info should be verbose")
	iters := flag.Int("iters", 1, "how many scrapes to run")
	flag.Parse()

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	client := scraper.NewClient()

	for range *iters {
		for _, lb := range []models.Leaderboard{
			models.MonthlyLeaderboard,
			models.GlobalLeaderboard,
		} {
			users, stats, err := client.ScrapeUsers(ctx, lb)
			if err != nil {
				fmt.Printf("%v: scrape failed: %w\n", lb.DBKind(), err)
				continue
			}

			printFmt := "%s [users=%d | connect=%v | scrape=%v]"
			print := fmt.Sprintf(printFmt, lb.String(), len(users), stats.Connect, stats.Duration)
			fmt.Println(print)
			fmt.Println(strings.Repeat("-", len(print)))

			for _, u := range users {
				if !*verbose {
					fmt.Println("  ", u.String())
				} else {
					fmt.Println("  ", u.DetailedString())
				}
			}

			fmt.Println()
		}
	}
}
