package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"auction-simulator/config"
	"auction-simulator/models"
	"auction-simulator/output"
)

func integrationCfg(numAuctions, numBidders, timeoutMS int) config.Config {
	return config.Config{
		ResourceConfig: models.ResourceConfig{
			NumAuctions:      numAuctions,
			NumBidders:       numBidders,
			AuctionTimeoutMS: timeoutMS,
		},
	}
}

func TestFullSimulation_SmallScale(t *testing.T) {
	cfg := integrationCfg(3, 10, 300)
	dir := t.TempDir()
	ctx := context.Background()
	seed := int64(42_4242)

	summary, err := runIntegration(ctx, cfg, dir, seed, false, true)
	if err != nil {
		t.Fatal(err)
	}

	resDir := output.ResultsPath(dir)
	entries, err := os.ReadDir(resDir)
	if err != nil {
		t.Fatal(err)
	}
	var auctionFiles int
	for _, e := range entries {
		if e.IsDir() {
			t.Fatalf("unexpected subdirectory in results: %q", e.Name())
		}
		if strings.HasPrefix(e.Name(), "auction-") && strings.HasSuffix(e.Name(), ".json") {
			auctionFiles++
		}
	}
	if auctionFiles != 3 {
		t.Fatalf("want 3 auction JSON files in results dir, got %d", auctionFiles)
	}

	sumData, err := os.ReadFile(filepath.Join(resDir, "simulation-summary.json"))
	if err != nil {
		t.Fatal(err)
	}
	var parsed models.SimulationSummary
	if err := json.Unmarshal(sumData, &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.TotalAuctions != 3 {
		t.Fatalf("TotalAuctions: want 3, got %d", parsed.TotalAuctions)
	}

	reportData, err := os.ReadFile(filepath.Join(resDir, "simulation-report.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if len(reportData) == 0 {
		t.Fatal("simulation-report.txt is empty")
	}

	if summary.TotalDuration >= 2*time.Second {
		t.Fatalf("TotalDuration %v want < 2s", summary.TotalDuration)
	}
	if summary.CompletedAuctions != 3 {
		t.Fatalf("CompletedAuctions: want 3, got %d", summary.CompletedAuctions)
	}
}

func TestFullSimulation_ResourceLimits(t *testing.T) {
	if runtime.NumCPU() < 1 {
		t.Skip("no CPU")
	}
	orig := runtime.GOMAXPROCS(0)

	cfg := integrationCfg(3, 10, 300)
	cfg.MaxVCPUs = 1
	cfg.MaxMemoryMB = 0

	rmCfg := models.ResourceConfig{
		MaxVCPUs:         cfg.MaxVCPUs,
		MaxMemoryMB:      cfg.MaxMemoryMB,
		NumAuctions:      cfg.NumAuctions,
		NumBidders:       cfg.NumBidders,
		AuctionTimeoutMS: cfg.AuctionTimeoutMS,
	}
	rm := config.NewResourceManager(rmCfg)
	if err := rm.Apply(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		rm.Restore()
		if got := runtime.GOMAXPROCS(0); got != orig {
			t.Errorf("GOMAXPROCS after Restore: want %d, got %d", orig, got)
		}
	}()

	if runtime.GOMAXPROCS(0) != 1 {
		t.Fatalf("GOMAXPROCS after Apply: want 1, got %d", runtime.GOMAXPROCS(0))
	}

	dir := t.TempDir()
	summary, err := runIntegration(context.Background(), cfg, dir, 99_991, false, true)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOMAXPROCS(0) != 1 {
		t.Fatalf("GOMAXPROCS during simulation: want 1, got %d", runtime.GOMAXPROCS(0))
	}
	if summary.CompletedAuctions != 3 {
		t.Fatalf("CompletedAuctions: want 3, got %d", summary.CompletedAuctions)
	}
}

func TestFullSimulation_AdFields(t *testing.T) {
	cfg := integrationCfg(3, 10, 300)
	dir := t.TempDir()
	_, err := runIntegration(context.Background(), cfg, dir, 77_777, false, true)
	if err != nil {
		t.Fatal(err)
	}

	resDir := output.ResultsPath(dir)
	var path string
	entries, err := os.ReadDir(resDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "auction-") && strings.HasSuffix(e.Name(), ".json") {
			path = filepath.Join(resDir, e.Name())
			break
		}
	}
	if path == "" {
		t.Fatal("no auction json file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var ar models.AuctionResult
	if err := json.Unmarshal(data, &ar); err != nil {
		t.Fatal(err)
	}
	if ar.Item.ImpID == "" {
		t.Fatal("ImpID empty")
	}
	if ar.Item.FloorPrice <= 0 {
		t.Fatalf("FloorPrice: want > 0, got %v", ar.Item.FloorPrice)
	}
	switch ar.Item.MediaType {
	case "banner", "video", "native":
	default:
		t.Fatalf("MediaType: got %q", ar.Item.MediaType)
	}
	if ar.Item.AuctionType != 1 && ar.Item.AuctionType != 2 {
		t.Fatalf("AuctionType: got %d", ar.Item.AuctionType)
	}
	if len(ar.Item.GeoCountry) != 2 {
		t.Fatalf("GeoCountry: want 2-letter code, got %q", ar.Item.GeoCountry)
	}
}
