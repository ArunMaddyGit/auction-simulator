package config

import (
	"testing"

	"auction-simulator/models"
)

func TestLoadConfig_Defaults(t *testing.T) {
	c := LoadConfig()
	if c.MaxVCPUs != DefaultMaxVCPUs {
		t.Errorf("MaxVCPUs: want %d, got %d", DefaultMaxVCPUs, c.MaxVCPUs)
	}
	if c.MaxMemoryMB != DefaultMaxMemoryMB {
		t.Errorf("MaxMemoryMB: want %d, got %d", DefaultMaxMemoryMB, c.MaxMemoryMB)
	}
	if c.NumAuctions != DefaultNumAuctions {
		t.Errorf("NumAuctions: want %d, got %d", DefaultNumAuctions, c.NumAuctions)
	}
	if c.NumBidders != DefaultNumBidders {
		t.Errorf("NumBidders: want %d, got %d", DefaultNumBidders, c.NumBidders)
	}
	if c.AuctionTimeoutMS != DefaultAuctionTimeoutMS {
		t.Errorf("AuctionTimeoutMS: want %d, got %d", DefaultAuctionTimeoutMS, c.AuctionTimeoutMS)
	}
}

func TestValidate_ValidConfig(t *testing.T) {
	c := LoadConfig()
	if err := c.Validate(); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestValidate_NumAuctionsZero(t *testing.T) {
	c := Config{
		ResourceConfig: models.ResourceConfig{
			MaxVCPUs:         DefaultMaxVCPUs,
			MaxMemoryMB:      DefaultMaxMemoryMB,
			NumAuctions:      0,
			NumBidders:       DefaultNumBidders,
			AuctionTimeoutMS: DefaultAuctionTimeoutMS,
		},
	}
	if err := c.Validate(); err == nil {
		t.Fatal("expected error for NumAuctions = 0")
	}
}

func TestValidate_AuctionTimeoutMSTooLow(t *testing.T) {
	c := Config{
		ResourceConfig: models.ResourceConfig{
			MaxVCPUs:         DefaultMaxVCPUs,
			MaxMemoryMB:      DefaultMaxMemoryMB,
			NumAuctions:      DefaultNumAuctions,
			NumBidders:       DefaultNumBidders,
			AuctionTimeoutMS: 10,
		},
	}
	if err := c.Validate(); err == nil {
		t.Fatal("expected error for AuctionTimeoutMS = 10")
	}
}
