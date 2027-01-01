package main

import (
	"fmt"
	"os"
	"text/tabwriter"

	"whomtalksto/internal/collect"
)

func main() {
	if len(os.Args) != 2 || os.Args[1] != "now" {
		fmt.Fprintln(os.Stderr, "usage: whomtalksto now")
		os.Exit(2)
	}
	var c collect.Collector = collect.Proc{Root: "/proc"}
	conns, err := c.Collect()
	if err != nil {
		fmt.Fprintln(os.Stderr, "whomtalksto:", err)
		os.Exit(1)
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "PROCESS\tPID\tDIR\tPEER\tPORT")
	for _, x := range conns {
		fmt.Fprintf(w, "%s\t%d\t%s\t%s\t%d\n", x.Process, x.PID, x.Dir, x.Peer, x.Port)
	}
	w.Flush()
}
