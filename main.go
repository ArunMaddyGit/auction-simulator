package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"auction-simulator/auction"
	"auction-simulator/bidder"
	"auction-simulator/config"
	"auction-simulator/models"
	"auction-simulator/output"
)

func main() {
	defaultSeed := time.Now().UnixNano()

	vcpus := flag.Int("vcpus", 0, "override MaxVCPUs (0 = all available)")
	memory := flag.Int("memory", 512, "override MaxMemoryMB")
	auctions := flag.Int("auctions", 40, "override NumAuctions")
	bidders := flag.Int("bidders", 100, "override NumBidders")
	timeout := flag.Int("timeout", 500, "override AuctionTimeoutMS in milliseconds")
	outputDir := flag.String("output", ".", "parent directory for generated files; artifacts are written only under <parent>/results/")
	seed := flag.Int64("seed", defaultSeed, "random seed")
	pretty := flag.Bool("pretty", true, "pretty-print JSON output files")

	flag.Parse()

	cfg := config.Config{
		ResourceConfig: models.ResourceConfig{
			MaxVCPUs:         *vcpus,
			MaxMemoryMB:      int64(*memory),
			NumAuctions:      *auctions,
			NumBidders:       *bidders,
			AuctionTimeoutMS: *timeout,
		},
	}

	if err := cfg.Validate(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	rmCfg := models.ResourceConfig{
		MaxVCPUs:         cfg.MaxVCPUs,
		MaxMemoryMB:      cfg.MaxMemoryMB,
		NumAuctions:      cfg.NumAuctions,
		NumBidders:       cfg.NumBidders,
		AuctionTimeoutMS: cfg.AuctionTimeoutMS,
	}
	rm := config.NewResourceManager(rmCfg)
	if err := rm.Apply(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer rm.Restore()

	fmt.Println(rm.String())

	writer, err := output.NewOutputWriter(*outputDir, *pretty)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	pool := bidder.NewBidderPool(cfg.NumBidders, *seed)
	generator := auction.NewItemGenerator(*seed)
	manager := auction.NewManager(cfg, pool, generator, writer)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		select {
		case <-sigCh:
			cancel()
			fmt.Println("Shutting down gracefully...")
		case <-ctx.Done():
		}
	}()

	fmt.Printf("Starting %d auctions with %d bidders...\n", cfg.NumAuctions, cfg.NumBidders)

	summary, runErr := manager.Run(ctx)
	if runErr != nil {
		fmt.Fprintln(os.Stderr, runErr)
	}

	if err := writer.WriteSummary(summary); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	if err := writer.WriteTextReport(summary, manager.Results()); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	report := rm.Report()
	fmt.Println("=== SIMULATION COMPLETE ===")
	fmt.Printf("First auction started : %s\n", summary.FirstAuctionStart.Format(time.RFC3339))
	fmt.Printf("Last auction ended    : %s\n", summary.LastAuctionEnd.Format(time.RFC3339))
	fmt.Printf("Total wall-clock time : %dms\n", summary.TotalDuration.Milliseconds())
	fmt.Printf("Auctions completed    : %d/%d\n", summary.CompletedAuctions, summary.TotalAuctions)
	fmt.Printf("Total bids placed     : %d\n", summary.TotalBidsPlaced)
	fmt.Printf("Auctions with no bids : %d\n", summary.AuctionsWithNoBids)
	fmt.Printf("Output written to     : %s/\n", filepath.ToSlash(writer.ResultsDir()))
	fmt.Printf("vCPUs used            : %d\n", report.MaxVCPUs)
	if report.MaxMemoryMB > 0 {
		fmt.Printf("Memory limit          : %dMB\n", report.MaxMemoryMB)
	} else {
		fmt.Println("Memory limit          : off")
	}
}
