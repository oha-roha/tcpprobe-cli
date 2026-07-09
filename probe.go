package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Target struct {
	Name    string
	Address string
}

type Config struct {
	Workers  int
	Timeout  time.Duration
	Attempts int
}

type Result struct {
	Target   Target
	Success  bool
	Attempts int
	Latency  time.Duration
	Error    string
}

func ParseTargets(r io.Reader) ([]Target, error) {
	scanner := bufio.NewScanner(r)
	targets := make([]Target, 0)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		var name, address string
		switch len(fields) {
		case 1:
			name = fields[0]
			address = fields[0]
		case 2:
			name = fields[0]
			address = fields[1]
		default:
			return nil, fmt.Errorf("line %d: expected one or two fields", lineNumber)
		}
		if err := validateAddress(address); err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNumber, err)
		}
		targets = append(targets, Target{Name: name, Address: address})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return targets, nil
}

func validateAddress(address string) error {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("address %q must use host:port form", address)
	}
	if host == "" {
		return fmt.Errorf("address %q has an empty host", address)
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return fmt.Errorf("address %q has an invalid port", address)
	}
	return nil
}

func Run(ctx context.Context, targets []Target, cfg Config) []Result {
	if cfg.Workers < 1 {
		cfg.Workers = 1
	}
	if cfg.Attempts < 1 {
		cfg.Attempts = 1
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 2 * time.Second
	}
	results := make([]Result, len(targets))
	jobs := make(chan int)
	var waitGroup sync.WaitGroup
	for worker := 0; worker < cfg.Workers; worker++ {
		waitGroup.Add(1)
		go func() {
			defer waitGroup.Done()
			for index := range jobs {
				results[index] = probeTarget(ctx, targets[index], cfg)
			}
		}()
	}
	for index := range targets {
		jobs <- index
	}
	close(jobs)
	waitGroup.Wait()
	return results
}

func probeTarget(ctx context.Context, target Target, cfg Config) Result {
	result := Result{Target: target}
	var lastError error
	for attempt := 1; attempt <= cfg.Attempts; attempt++ {
		result.Attempts = attempt
		dialer := net.Dialer{Timeout: cfg.Timeout}
		start := time.Now()
		connection, err := dialer.DialContext(ctx, "tcp", target.Address)
		elapsed := time.Since(start)
		if err != nil {
			lastError = err
			continue
		}
		connection.Close()
		result.Success = true
		result.Latency = elapsed
		result.Error = ""
		return result
	}
	if lastError != nil {
		result.Error = lastError.Error()
	}
	return result
}
