package config

import (
	"runtime"
	"strings"
	"testing"

	"auction-simulator/models"
)

func TestResourceManager_Apply_DefaultVCPUs(t *testing.T) {
	want := runtime.NumCPU()
	cfg := models.ResourceConfig{MaxVCPUs: 0}
	rm := NewResourceManager(cfg)
	if err := rm.Apply(); err != nil {
		t.Fatal(err)
	}
	if rm.appliedVCPUs != want {
		t.Fatalf("appliedVCPUs: got %d, want %d", rm.appliedVCPUs, want)
	}
	rm.Restore()
}

func TestResourceManager_Apply_LimitedVCPUs(t *testing.T) {
	if runtime.NumCPU() < 2 {
		t.Skip("need at least 2 CPUs")
	}
	orig := runtime.GOMAXPROCS(0)
	cfg := models.ResourceConfig{MaxVCPUs: 1}
	rm := NewResourceManager(cfg)
	if err := rm.Apply(); err != nil {
		t.Fatal(err)
	}
	if runtime.GOMAXPROCS(0) != 1 {
		t.Fatalf("GOMAXPROCS after Apply: want 1, got %d", runtime.GOMAXPROCS(0))
	}
	rm.Restore()
	if runtime.GOMAXPROCS(0) != orig {
		t.Fatalf("GOMAXPROCS after Restore: want %d, got %d", orig, runtime.GOMAXPROCS(0))
	}
}

func TestResourceManager_Apply_MemoryLimit(t *testing.T) {
	cfg := models.ResourceConfig{MaxMemoryMB: 256}
	rm := NewResourceManager(cfg)
	if err := rm.Apply(); err != nil {
		t.Fatal(err)
	}
	if rm.appliedMemoryMB != 256 {
		t.Fatalf("appliedMemoryMB: got %d, want 256", rm.appliedMemoryMB)
	}
	rm.Restore()
}

func TestResourceManager_String_Format(t *testing.T) {
	cfg := models.ResourceConfig{
		MaxVCPUs:    2,
		MaxMemoryMB: 512,
	}
	rm := NewResourceManager(cfg)
	if err := rm.Apply(); err != nil {
		t.Fatal(err)
	}
	defer rm.Restore()
	s := rm.String()
	if !strings.Contains(s, "vCPUs") {
		t.Fatalf("String missing vCPUs: %q", s)
	}
	if !strings.Contains(s, "MB") {
		t.Fatalf("String missing MB: %q", s)
	}
}

func TestResourceManager_Apply_VCPUsCappedAtAvailable(t *testing.T) {
	want := runtime.NumCPU()
	cfg := models.ResourceConfig{MaxVCPUs: 9999}
	rm := NewResourceManager(cfg)
	if err := rm.Apply(); err != nil {
		t.Fatal(err)
	}
	if rm.appliedVCPUs != want {
		t.Fatalf("appliedVCPUs: got %d, want %d (NumCPU)", rm.appliedVCPUs, want)
	}
	rm.Restore()
}
