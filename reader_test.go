package pklloader

import (
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/bmurray/pkl-loader/tests/gen/directnest"
)

// skipOnWindows skips the external reader tests on Windows.
// tests/external/PklProject.deps.json points the @schema dependency's
// "path" at the reader scheme ("testschema:/"). Pkl reads that field as a
// filesystem path, which works on Unix but is illegal on Windows.
func skipOnWindows(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip(`deps.json path "testschema:/" is not a valid Windows path`)
	}
}

func TestExternalReader(t *testing.T) {
	skipOnWindows(t)
	_, f, _, _ := runtime.Caller(0)
	moduleRoot := filepath.Dir(f)
	projectDir := filepath.Join(moduleRoot, "tests", "external")
	configFile := filepath.Join(projectDir, "basic.pkl")

	loader := PklLoader[directnest.DirectConfig](projectDir)
	cfg, err := loader(context.Background(), configFile)
	if err != nil {
		t.Fatalf("PklLoader returned error: %v", err)
	}
	if cfg.AppName != "external-reader-app" {
		t.Errorf("AppName = %q, want %q", cfg.AppName, "external-reader-app")
	}
	if cfg.Host != "external.example.com" {
		t.Errorf("Host = %q, want %q", cfg.Host, "external.example.com")
	}
	if cfg.Port != 7777 {
		t.Errorf("Port = %d, want %d", cfg.Port, 7777)
	}
	// Defaults from DirectConfig.pkl
	if cfg.EnableCache != true {
		t.Errorf("EnableCache = %v, want true", cfg.EnableCache)
	}
	if cfg.MaxRetries != 3 {
		t.Errorf("MaxRetries = %d, want %d", cfg.MaxRetries, 3)
	}
	if cfg.Region != "us-east-1" {
		t.Errorf("Region = %q, want %q", cfg.Region, "us-east-1")
	}
}

func TestExternalReaderPklEval(t *testing.T) {
	skipOnWindows(t)
	_, f, _, _ := runtime.Caller(0)
	moduleRoot := filepath.Dir(f)
	projectDir := filepath.Join(moduleRoot, "tests", "external")
	configFile := filepath.Join(projectDir, "basic.pkl")

	// pkl waits forever if the external reader fails to start, so bound it.
	// The limit allows for `go run` compiling the reader.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "pkl", "eval", "--project-dir", projectDir, "-f", "json", configFile)
	cmd.Dir = moduleRoot
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("pkl eval failed: %v\n%s", err, out)
	}

	var cfg directnest.DirectConfig
	if err := json.Unmarshal(out, &cfg); err != nil {
		t.Fatalf("unmarshal pkl eval output: %v\n%s", err, out)
	}
	if cfg.AppName != "external-reader-app" {
		t.Errorf("AppName = %q, want %q", cfg.AppName, "external-reader-app")
	}
	if cfg.Host != "external.example.com" {
		t.Errorf("Host = %q, want %q", cfg.Host, "external.example.com")
	}
	if cfg.Port != 7777 {
		t.Errorf("Port = %d, want %d", cfg.Port, 7777)
	}
	if cfg.EnableCache != true {
		t.Errorf("EnableCache = %v, want true", cfg.EnableCache)
	}
	if cfg.MaxRetries != 3 {
		t.Errorf("MaxRetries = %d, want %d", cfg.MaxRetries, 3)
	}
}
