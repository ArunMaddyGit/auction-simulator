package output

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"auction-simulator/models"
)

func TestNewOutputWriter_CreatesResultsDir(t *testing.T) {
	root := t.TempDir()
	out := filepath.Join(root, "nested", "fresh-out")
	w, err := NewOutputWriter(out, false)
	if err != nil {
		t.Fatalf("NewOutputWriter: %v", err)
	}
	if w == nil {
		t.Fatal("nil writer")
	}
	st, err := os.Stat(ResultsPath(out))
	if err != nil {
		t.Fatal(err)
	}
	if !st.IsDir() {
		t.Fatal("expected results directory")
	}
}

func TestWriteAuctionResult_FileInResultsDir(t *testing.T) {
	dir := t.TempDir()
	w, err := NewOutputWriter(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	auctionID := "TEST-AUCTION-1"
	res := models.AuctionResult{
		AuctionID: auctionID,
		Item:      models.Item{ImpID: "imp-1", AdUnitCode: "slot-a"},
	}
	if err := w.WriteAuctionResult(res); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(ResultsPath(dir), "auction-"+auctionID+".json")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("file missing: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var got models.AuctionResult
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.AuctionID != auctionID {
		t.Fatalf("AuctionID: got %q, want %q", got.AuctionID, auctionID)
	}
}

func TestWriteAuctionResult_NilWinningBid(t *testing.T) {
	dir := t.TempDir()
	w, err := NewOutputWriter(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	res := models.AuctionResult{
		AuctionID:    "nil-win",
		WinningBid:   nil,
		AllBids:      nil,
		BidsReceived: 0,
	}
	if err := w.WriteAuctionResult(res); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(ResultsPath(dir), "auction-nil-win.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got models.AuctionResult
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if got.WinningBid != nil {
		t.Fatalf("WinningBid: want nil, got %+v", got.WinningBid)
	}
}

func TestWriteAuctionResult_AllFilesFlatInResults(t *testing.T) {
	dir := t.TempDir()
	w, err := NewOutputWriter(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{"a1", "b2", "c3"}
	for _, id := range ids {
		if err := w.WriteAuctionResult(models.AuctionResult{AuctionID: id}); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := os.ReadDir(ResultsPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Fatalf("want 3 files, got %d", len(entries))
	}
	for _, e := range entries {
		if e.IsDir() {
			t.Fatalf("unexpected subdirectory: %s", e.Name())
		}
	}
}

func TestWriteSummary_ValidJSON(t *testing.T) {
	dir := t.TempDir()
	w, err := NewOutputWriter(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	sum := models.SimulationSummary{
		TotalAuctions:     42,
		CompletedAuctions: 40,
		FirstAuctionStart: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		LastAuctionEnd:    time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC),
		ResourceConfig: models.ResourceConfig{
			MaxVCPUs: 4, MaxMemoryMB: 512,
		},
	}
	if err := w.WriteSummary(sum); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(ResultsPath(dir), "simulation-summary.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got models.SimulationSummary
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.TotalAuctions != 42 {
		t.Fatalf("TotalAuctions: got %d", got.TotalAuctions)
	}
}

func TestWriteTextReport_ReportColumns(t *testing.T) {
	dir := t.TempDir()
	w, err := NewOutputWriter(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
	end := time.Date(2026, 3, 1, 10, 5, 0, 0, time.UTC)
	sum := models.SimulationSummary{
		TotalAuctions:      1,
		CompletedAuctions:  1,
		FirstAuctionStart:  start,
		LastAuctionEnd:     end,
		TotalDuration:      end.Sub(start),
		AuctionsWithNoBids: 0,
		ResourceConfig:     models.ResourceConfig{MaxVCPUs: 4, MaxMemoryMB: 256},
	}
	results := []models.AuctionResult{
		{
			AuctionID:    "auc-1",
			Item:         models.Item{AdUnitCode: "div-gpt-1", MediaType: "banner", GeoCountry: "US", FloorPrice: 2.50},
			BidsReceived: 3,
			WinningBid:   &models.Bid{BidderID: "0001", Amount: 3.25},
			Duration:     50 * time.Millisecond,
			TimedOut:     false,
		},
	}
	if err := w.WriteTextReport(sum, results); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(ResultsPath(dir), "simulation-report.txt"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	needles := []string{
		"AUCTION SIMULATOR REPORT",
		"AuctionID",
		"FloorPrice",
		"WinningBid",
		"WinnerBidderID",
		"BidsReceived",
		"Duration(ms)",
		"TimedOut",
	}
	for _, n := range needles {
		if !strings.Contains(s, n) {
			t.Fatalf("report missing %q\n%s", n, s)
		}
	}
}
