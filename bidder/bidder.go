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
	ID               string
	Name             string
	rng              *rand.Rand
	responseProb     float64
	aggressiveness   float64
	maxLatencyMS     int
}

// NewBidder constructs a bidder with randomized behavioral parameters.
func NewBidder(id string, seed int64) *Bidder {
	r := rand.New(rand.NewSource(seed))
	return &Bidder{
		ID:               id,
		Name:             fmt.Sprintf("Bidder-%s", id),
		rng:              r,
		responseProb:     0.3 + r.Float64()*(1.0-0.3),
		aggressiveness:   r.Float64(),
		maxLatencyMS:     10 + r.Intn(441), // inclusive 10..450
	}
}

// PlaceBid optionally returns a bid for the given impression.
func (b *Bidder) PlaceBid(ctx context.Context, auctionID string, item models.Item) (*models.Bid, error) {
	start := time.Now()
	delayMS := b.rng.Intn(b.maxLatencyMS + 1)
	time.Sleep(time.Duration(delayMS) * time.Millisecond)

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if b.rng.Float64() > b.responseProb {
		return nil, nil
	}

	floor := item.FloorPrice
	mult := 1.0 + b.aggressiveness*b.rng.Float64()*0.5
	amount := floor * mult
	noiseRange := 0.05 * floor
	amount += (b.rng.Float64()*2 - 1) * noiseRange
	amount = round2(amount)

	if amount < item.FloorPrice {
		return nil, nil
	}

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

func round2(x float64) float64 {
	return math.Round(x*100) / 100
}

// BidderPool holds a fixed set of bidders.
type BidderPool struct {
	bidders []*Bidder
}

// NewBidderPool creates count bidders with distinct deterministic seeds.
func NewBidderPool(count int, baseSeed int64) *BidderPool {
	bidders := make([]*Bidder, count)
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

// SetMaxLatencyMS sets the upper bound (inclusive) for simulated PlaceBid delay in milliseconds.
func (b *Bidder) SetMaxLatencyMS(ms int) {
	if ms < 0 {
		ms = 0
	}
	b.maxLatencyMS = ms
}
