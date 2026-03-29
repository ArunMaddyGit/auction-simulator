package models

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func TestItem_HasExactlyTwentyFields(t *testing.T) {
	var item Item
	typ := reflect.TypeOf(item)
	if typ.NumField() != 20 {
		t.Fatalf("Item must have exactly 20 fields, got %d", typ.NumField())
	}
}

func TestAuctionResult_NilWinningBid_JSONRoundTrip(t *testing.T) {
	now := time.Date(2026, 3, 28, 12, 0, 0, 0, time.UTC)
	ar := AuctionResult{
		AuctionID:    "a1",
		Item:         Item{ImpID: "imp-1"},
		WinningBid:   nil,
		AllBids:      nil,
		TotalBidders: 3,
		BidsReceived: 0,
		StartTime:    now,
		EndTime:      now.Add(time.Second),
		Duration:     time.Second,
		TimedOut:     false,
	}

	data, err := json.Marshal(&ar)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var got AuctionResult
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.WinningBid != nil {
		t.Fatalf("WinningBid: want nil, got %+v", got.WinningBid)
	}
	if got.AuctionID != ar.AuctionID {
		t.Fatalf("AuctionID: got %q", got.AuctionID)
	}
	if got.Item.ImpID != ar.Item.ImpID {
		t.Fatalf("Item.ImpID: got %q", got.Item.ImpID)
	}
}

func TestSimulationSummary_MarshalJSON_Valid(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC)
	s := SimulationSummary{
		TotalAuctions:          10,
		CompletedAuctions:      9,
		TotalBidders:           100,
		FirstAuctionStart:      start,
		LastAuctionEnd:         end,
		TotalDuration:          time.Hour,
		AverageAuctionDuration: time.Minute,
		TotalBidsPlaced:        500,
		AuctionsWithNoBids:     1,
		ResourceConfig: ResourceConfig{
			MaxVCPUs:         4,
			MaxMemoryMB:      1024,
			NumAuctions:      40,
			NumBidders:       100,
			AuctionTimeoutMS: 500,
		},
	}

	data, err := json.Marshal(&s)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("unmarshal to map: %v (data=%s)", err, string(data))
	}
}
