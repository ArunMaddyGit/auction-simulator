package auction

import (
	"fmt"
	"math"
	"math/rand"

	"auction-simulator/models"
)

var (
	adUnitCodes = []string{
		"div-gpt-leaderboard",
		"div-gpt-mrec",
		"div-gpt-halfpage",
		"div-gpt-skyscraper",
		"div-gpt-interstitial",
		"div-gpt-native",
		"div-gpt-video-pre",
		"div-gpt-sticky-footer",
	}

	mediaTypes = []string{"banner", "video", "native"}

	bannerSizeMap = map[string]string{
		"banner": "728x90,300x250,160x600",
		"video":  "640x480,1280x720",
		"native": "1x1",
	}

	placementTypes = []string{"above_the_fold", "below_the_fold", "interstitial"}

	domains = []string{
		"news.example.com",
		"sports.example.com",
		"finance.example.com",
		"tech.example.com",
		"lifestyle.example.com",
		"gaming.example.com",
		"health.example.com",
		"travel.example.com",
	}

	geoCountries = []string{"US", "GB", "DE", "FR", "CA", "AU", "IN", "BR"}

	geoRegions = map[string][]string{
		"US": {"CA", "NY", "TX", "FL"},
		"GB": {"ENG", "SCT", "WLS"},
		"DE": {"BY", "BE", "HH"},
		"FR": {"IDF", "ARA", "BRE"},
		"CA": {"ON", "BC", "QC"},
		"AU": {"NSW", "VIC", "QLD"},
		"IN": {"MH", "DL", "KA"},
		"BR": {"SP", "RJ", "MG"},
	}

	deviceTypes = []string{"desktop", "mobile", "tablet", "ctv"}

	osByDevice = map[string][]string{
		"mobile":  {"ios", "android"},
		"desktop": {"windows", "macos", "other"},
		"tablet":  {"ios", "android"},
		"ctv":     {"other"},
	}

	browsers = []string{"chrome", "safari", "firefox", "edge", "other"}

	iabCategories = []string{
		"IAB1-1", "IAB2-1", "IAB3-1", "IAB4-1", "IAB5-1",
		"IAB6-1", "IAB7-1", "IAB8-1", "IAB9-1", "IAB10-1",
	}

	userSegments = []string{
		"sports_fan",
		"tech_enthusiast",
		"frequent_traveler",
		"parent",
		"student",
		"finance_focused",
		"gamer",
		"health_conscious",
	}

	gdprCountries = []string{"DE", "FR", "GB"}

	auctionTimeouts = []int{100, 150, 200, 300, 500}
)

// ItemGenerator produces randomized auction items from fixed pools.
type ItemGenerator struct {
	rng *rand.Rand
}

// NewItemGenerator returns a generator with a deterministic RNG for the given seed.
func NewItemGenerator(seed int64) *ItemGenerator {
	return &ItemGenerator{rng: rand.New(rand.NewSource(seed))}
}

// GenerateItem builds a fully populated models.Item for the auction.
func (g *ItemGenerator) GenerateItem(auctionID string) models.Item {
	mediaType := pick(g.rng, mediaTypes)
	domain := pick(g.rng, domains)
	geoCountry := pick(g.rng, geoCountries)
	regions := geoRegions[geoCountry]
	geoRegion := regions[g.rng.Intn(len(regions))]
	deviceType := pick(g.rng, deviceTypes)
	osPool := osByDevice[deviceType]
	osName := osPool[g.rng.Intn(len(osPool))]
	var browser string
	if deviceType == "ctv" {
		browser = "other"
	} else {
		browser = pick(g.rng, browsers)
	}

	var dealID string
	if g.rng.Float64() < 0.30 {
		dealID = fmt.Sprintf("deal-%04d", g.rng.Intn(999))
	}

	return models.Item{
		ImpID:             fmt.Sprintf("imp-%s", auctionID),
		AdUnitCode:        pick(g.rng, adUnitCodes),
		MediaType:         mediaType,
		BannerSizes:       bannerSizeMap[mediaType],
		PlacementType:     pick(g.rng, placementTypes),
		Domain:            domain,
		PageURL:           fmt.Sprintf("https://%s/article-%d", domain, g.rng.Intn(9999)),
		GeoCountry:        geoCountry,
		GeoRegion:         geoRegion,
		DeviceType:        deviceType,
		OS:                osName,
		Browser:           browser,
		FloorPrice:        g.floorPrice(mediaType),
		AuctionType:       1 + g.rng.Intn(2),
		Timeout:           auctionTimeouts[g.rng.Intn(len(auctionTimeouts))],
		DealID:            dealID,
		InventoryCategory: pick(g.rng, iabCategories),
		UserSegment:       pick(g.rng, userSegments),
		GDPR:              gdprApplies(geoCountry),
		CoppaFlag:         g.rng.Float64() < 0.05,
	}
}

func pick(r *rand.Rand, xs []string) string {
	return xs[r.Intn(len(xs))]
}

func round2(x float64) float64 {
	return math.Round(x*100) / 100
}

func (g *ItemGenerator) floorPrice(mediaType string) float64 {
	var min, max float64
	if mediaType == "video" {
		min, max = 1.00, 15.00
	} else {
		min, max = 0.10, 5.00
	}
	return round2(min + g.rng.Float64()*(max-min))
}

func gdprApplies(geoCountry string) bool {
	for _, c := range gdprCountries {
		if c == geoCountry {
			return true
		}
	}
	return false
}
