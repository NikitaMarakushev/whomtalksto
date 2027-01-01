package main

import (
	"fmt"
	"os"
	"text/tabwriter"

	"whomtalksto/internal/collect"
)

const usage = "usage: whomtalksto now|watch|report|merge"

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	c := collect.Proc{Root: "/proc"}

	var err error
	switch os.Args[1] {
	case "merge":
		err = merge(os.Args[2:])
	case "now":
		err = now(c)
	case "watch":
		err = watch(c, os.Args[2:])
	case "report":
		err = report(os.Args[2:])
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "whomtalksto:", err)
		os.Exit(1)
	}
}

func now(c collect.Collector) error {
	conns, err := c.Collect()
	if err != nil {
		return err
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "PROCESS\tPID\tDIR\tPEER\tPORT")
	for _, x := range conns {
		fmt.Fprintf(w, "%s\t%d\t%s\t%s\t%d\n", x.Process, x.PID, x.Dir, x.Peer, x.Port)
	}
	return w.Flush()
}
