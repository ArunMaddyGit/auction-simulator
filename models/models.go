package models

import "time"

// Item represents a programmatic ad impression.
type Item struct {
	ImpID             string  `json:"imp_id"`              // Impression ID e.g. "imp-AUC-0001"
	AdUnitCode        string  `json:"ad_unit_code"`        // Ad slot identifier e.g. "div-gpt-leaderboard"
	MediaType         string  `json:"media_type"`          // "banner", "video", "native"
	BannerSizes       string  `json:"banner_sizes"`        // e.g. "728x90,300x250"
	PlacementType     string  `json:"placement_type"`      // "above_the_fold", "below_the_fold", "interstitial"
	Domain            string  `json:"domain"`              // Publisher domain e.g. "news.example.com"
	PageURL           string  `json:"page_url"`            // Full page URL
	GeoCountry        string  `json:"geo_country"`         // ISO 3166-1 alpha-2 e.g. "US"
	GeoRegion         string  `json:"geo_region"`          // State/region code e.g. "CA"
	DeviceType        string  `json:"device_type"`         // "desktop", "mobile", "tablet", "ctv"
	OS                string  `json:"os"`                  // "ios", "android", "windows", "macos", "other"
	Browser           string  `json:"browser"`             // "chrome", "safari", "firefox", "edge", "other"
	FloorPrice        float64 `json:"floor_price"`         // Minimum acceptable bid in CPM USD
	AuctionType       int     `json:"auction_type"`        // 1 = first price, 2 = second price
	Timeout           int     `json:"timeout"`             // Bid timeout in milliseconds
	DealID            string  `json:"deal_id"`             // PMP deal ID, empty string if open auction
	InventoryCategory string  `json:"inventory_category"`  // IAB content category e.g. "IAB1-1"
	UserSegment       string  `json:"user_segment"`        // Audience segment label
	GDPR              bool    `json:"gdpr"`                // Whether GDPR applies
	CoppaFlag         bool    `json:"coppa_flag"`          // Whether COPPA applies
}

// Bid is a single bid in an auction.
type Bid struct {
	BidID     string        `json:"bid_id"`
	AuctionID string        `json:"auction_id"`
	BidderID  string        `json:"bidder_id"`
	Amount    float64       `json:"amount"`
	Timestamp time.Time     `json:"timestamp"`
	Latency   time.Duration `json:"latency"`
}

// AuctionResult captures the outcome of one auction.
type AuctionResult struct {
	AuctionID    string        `json:"auction_id"`
	Item         Item          `json:"item"`
	WinningBid   *Bid          `json:"winning_bid"`
	AllBids      []Bid         `json:"all_bids"`
	TotalBidders int           `json:"total_bidders"`
	BidsReceived int           `json:"bids_received"`
	StartTime    time.Time     `json:"start_time"`
	EndTime      time.Time     `json:"end_time"`
	Duration     time.Duration `json:"duration"`
	TimedOut     bool          `json:"timed_out"`
}

// SimulationSummary aggregates run statistics.
type SimulationSummary struct {
	TotalAuctions          int             `json:"total_auctions"`
	CompletedAuctions      int             `json:"completed_auctions"`
	TotalBidders           int             `json:"total_bidders"`
	FirstAuctionStart      time.Time       `json:"first_auction_start"`
	LastAuctionEnd         time.Time       `json:"last_auction_end"`
	TotalDuration          time.Duration   `json:"total_duration"`
	AverageAuctionDuration time.Duration   `json:"average_auction_duration"`
	TotalBidsPlaced        int             `json:"total_bids_placed"`
	AuctionsWithNoBids     int             `json:"auctions_with_no_bids"`
	ResourceConfig         ResourceConfig  `json:"resource_config"`
}

// ResourceConfig holds simulation resource limits.
type ResourceConfig struct {
	MaxVCPUs         int   `json:"max_vcpus"`
	MaxMemoryMB      int64 `json:"max_memory_mb"`
	NumAuctions      int   `json:"num_auctions"`
	NumBidders       int   `json:"num_bidders"`
	AuctionTimeoutMS int   `json:"auction_timeout_ms"`
}
