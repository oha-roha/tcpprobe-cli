package main

import (
	"bytes"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunReturnsFailureForUnreachableTarget(t *testing.T) {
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
	closed, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closedAddress := closed.Addr().String()
	closed.Close()
	path := filepath.Join(t.TempDir(), "targets.txt")
	contents := fmt.Sprintf("up %s\ndown %s\n", listener.Addr().String(), closedAddress)
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := run([]string{"--workers", "2", "--timeout", "100ms", "--attempts", "1", path}, &stdout, &stderr)
	if code != exitProbeFailure {
		t.Fatalf("exit code = %d, want %d; stderr=%s", code, exitProbeFailure, stderr.String())
	}
	if !strings.Contains(stdout.String(), "up") || !strings.Contains(stdout.String(), "fail") {
		t.Fatalf("unexpected output: %s", stdout.String())
	}
}
