package config

import (
	"fmt"

	"auction-simulator/models"
)

const (
	DefaultNumBidders       = 100
	DefaultNumAuctions      = 40
	DefaultAuctionTimeoutMS = 500 // 500ms = default timeout for each auction
	DefaultMaxVCPUs         = 0   // 0 = use all available
	DefaultMaxMemoryMB      = 0   // 0 = no memory limit (see ResourceManager.Apply)
)

// Config holds runtime settings; embedded fields are promoted.
type Config struct {
	models.ResourceConfig
}

// LoadConfig returns a Config with defaults values applied.
func LoadConfig() Config {
	return Config{
		ResourceConfig: models.ResourceConfig{
			MaxVCPUs:         DefaultMaxVCPUs,
			MaxMemoryMB:      DefaultMaxMemoryMB,
			NumAuctions:      DefaultNumAuctions,
			NumBidders:       DefaultNumBidders,
			AuctionTimeoutMS: DefaultAuctionTimeoutMS,
		},
	}
}

// Validate returns an error if required bounds are violated.
func (c Config) Validate() error {
	if c.NumAuctions < 1 {
		return fmt.Errorf("num_auctions must be >= 1, got %d", c.NumAuctions)
	}
	if c.NumBidders < 1 {
		return fmt.Errorf("num_bidders must be >= 1, got %d", c.NumBidders)
	}
	if c.AuctionTimeoutMS < 50 {
		return fmt.Errorf("auction_timeout_ms must be >= 50, got %d", c.AuctionTimeoutMS)
	}
	return nil
}
