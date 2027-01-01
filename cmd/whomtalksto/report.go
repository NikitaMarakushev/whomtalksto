package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"whomtalksto/internal/store"
)

func report(args []string) error {
	fs := flag.NewFlagSet("report", flag.ExitOnError)
	path := fs.String("db", "whomtalksto.db", "database file")
	format := fs.String("format", "table", "table, json or mermaid")
	fs.Parse(args)

	if _, err := os.Stat(*path); err != nil {
		return err
	}
	s, err := store.Open(*path)
	if err != nil {
		return err
	}
	defer s.Close()
	records, err := s.List()
	if err != nil {
		return err
	}

	switch *format {
	case "table":
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "PROCESS\tDIR\tPEER\tPORT\tSEEN\tLAST")
		for _, r := range records {
			fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%d\t%s\n", r.Process, r.Dir, r.Peer, r.Port,
				r.Seen, time.Unix(r.LastSeen, 0).Format(time.DateTime))
		}
		return w.Flush()
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(records)
	case "mermaid":
		mermaid(records)
		return nil
	}
	return fmt.Errorf("unknown format %q", *format)
}

func mermaid(records []store.Record) {
	ids := map[string]string{}
	node := func(name string) string {
		if id, ok := ids[name]; ok {
			return id
		}
		id := fmt.Sprintf("n%d", len(ids))
		ids[name] = id
		fmt.Printf("  %s[\"%s\"]\n", id, strings.ReplaceAll(name, `"`, "'"))
		return id
	}
	fmt.Println("graph LR")
	for _, r := range records {
		from, to := node(r.Process), node(r.Peer)
		if r.Dir == "in" {
			from, to = to, from
		}
		fmt.Printf("  %s -->|%d| %s\n", from, r.Port, to)
	}
}
