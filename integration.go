package main

import (
	"context"

	"auction-simulator/auction"
	"auction-simulator/bidder"
	"auction-simulator/config"
	"auction-simulator/models"
	"auction-simulator/output"
)

// (used by tests only)
// runIntegration runs manager.Run plus summary and text report writes
func runIntegration(ctx context.Context, cfg config.Config, outputRoot string, seed int64, pretty, zeroLatency bool) (models.SimulationSummary, error) {
	if err := cfg.Validate(); err != nil {
		return models.SimulationSummary{}, err
	}
	w, err := output.NewOutputWriter(outputRoot, pretty)
	if err != nil {
		return models.SimulationSummary{}, err
	}
	pool := bidder.NewBidderPool(cfg.NumBidders, seed)
	if zeroLatency {
		for _, b := range pool.Bidders() {
			b.SetMaxLatencyMS(0)
		}
	}
	gen := auction.NewItemGenerator(seed)
	m := auction.NewManager(cfg, pool, gen, w)
	summary, err := m.Run(ctx)
	if err != nil {
		return summary, err
	}
	results := m.Results()
	if err := w.WriteSummary(summary); err != nil {
		return summary, err
	}
	if err := w.WriteTextReport(summary, results); err != nil {
		return summary, err
	}
	return summary, nil
}
