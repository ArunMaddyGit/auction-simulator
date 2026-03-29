package auction

import (
	"fmt"
	"reflect"
	"testing"
)

func TestGenerateItem_HasAllFields(t *testing.T) {
	g := NewItemGenerator(42)
	item := g.GenerateItem("AUC-0001")

	v := reflect.ValueOf(item)
	typ := v.Type()
	for i := 0; i < v.NumField(); i++ {
		field := typ.Field(i)
		if field.Type.Kind() != reflect.String {
			continue
		}
		if field.Name == "DealID" {
			continue // optional; often empty
		}
		s := v.Field(i).String()
		if s == "" {
			t.Fatalf("string field %s must be non-empty, got %q", field.Name, s)
		}
	}
}

func TestGenerateItem_FloorPriceInRange(t *testing.T) {
	g := NewItemGenerator(99)
	const minFloor, maxFloor = 0.10, 15.00
	for i := 0; i < 100; i++ {
		item := g.GenerateItem(fmt.Sprintf("x-%d", i))
		if item.FloorPrice < minFloor || item.FloorPrice > maxFloor {
			t.Fatalf("item %d: FloorPrice %v not in [%v, %v]", i, item.FloorPrice, minFloor, maxFloor)
		}
	}
}

func TestGenerateItem_VideoFloorBias(t *testing.T) {
	g := NewItemGenerator(7)
	for i := 0; i < 100; i++ {
		item := g.GenerateItem(fmt.Sprintf("v-%d", i))
		item.MediaType = "video"
		item.BannerSizes = bannerSizeMap["video"]
		item.FloorPrice = g.floorPrice("video")
		if item.FloorPrice < 1.00 || item.FloorPrice > 15.00 {
			t.Fatalf("video floor %v not in [1.00, 15.00]", item.FloorPrice)
		}
	}
}

func TestGenerateItem_GDPRLogic(t *testing.T) {
	tests := []struct {
		country string
		want    bool
	}{
		{"DE", true},
		{"FR", true},
		{"GB", true},
		{"US", false},
		{"CA", false},
		{"AU", false},
	}
	for _, tt := range tests {
		t.Run(tt.country, func(t *testing.T) {
			if got := gdprApplies(tt.country); got != tt.want {
				t.Fatalf("gdprApplies(%q) = %v, want %v", tt.country, got, tt.want)
			}
		})
	}
}

func TestGenerateItem_OSDeviceConsistency(t *testing.T) {
	g := NewItemGenerator(12345)
	for i := 0; i < 200; i++ {
		item := g.GenerateItem(fmt.Sprintf("os-%d", i))
		switch item.DeviceType {
		case "mobile", "tablet":
			if item.OS == "windows" || item.OS == "macos" {
				t.Fatalf("%s device got OS %q", item.DeviceType, item.OS)
			}
		case "desktop":
			if item.OS == "ios" || item.OS == "android" {
				t.Fatalf("desktop got OS %q", item.OS)
			}
		case "ctv":
			if item.OS != "other" {
				t.Fatalf("ctv want OS other, got %q", item.OS)
			}
		default:
			t.Fatalf("unexpected DeviceType %q", item.DeviceType)
		}
	}
}

func TestGenerateItem_DealIDRate(t *testing.T) {
	g := NewItemGenerator(5000)
	var nonEmpty int
	const n = 500
	for i := 0; i < n; i++ {
		item := g.GenerateItem(fmt.Sprintf("d-%d", i))
		if item.DealID != "" {
			nonEmpty++
		}
	}
	rate := float64(nonEmpty) / float64(n)
	if rate < 0.10 || rate > 0.60 {
		t.Fatalf("non-empty DealID rate %v (%d/%d), want in [0.10, 0.60]", rate, nonEmpty, n)
	}
}

func TestGenerateItem_Deterministic(t *testing.T) {
	const seed int64 = 777
	const auctionID = "SAME-AUCTION"
	a := NewItemGenerator(seed)
	b := NewItemGenerator(seed)
	gotA := a.GenerateItem(auctionID)
	gotB := b.GenerateItem(auctionID)
	if !reflect.DeepEqual(gotA, gotB) {
		t.Fatalf("items differ:\n%+v\nvs\n%+v", gotA, gotB)
	}
}

func TestGenerateItem_AuctionTypeValid(t *testing.T) {
	g := NewItemGenerator(3)
	for i := 0; i < 100; i++ {
		item := g.GenerateItem(fmt.Sprintf("at-%d", i))
		if item.AuctionType != 1 && item.AuctionType != 2 {
			t.Fatalf("AuctionType %d not in {1,2}", item.AuctionType)
		}
	}
}
