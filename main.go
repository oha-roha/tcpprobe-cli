package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"text/tabwriter"
	"time"
)

const exitOK = 0
const exitProbeFailure = 1
const exitUsage = 2

type options struct {
	workers  int
	timeout  time.Duration
	attempts int
	format   string
	verbose  bool
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("tcpprobe", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var opts options
	flags.IntVar(&opts.workers, "workers", 8, "number of concurrent probe workers")
	flags.DurationVar(&opts.timeout, "timeout", 2*time.Second, "per-attempt connect timeout")
	flags.IntVar(&opts.attempts, "attempts", 3, "attempts per target")
	flags.StringVar(&opts.format, "format", "text", "output format: text or json")
	flags.BoolVar(&opts.verbose, "verbose", false, "print final errors after the text table")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: tcpprobe [flags] targets.txt")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return exitUsage
	}
	if flags.NArg() != 1 {
		flags.Usage()
		return exitUsage
	}
	if opts.workers < 1 || opts.attempts < 1 {
		fmt.Fprintln(stderr, "workers and attempts must be positive")
		return exitUsage
	}
	if opts.format != "text" && opts.format != "json" {
		fmt.Fprintln(stderr, "format must be text or json")
		return exitUsage
	}
	targetFile, err := os.Open(flags.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "open targets: %v\n", err)
		return exitUsage
	}
	defer targetFile.Close()
	targets, err := ParseTargets(targetFile)
	if err != nil {
		fmt.Fprintf(stderr, "parse targets: %v\n", err)
		return exitUsage
	}
	if len(targets) == 0 {
		fmt.Fprintln(stderr, "no targets found")
		return exitUsage
	}
	cfg := Config{Workers: opts.workers, Timeout: opts.timeout, Attempts: opts.attempts}
	results := Run(context.Background(), targets, cfg)
	if opts.format == "json" {
		if err := writeJSON(stdout, results); err != nil {
			fmt.Fprintf(stderr, "write json: %v\n", err)
			return exitUsage
		}
	} else {
		writeText(stdout, results, opts.verbose)
	}
	for _, result := range results {
		if !result.Success {
			return exitProbeFailure
		}
	}
	return exitOK
}

func writeJSON(w io.Writer, results []Result) error {
	payload := struct {
		Results []Result `json:"results"`
	}{Results: results}
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(payload)
}

func writeText(w io.Writer, results []Result, verbose bool) {
	writer := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(writer, "TARGET\tADDRESS\tSTATUS\tLATENCY\tATTEMPTS")
	for _, result := range results {
		status := "ok"
		latency := result.Latency.Round(time.Microsecond).String()
		if !result.Success {
			status = "fail"
			latency = "-"
		}
		fmt.Fprintf(writer, "%s\t%s\t%s\t%s\t%d\n", result.Target.Name, result.Target.Address, status, latency, result.Attempts)
	}
	writer.Flush()
	if !verbose {
		return
	}
	for _, result := range results {
		if !result.Success && result.Error != "" {
			fmt.Fprintf(w, "%s: %s\n", result.Target.Name, result.Error)
		}
	}
}
