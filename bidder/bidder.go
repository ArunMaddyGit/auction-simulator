package bidder

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"time"

	"auction-simulator/models"
)

// Bidder simulates a DSP that may or may not respond to an auction.
type Bidder struct {
	ID             string
	Name           string
	rng            *rand.Rand
	responseProb   float64
	aggressiveness float64
	maxLatencyMS   int
}

// NewBidder constructs a bidder with randomized behavioral parameters.
func NewBidder(id string, seed int64) *Bidder {
	r := rand.New(rand.NewSource(seed))
	return &Bidder{
		ID:             id,
		Name:           fmt.Sprintf("Bidder-%s", id),
		rng:            r,
		responseProb:   0.3 + r.Float64()*(1.0-0.3),
		aggressiveness: r.Float64(),
		maxLatencyMS:   10 + r.Intn(441), // inclusive 10..450
	}
}

// PlaceBid optionally returns a bid for the given impression.
// Simulated latency is cancellable: if the auction context times out or is cancelled, no bid is returned.
func (b *Bidder) PlaceBid(ctx context.Context, auctionID string, item models.Item) (*models.Bid, error) {
	start := time.Now()
	delayMS := b.rng.Intn(b.maxLatencyMS + 1)
	delay := time.Duration(delayMS) * time.Millisecond

	if delay > 0 {
		// Create a timer to delay the bid
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			// If the auction context times out or is cancelled, stop the timer and return an error
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
			// If the timer expires, do nothing continue with bid
		}
	}

	// Check if the auction context is done
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// Check if the bidder is responding
	if b.rng.Float64() > b.responseProb {
		return nil, nil
	}

	// Calculate the bid amount by bidders aggressivenes
	floor := item.FloorPrice
	mult := 1.0 + b.aggressiveness*b.rng.Float64()*0.5
	amount := floor * mult
	noiseRange := 0.05 * floor
	amount += (b.rng.Float64()*2 - 1) * noiseRange
	// Round the bid amount to 2 decimal places
	amount = round2(amount)

	// Check if the bid amount is below the floor price
	if amount < item.FloorPrice {
		return nil, nil
	}

	// Create a new bid
	now := time.Now()
	return &models.Bid{
		BidID:     fmt.Sprintf("%s-%s-%d", auctionID, b.ID, now.UnixNano()),
		AuctionID: auctionID,
		BidderID:  b.ID,
		Amount:    amount,
		Timestamp: now,
		Latency:   time.Since(start),
	}, nil
}

// Round the bid amount to 2 decimal places
func round2(x float64) float64 {
	return math.Round(x*100) / 100
}

// BidderPool holds a fixed set of bidders.
type BidderPool struct {
	// A slice of bidders
	bidders []*Bidder
}

// NewBidderPool creates count bidders with distinct deterministic seeds.
func NewBidderPool(count int, baseSeed int64) *BidderPool {
	bidders := make([]*Bidder, count)
	// Create a new bidder for each bidder in the pool
	for i := 0; i < count; i++ {
		id := fmt.Sprintf("%04d", i+1)
		bidders[i] = NewBidder(id, baseSeed+int64(i))
	}
	return &BidderPool{bidders: bidders}
}

// Bidders returns the pool slice.
func (p *BidderPool) Bidders() []*Bidder {
	return p.bidders
}

// SetMaxLatencyMS sets the upper bound for simulated PlaceBid delay in milliseconds for the bidder; 0 = no delay.
func (b *Bidder) SetMaxLatencyMS(ms int) {
	if ms < 0 {
		ms = 0
	}
	b.maxLatencyMS = ms
}
