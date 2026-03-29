package auction

import (
	"context"
	"testing"
	"time"

	"auction-simulator/bidder"
	"auction-simulator/models"
)

func TestAuctionRunner_Run_CollectsBids(t *testing.T) {
	pool := bidder.NewBidderPool(10, 30_000)
	for _, b := range pool.Bidders() {
		b.SetMaxLatencyMS(0)
	}
	item := models.Item{FloorPrice: 1.00, ImpID: "imp-test"}
	runner := NewAuctionRunner("auc-collect", item, pool, 400)

	res := runner.Run(context.Background())

	if res.BidsReceived < 0 {
		t.Fatalf("BidsReceived %d invalid", res.BidsReceived)
	}
	if res.Duration > 450*time.Millisecond {
		t.Fatalf("Duration %v > 450ms", res.Duration)
	}
	if res.BidsReceived == 0 {
		if res.WinningBid != nil {
			t.Fatalf("WinningBid should be nil when no bids, got %+v", res.WinningBid)
		}
	} else {
		if res.WinningBid == nil {
			t.Fatal("WinningBid should be non-nil when bids received")
		}
		if res.WinningBid.Amount < item.FloorPrice {
			t.Fatalf("WinningBid.Amount %v < floor %v", res.WinningBid.Amount, item.FloorPrice)
		}
	}
}

func TestAuctionRunner_Run_WinnerIsHighestBid(t *testing.T) {
	for run := 0; run < 5; run++ {
		pool := bidder.NewBidderPool(8, int64(40_000+run))
		for _, b := range pool.Bidders() {
			b.SetMaxLatencyMS(0)
		}
		item := models.Item{FloorPrice: 0.50, ImpID: "imp-win"}
		runner := NewAuctionRunner("auc-win", item, pool, 300)

		res := runner.Run(context.Background())
		if res.BidsReceived == 0 {
			continue
		}
		var max float64
		for _, b := range res.AllBids {
			if b.Amount > max {
				max = b.Amount
			}
		}
		if res.WinningBid.Amount != max {
			t.Fatalf("run %d: winner amount %v != max AllBids %v", run, res.WinningBid.Amount, max)
		}
	}
}

func TestAuctionRunner_Run_TimedOut(t *testing.T) {
	pool := bidder.NewBidderPool(100, 50_000)
	for _, b := range pool.Bidders() {
		b.SetMaxLatencyMS(120)
	}
	item := models.Item{FloorPrice: 1.00, ImpID: "imp-to"}
	runner := NewAuctionRunner("auc-to", item, pool, 50)

	res := runner.Run(context.Background())

	if !res.TimedOut {
		t.Fatal("TimedOut: want true, got false")
	}
	if res.Duration >= 200*time.Millisecond {
		t.Fatalf("Duration %v want < 200ms", res.Duration)
	}
}

func TestAuctionRunner_Run_CancelledParentContext(t *testing.T) {
	pool := bidder.NewBidderPool(5, 60_000)
	for _, b := range pool.Bidders() {
		b.SetMaxLatencyMS(0)
	}
	item := models.Item{FloorPrice: 1.00, ImpID: "imp-cancel"}
	runner := NewAuctionRunner("auc-cancel", item, pool, 500)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	res := runner.Run(ctx)

	if res.BidsReceived != 0 {
		t.Fatalf("BidsReceived: want 0, got %d", res.BidsReceived)
	}
	if res.TimedOut {
		t.Fatal("TimedOut: want false for parent cancel")
	}
}
