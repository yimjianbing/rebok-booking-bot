package main

import (
	"context"
	"flag"
	"fmt"

	"github.com/yimjianbing/rebok-booking-bot/internal/config"
)

func runBook(ctx context.Context, flags []string) error {

	fs := flag.NewFlagSet("book", flag.ContinueOnError)

	dryRun := fs.Bool("dry-run", false, "dry run (no changes made)")

	noDB := fs.Bool("no-db", false, "do not connect to prod database")

	if err := fs.Parse(flags); err != nil {
		return err
	}

	if *noDB && !*dryRun { // noDB is set to true, but dryRun set to false (real run)
		return fmt.Errorf("--no-db requires --dry-run (a real run must write bookings to the DB)")
	}

	env, err := config.LoadEnv()
	if err != nil {
		return fmt.Errorf("load env: %w", err)
	}

	fmt.Printf("env: %+v\n", env)

	if *dryRun {
		fmt.Println("dry run ran")
	} else {
		fmt.Println("non dry run runbook ran")
	}
	return nil

}	