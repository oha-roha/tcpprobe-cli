package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"strings"
	"testing"
	"time"
)

func TestParseTargets(t *testing.T) {
	input := "# comment\napi localhost:443\nlocalhost:80\n"
	targets, err := ParseTargets(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) != 2 {
		t.Fatalf("len(targets) = %d, want 2", len(targets))
	}
	if targets[0].Name != "api" || targets[0].Address != "localhost:443" {
		t.Fatalf("unexpected first target: %+v", targets[0])
	}
	if targets[1].Name != "localhost:80" || targets[1].Address != "localhost:80" {
		t.Fatalf("unexpected second target: %+v", targets[1])
	}
}

func TestParseTargetsRejectsBadAddress(t *testing.T) {
	_, err := ParseTargets(strings.NewReader("host-without-port\n"))
	if err == nil {
		t.Fatal("expected an error for a target without a port")
	}
}

func TestRunPreservesOrderAndReportsSuccess(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		for {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			connection.Close()
		}
	}()
	targets := []Target{
		{Name: "first", Address: listener.Addr().String()},
		{Name: "second", Address: listener.Addr().String()},
	}
	results := Run(context.Background(), targets, Config{Workers: 2, Timeout: time.Second, Attempts: 1})
	if len(results) != 2 {
		t.Fatalf("len(results) = %d, want 2", len(results))
	}
	for index, result := range results {
		if !result.Success {
			t.Fatalf("result %d failed: %s", index, result.Error)
		}
		if result.Target.Name != targets[index].Name {
			t.Fatalf("result %d name = %q, want %q", index, result.Target.Name, targets[index].Name)
		}
	}
}

func TestRunReportsFailure(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	listener.Close()
	results := Run(context.Background(), []Target{{Name: "closed", Address: address}}, Config{Workers: 1, Timeout: 100 * time.Millisecond, Attempts: 1})
	if len(results) != 1 {
		t.Fatalf("len(results) = %d, want 1", len(results))
	}
	if results[0].Success {
		t.Fatal("expected the closed port to fail")
	}
	if results[0].Error == "" {
		t.Fatal("expected an error message")
	}
}

func TestWriteJSONIncludesResults(t *testing.T) {
	var buffer bytes.Buffer
	results := []Result{{
		Target:   Target{Name: "api", Address: "127.0.0.1:80"},
		Success:  true,
		Attempts: 1,
		Latency:  time.Millisecond,
	}}
	if err := writeJSON(&buffer, results); err != nil {
		t.Fatal(err)
	}
	var payload struct {
		Results []Result `json:"results"`
	}
	if err := json.Unmarshal(buffer.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Results) != 1 {
		t.Fatalf("len(results) = %d, want 1", len(payload.Results))
	}
	if payload.Results[0].Target.Name != "api" {
		t.Fatalf("name = %q, want api", payload.Results[0].Target.Name)
	}
}
