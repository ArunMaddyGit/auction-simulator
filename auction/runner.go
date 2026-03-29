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

// Run runs one auction: each bidder gets the full impression/object (models.Item) concurrently.
// The auction context times out after timeoutMS. Bidders use interruptible simulated latency,
// so they stop and do not submit bids after the deadline. The winner is the highest bid among
// bids received before close. When the deadline is hit, EndTime is set to the deadline and
// Duration equals the configured timeout; otherwise EndTime is when all bidders finished.
func (r *AuctionRunner) Run(ctx context.Context) models.AuctionResult {
	startTime := time.Now()
	// Set the timeout duration and create a context with a timeout
	timeoutDur := time.Duration(r.timeoutMS) * time.Millisecond
	auctionCtx, cancel := context.WithTimeout(ctx, timeoutDur)
	defer cancel()

	// Get the list of bidders from the bidder pool
	bidders := r.pool.Bidders()
	// Create a channel to receive the bids
	bidCh := make(chan models.Bid, len(bidders))

	// Create a wait group to wait for all bidders to finish
	var wg sync.WaitGroup

	for _, b := range bidders {
		wg.Add(1)
		// Launch a goroutine for each bidder
		go func(bdr *bidder.Bidder) {

			defer wg.Done()
			//Receive a bid from the bidder
			bid, err := bdr.PlaceBid(auctionCtx, r.id, r.item)

			// If the bid is not nil and there is no error, send the bid to the channel
			if bid != nil && err == nil {
				bidCh <- *bid
			}
		}(b)
	}

	// Launch a goroutine to wait for all bidders to finish
	go func() {
		wg.Wait()
		// Close the channel to signal that all bidders have finished
		close(bidCh)
	}()

	// Receive the bids from the channel and store them in the slice
	var allBids []models.Bid
	for bid := range bidCh {
		allBids = append(allBids, bid)
	}

	// Check if the auction timed out
	timedOut := auctionCtx.Err() == context.DeadlineExceeded
	// Set the end time to the current time
	endTime := time.Now()
	// If the auction timed out, set the end time to the start time plus the timeout duration
	if timedOut {
		endTime = startTime.Add(timeoutDur)
	}

	var winningBid *models.Bid
	// Find the winning bid
	for i := range allBids {
		if winningBid == nil || allBids[i].Amount > winningBid.Amount {
			b := allBids[i]
			winningBid = &b
		}
	}

	// Return the auction result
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
