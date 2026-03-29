package auction

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"auction-simulator/bidder"
	"auction-simulator/config"
	"auction-simulator/models"
	"auction-simulator/output"
)

// Manager runs many auctions concurrently against a shared bidder pool.
type Manager struct {
	cfg       config.Config
	pool      *bidder.BidderPool
	generator *ItemGenerator
	writer    *output.OutputWriter
	results   []models.AuctionResult
	mu        sync.Mutex
}

// NewManager wires configuration, pool, item generator, and output writer.
func NewManager(cfg config.Config, pool *bidder.BidderPool, generator *ItemGenerator, writer *output.OutputWriter) *Manager {
	return &Manager{
		cfg:       cfg,
		pool:      pool,
		generator: generator,
		writer:    writer,
	}
}

// Run launches all auctions concurrently, collects results, and produces a simulation summary.
func (m *Manager) Run(ctx context.Context) (models.SimulationSummary, error) {
	// Record the start time of the first auction
	firstStart := time.Now()

	// Create a buffered channel to receive results from each auction
	resultCh := make(chan models.AuctionResult, m.cfg.NumAuctions)

	// WaitGroup to ensure all auctions are completed before closing resultCh
	var wg sync.WaitGroup
	wg.Add(m.cfg.NumAuctions)

	// Start a goroutine to close resultCh once all auctions finish
	go func() {
		wg.Wait()
		close(resultCh)
	}()

	// Launch each auction in a separate goroutine.
	for i := 0; i < m.cfg.NumAuctions; i++ {
		go func(idx int) {
			defer wg.Done()

			// Generate a unique auction ID and an item for the auction
			auctionID := fmt.Sprintf("AUC-%04d", idx+1)
			item := m.generator.GenerateItem(auctionID)

			// Create a new AuctionRunner for this auction and run the auction
			runner := NewAuctionRunner(auctionID, item, m.pool, m.cfg.AuctionTimeoutMS)
			result := runner.Run(ctx)

			// Send the result to the result channel
			resultCh <- result

			// Write the auction result to the output writer ./results/{auction-id**}.json
			if err := m.writer.WriteAuctionResult(result); err != nil {
				log.Printf("write auction result %s: %v", auctionID, err)
			}
		}(i)
	}

	// Collect all auction results from the result channel
	var collected []models.AuctionResult
	for r := range resultCh {
		collected = append(collected, r)
	}
	// Record the time after the last auction has ended
	lastEnd := time.Now()

	// Store the collected results in the manager, protected by mutex
	m.mu.Lock()
	m.results = collected
	m.mu.Unlock()

	// Count auctions where no bids were received
	var noBidAuctions int
	for _, r := range m.results {
		if r.BidsReceived == 0 {
			noBidAuctions++
		}
	}

	// Build simulation summary structure
	summary := models.SimulationSummary{
		TotalAuctions:      m.cfg.NumAuctions,
		CompletedAuctions:  len(m.results),
		TotalBidders:       m.cfg.NumBidders,
		FirstAuctionStart:  firstStart,
		LastAuctionEnd:     lastEnd,
		TotalDuration:      lastEnd.Sub(firstStart),
		AuctionsWithNoBids: noBidAuctions,
		ResourceConfig: models.ResourceConfig{
			MaxVCPUs:         m.cfg.MaxVCPUs,
			MaxMemoryMB:      m.cfg.MaxMemoryMB,
			NumAuctions:      m.cfg.NumAuctions,
			NumBidders:       m.cfg.NumBidders,
			AuctionTimeoutMS: m.cfg.AuctionTimeoutMS,
		},
	}

	return summary, nil
}

// Results returns the slice of auction results from the last Run.
func (m *Manager) Results() []models.AuctionResult {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.results
}
