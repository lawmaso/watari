package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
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

	pager := os.Getenv("PAGER")
	if pager == "" {
		pager = "less"
	}

	cmd := exec.Command(pager)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	stdin, err := cmd.StdinPipe()
	if err != nil {
		panic(err)
	}
	if err := cmd.Start(); err != nil {
		panic(err)
	}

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
				fmt.Fprintf(stdin, "%v: scrape failed: %v\n", lb.DBKind(), err)
				continue
			}

			printFmt := "%s [users=%d | connect=%v | scrape=%v]"
			print := fmt.Sprintf(printFmt, lb.String(), len(users), stats.Connect, stats.Duration)
			fmt.Fprintln(stdin, print)
			fmt.Fprintln(stdin, strings.Repeat("-", len(print)))

			for _, u := range users {
				if !*verbose {
					fmt.Fprintln(stdin, "  ", u.String())
				} else {
					fmt.Fprintln(stdin, "  ", u.DetailedString())
				}
			}

			fmt.Fprintln(stdin)
		}
	}

	stdin.Close()
	cmd.Wait()
}
