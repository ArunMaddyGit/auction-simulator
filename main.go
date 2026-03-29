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
	"auction-simulator/constants"
	"auction-simulator/models"
	"auction-simulator/output"
)

func main() {
	// Set a default seed for the random number generator
	defaultSeed := time.Now().UnixNano()

	// Read values for vcpu, memory, auctions, bidders, and timeout from users and override the default values
	// vcpu, memory = 0 ; use all available
	vcpus := flag.Int("vcpus", 0, "override MaxVCPUs (0 = all available)")
	memory := flag.Int("memory", 0, "override MaxMemoryMB (0 = no limit)")
	auctions := flag.Int("auctions", 40, "override NumAuctions")
	bidders := flag.Int("bidders", 100, "override NumBidders")
	timeout := flag.Int("timeout", 500, "override AuctionTimeoutMS in milliseconds")

	flag.Parse()

	// Create a config object with the values from the users
	cfg := config.Config{
		ResourceConfig: models.ResourceConfig{
			MaxVCPUs:         *vcpus,
			MaxMemoryMB:      int64(*memory),
			NumAuctions:      *auctions,
			NumBidders:       *bidders,
			AuctionTimeoutMS: *timeout,
		},
	}

	// Validate the config values
	if err := cfg.Validate(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// Create a resource manager object with the values from the config
	rmCfg := models.ResourceConfig{
		MaxVCPUs:         cfg.MaxVCPUs,
		MaxMemoryMB:      cfg.MaxMemoryMB,
		NumAuctions:      cfg.NumAuctions,
		NumBidders:       cfg.NumBidders,
		AuctionTimeoutMS: cfg.AuctionTimeoutMS,
	}

	rm := config.NewResourceManager(rmCfg)
	// Run Apply() to Set cpu and memory limits
	if err := rm.Apply(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// on exit, restore cpu and memory limits
	defer rm.Restore()

	fmt.Println(rm.String())

	// Create a writer object to write the results to the output directory
	writer, err := output.NewOutputWriter(constants.OutputDir, constants.PrettyPrintJSON)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// Create a bidder pool object to create the bidders list
	pool := bidder.NewBidderPool(cfg.NumBidders, defaultSeed)

	// Create a generator object to generate the auction items
	generator := auction.NewItemGenerator(defaultSeed)

	// Create a manager object to run the auctions
	manager := auction.NewManager(cfg, pool, generator, writer)

	// Create a context object to cancel the auctions
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create a channel to listen for signals
	sigCh := make(chan os.Signal, 1)
	// Notify the channel for interrupt and termination signals
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	// Create a goroutine to listen for signals
	go func() {
		select {
		case <-sigCh:
			// If a signal is received, cancel the auctions and print a message
			cancel()
			fmt.Println("Termination signal Received. Shutting down gracefully...")
		case <-ctx.Done():
			// If the context is done, do nothing
		}
	}()

	// Print the number of auctions and bidders
	fmt.Printf("Starting %d auctions with %d bidders...\n", cfg.NumAuctions, cfg.NumBidders)

	// Run the auctions
	summary, runErr := manager.Run(ctx)
	if runErr != nil {
		fmt.Fprintln(os.Stderr, runErr)
	}

	// Write the summary to the output directory ./results/
	if err := writer.WriteSummary(summary); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	// Write the text report to the output directory ./results/
	if err := writer.WriteTextReport(summary, manager.Results()); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	// Get the report on the cpu and memory limits
	report := rm.Report()

	// Print the simulation complete message and summary
	fmt.Println("=== SIMULATION COMPLETE ===")
	fmt.Printf("First auction started : %s\n", summary.FirstAuctionStart.Format(time.RFC3339))
	fmt.Printf("Last auction ended    : %s\n", summary.LastAuctionEnd.Format(time.RFC3339))
	fmt.Printf("Total wall-clock time : %dms\n", summary.TotalDuration.Milliseconds())
	fmt.Printf("Auctions completed    : %d/%d\n", summary.CompletedAuctions, summary.TotalAuctions)
	fmt.Printf("Auctions with no bids : %d\n", summary.AuctionsWithNoBids)
	fmt.Printf("Output written to     : %s/\n", filepath.ToSlash(writer.ResultsDir()))
	fmt.Printf("vCPUs used            : %d\n", report.MaxVCPUs)
	if report.MaxMemoryMB > 0 {
		fmt.Printf("Memory limit          : %dMB\n", report.MaxMemoryMB)
	} else {
		fmt.Println("Memory limit          : off")
	}
}
