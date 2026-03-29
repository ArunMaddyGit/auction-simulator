package auction

import (
	"context"
	"os"
	"testing"
	"time"

	"auction-simulator/bidder"
	"auction-simulator/config"
	"auction-simulator/models"
	"auction-simulator/output"
)

func testManagerConfig(numAuctions, numBidders, timeoutMS int) config.Config {
	return config.Config{
		ResourceConfig: models.ResourceConfig{
			NumAuctions:      numAuctions,
			NumBidders:       numBidders,
			AuctionTimeoutMS: timeoutMS,
		},
	}
}

func zeroLatencyPool(count int, baseSeed int64) *bidder.BidderPool {
	p := bidder.NewBidderPool(count, baseSeed)
	for _, b := range p.Bidders() {
		b.SetMaxLatencyMS(0)
	}
	return p
}

func TestManager_Run_AllAuctionsComplete(t *testing.T) {
	cfg := testManagerConfig(5, 10, 300)
	pool := zeroLatencyPool(10, 100)
	gen := NewItemGenerator(200)
	dir := t.TempDir()
	w, err := output.NewOutputWriter(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	m := NewManager(cfg, pool, gen, w)

	sum, err := m.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if sum.CompletedAuctions != 5 {
		t.Fatalf("CompletedAuctions: want 5, got %d", sum.CompletedAuctions)
	}
}

func TestManager_Run_TimingAccuracy(t *testing.T) {
	cfg := testManagerConfig(5, 10, 300)
	pool := bidder.NewBidderPool(10, 300)
	for _, b := range pool.Bidders() {
		b.SetMaxLatencyMS(350)
	}
	gen := NewItemGenerator(400)
	dir := t.TempDir()
	w, err := output.NewOutputWriter(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	m := NewManager(cfg, pool, gen, w)

	sum, err := m.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if sum.TotalDuration < 250*time.Millisecond {
		t.Fatalf("TotalDuration %v want >= 250ms", sum.TotalDuration)
	}
	if sum.TotalDuration >= 2000*time.Millisecond {
		t.Fatalf("TotalDuration %v want < 2000ms (concurrent)", sum.TotalDuration)
	}
}

func TestManager_Run_SummaryFields(t *testing.T) {
	cfg := testManagerConfig(7, 8, 400)
	pool := zeroLatencyPool(8, 500)
	gen := NewItemGenerator(600)
	dir := t.TempDir()
	w, err := output.NewOutputWriter(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	m := NewManager(cfg, pool, gen, w)
	sum, err := m.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if sum.TotalAuctions != cfg.NumAuctions {
		t.Fatalf("TotalAuctions: want %d, got %d", cfg.NumAuctions, sum.TotalAuctions)
	}
	var bidSum int
	var withBids int
	for _, r := range m.Results() {
		bidSum += r.BidsReceived
		if r.BidsReceived > 0 {
			withBids++
		}
	}
	if sum.TotalBidsPlaced != bidSum {
		t.Fatalf("TotalBidsPlaced: want %d, got %d", bidSum, sum.TotalBidsPlaced)
	}
	if sum.AuctionsWithNoBids+withBids != sum.TotalAuctions {
		t.Fatalf("no-bid (%d) + with-bids (%d) != TotalAuctions (%d)",
			sum.AuctionsWithNoBids, withBids, sum.TotalAuctions)
	}
}

func TestManager_Run_OutputFilesCreated(t *testing.T) {
	cfg := testManagerConfig(3, 5, 300)
	pool := zeroLatencyPool(5, 700)
	gen := NewItemGenerator(800)
	dir := t.TempDir()
	w, err := output.NewOutputWriter(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	m := NewManager(cfg, pool, gen, w)
	if _, err := m.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	resDir := output.ResultsPath(dir)
	top, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var hasResults bool
	for _, e := range top {
		if e.IsDir() && e.Name() == output.ResultsSubdir {
			hasResults = true
			break
		}
	}
	if !hasResults {
		t.Fatalf("want %q directory under output root", output.ResultsSubdir)
	}
	entries, err := os.ReadDir(resDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Fatalf("want 3 files in results dir, got %d: %v", len(entries), entries)
	}
	for _, e := range entries {
		if e.IsDir() {
			t.Fatalf("unexpected subdirectory %q in results", e.Name())
		}
	}
}

func TestManager_Run_CancelledContext(t *testing.T) {
	cfg := testManagerConfig(5, 6, 300)
	pool := zeroLatencyPool(6, 900)
	gen := NewItemGenerator(1000)
	dir := t.TempDir()
	w, err := output.NewOutputWriter(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	m := NewManager(cfg, pool, gen, w)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	sum, err := m.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if sum.CompletedAuctions != cfg.NumAuctions {
		t.Fatalf("CompletedAuctions: want %d, got %d", cfg.NumAuctions, sum.CompletedAuctions)
	}
	if sum.TotalDuration >= 500*time.Millisecond {
		t.Fatalf("TotalDuration %v want < 500ms", sum.TotalDuration)
	}
}
