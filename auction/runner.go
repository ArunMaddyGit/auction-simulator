package auction

import (
	"context"
	"sync"
	"time"

	"auction-simulator/bidder"
	"auction-simulator/models"
)

// AuctionRunner executes one auction against a pool of bidders.
type AuctionRunner struct {
	id        string
	item      models.Item
	pool      *bidder.BidderPool
	timeoutMS int
}

// NewAuctionRunner constructs a runner for a single auction.
func NewAuctionRunner(id string, item models.Item, pool *bidder.BidderPool, timeoutMS int) *AuctionRunner {
	return &AuctionRunner{
		id:        id,
		item:      item,
		pool:      pool,
		timeoutMS: timeoutMS,
	}
}

// Run runs one auction: each bidder gets the full impression (models.Item) concurrently.
// The auction context times out after timeoutMS; bidders use that context in PlaceBid, so
// once the deadline passes they do not contribute bids—AllBids and the winner reflect only
// responses that cleared the context after simulated latency (closed auction, partial responses).
// Run still waits for every bidder goroutine to finish before returning, so Duration may extend
// past the timeout while stragglers complete. TimedOut is true when the deadline was hit.
// A full simulator can run many Run calls concurrently (e.g. 40 auctions) with a shared pool.
func (r *AuctionRunner) Run(ctx context.Context) models.AuctionResult {
	startTime := time.Now()
	auctionCtx, cancel := context.WithTimeout(ctx, time.Duration(r.timeoutMS)*time.Millisecond)
	defer cancel()

	bidders := r.pool.Bidders()
	bidCh := make(chan models.Bid, len(bidders))

	var wg sync.WaitGroup
	for _, b := range bidders {
		wg.Add(1)
		go func(bdr *bidder.Bidder) {
			defer wg.Done()
			bid, err := bdr.PlaceBid(auctionCtx, r.id, r.item)
			if bid != nil && err == nil {
				bidCh <- *bid
			}
		}(b)
	}

	go func() {
		wg.Wait()
		close(bidCh)
	}()

	var allBids []models.Bid
	for bid := range bidCh {
		allBids = append(allBids, bid)
	}

	endTime := time.Now()

	var winningBid *models.Bid
	for i := range allBids {
		if winningBid == nil || allBids[i].Amount > winningBid.Amount {
			b := allBids[i]
			winningBid = &b
		}
	}

	timedOut := auctionCtx.Err() == context.DeadlineExceeded

	return models.AuctionResult{
		AuctionID:    r.id,
		Item:         r.item,
		WinningBid:   winningBid,
		AllBids:      allBids,
		TotalBidders: len(bidders),
		BidsReceived: len(allBids),
		StartTime:    startTime,
		EndTime:      endTime,
		Duration:     endTime.Sub(startTime),
		TimedOut:     timedOut,
	}
}
