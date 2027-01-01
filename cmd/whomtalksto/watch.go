package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"whomtalksto/internal/collect"
	"whomtalksto/internal/store"
)

func watch(c collect.Collector, args []string) error {
	fs := flag.NewFlagSet("watch", flag.ExitOnError)
	interval := fs.Duration("interval", 5*time.Second, "poll interval")
	path := fs.String("db", "whomtalksto.db", "database file")
	fs.Parse(args)
	if *interval <= 0 {
		return fmt.Errorf("interval must be positive")
	}

	s, err := store.Open(*path)
	if err != nil {
		return err
	}
	defer s.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ticker := time.NewTicker(*interval)
	defer ticker.Stop()

	for {
		conns, err := c.Collect()
		if err != nil {
			return err
		}
		if err := s.Save(conns, time.Now()); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}
