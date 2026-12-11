package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"


)



func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: reboks <catalog|book|ocr-test> [flags]")
		os.Exit(2)
	}

	_, err := time.LoadLocation("Asia/Singapore")
	if err != nil {
		log.Fatalf("Asia/Singapore timezone unavailable: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	cmd := os.Args[1]
	flags := os.Args[2:]

	switch cmd {
	case "book":
		err = runBook(ctx, flags)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", cmd)
		os.Exit(2)
	}

	if err != nil {
		log.Fatalf("command %s failed: %v", cmd, err)
	}

}