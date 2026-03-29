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

// Run launches all auctions at once, collects results, and builds a simulation summary.
func (m *Manager) Run(ctx context.Context) (models.SimulationSummary, error) {
	firstStart := time.Now()
	resultCh := make(chan models.AuctionResult, m.cfg.NumAuctions)

	var wg sync.WaitGroup
	wg.Add(m.cfg.NumAuctions)
	go func() {
		wg.Wait()
		close(resultCh)
	}()

	for i := 0; i < m.cfg.NumAuctions; i++ {
		go func(idx int) {
			defer wg.Done()
			auctionID := fmt.Sprintf("AUC-%04d", idx+1)
			item := m.generator.GenerateItem(auctionID)
			runner := NewAuctionRunner(auctionID, item, m.pool, m.cfg.AuctionTimeoutMS)
			result := runner.Run(ctx)
			resultCh <- result
			if err := m.writer.WriteAuctionResult(result); err != nil {
				log.Printf("write auction result %s: %v", auctionID, err)
			}
		}(i)
	}

	var collected []models.AuctionResult
	for r := range resultCh {
		collected = append(collected, r)
	}

	m.mu.Lock()
	m.results = collected
	m.mu.Unlock()

	lastEnd := time.Now()

	var durSum time.Duration
	for _, r := range m.results {
		durSum += r.Duration
	}
	var avgDur time.Duration
	if n := len(m.results); n > 0 {
		avgDur = durSum / time.Duration(n)
	}

	var totalBids int
	var noBidAuctions int
	for _, r := range m.results {
		totalBids += r.BidsReceived
		if r.BidsReceived == 0 {
			noBidAuctions++
		}
	}

	summary := models.SimulationSummary{
		TotalAuctions:          m.cfg.NumAuctions,
		CompletedAuctions:      len(m.results),
		TotalBidders:           m.cfg.NumBidders,
		FirstAuctionStart:      firstStart,
		LastAuctionEnd:         lastEnd,
		TotalDuration:          lastEnd.Sub(firstStart),
		AverageAuctionDuration: avgDur,
		TotalBidsPlaced:        totalBids,
		AuctionsWithNoBids:     noBidAuctions,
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
