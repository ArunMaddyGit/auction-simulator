package bidder

import (
	"context"
	"strings"
	"testing"

	"auction-simulator/models"
)

func TestNewBidder_Fields(t *testing.T) {
	tests := []struct {
		name string
		id   string
		seed int64
	}{
		{"first", "001", 1},
		{"second", "42", 999},
		{"third", "abc", -7},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := NewBidder(tt.id, tt.seed)
			if b.ID != tt.id {
				t.Fatalf("ID: got %q, want %q", b.ID, tt.id)
			}
			wantName := "Bidder-" + tt.id
			if b.Name != wantName {
				t.Fatalf("Name: got %q, want %q", b.Name, wantName)
			}
			if b.responseProb < 0.3 || b.responseProb > 1.0 {
				t.Fatalf("responseProb %v not in [0.3, 1.0]", b.responseProb)
			}
			if b.aggressiveness < 0.0 || b.aggressiveness > 1.0 {
				t.Fatalf("aggressiveness %v not in [0.0, 1.0]", b.aggressiveness)
			}
		})
	}
}

func TestPlaceBid_RespectsContext(t *testing.T) {
	b := NewBidder("x", 42)
	b.maxLatencyMS = 400
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := b.PlaceBid(ctx, "auc-1", models.Item{FloorPrice: 1.0})
	if err == nil {
		t.Fatal("expected non-nil error from cancelled context")
	}
	if !strings.Contains(err.Error(), "canceled") {
		t.Fatalf("expected cancellation error, got %v", err)
	}
}

func TestPlaceBid_BidAboveFloor(t *testing.T) {
	b := NewBidder("b1", 100)
	b.maxLatencyMS = 0 // keep test fast; behavior under test is bid amount vs floor
	ctx := context.Background()
	item := models.Item{FloorPrice: 2.00}

	for i := 0; i < 200; i++ {
		bid, err := b.PlaceBid(ctx, "auction-x", item)
		if err != nil {
			t.Fatalf("iteration %d: unexpected error: %v", i, err)
		}
		if bid == nil {
			continue
		}
		if bid.Amount < 2.00 {
			t.Fatalf("iteration %d: Amount %v < floor 2.00", i, bid.Amount)
		}
	}
}

func TestPlaceBid_NotAlwaysResponds(t *testing.T) {
	b := NewBidder("b2", 200)
	b.maxLatencyMS = 0
	ctx := context.Background()
	item := models.Item{FloorPrice: 2.00}

	var nilBidCount int
	for i := 0; i < 500; i++ {
		bid, err := b.PlaceBid(ctx, "auction-y", item)
		if err != nil {
			t.Fatalf("iteration %d: unexpected error: %v", i, err)
		}
		if bid == nil {
			nilBidCount++
		}
	}
	if nilBidCount == 0 {
		t.Fatal("expected at least one nil bid over 500 calls")
	}
}

func TestNewBidderPool_Count(t *testing.T) {
	p := NewBidderPool(100, 10_000)
	bs := p.Bidders()
	if len(bs) != 100 {
		t.Fatalf("len(Bidders()) = %d, want 100", len(bs))
	}
	seen := make(map[string]struct{}, 100)
	for _, b := range bs {
		if _, ok := seen[b.ID]; ok {
			t.Fatalf("duplicate bidder ID %q", b.ID)
		}
		seen[b.ID] = struct{}{}
	}
	if len(seen) != 100 {
		t.Fatalf("unique IDs: got %d", len(seen))
	}
}
