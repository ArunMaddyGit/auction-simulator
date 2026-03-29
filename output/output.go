package output

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"auction-simulator/models"
)

// ResultsSubdir is the folder name under the output root; all generated files live here (flat).
const ResultsSubdir = "results"

// ResultsPath returns <outputRoot>/results (absolute or relative per outputRoot).
func ResultsPath(outputRoot string) string {
	return filepath.Join(outputRoot, ResultsSubdir)
}

// OutputWriter writes JSON and text under outputRoot/results/
type OutputWriter struct {
	outputRoot  string
	resultsDir  string
	prettyPrint bool
}

// NewOutputWriter creates outputRoot/results (0755). Pass "." for repo-root ./results/.
func NewOutputWriter(outputRoot string, prettyPrint bool) (*OutputWriter, error) {
	resDir := ResultsPath(outputRoot)
	if err := os.MkdirAll(resDir, 0o755); err != nil {
		return nil, err
	}
	return &OutputWriter{
		outputRoot:  outputRoot,
		resultsDir:  resDir,
		prettyPrint: prettyPrint,
	}, nil
}

// ResultsDir is the directory containing auction JSON, summary, and report files.
func (w *OutputWriter) ResultsDir() string {
	return w.resultsDir
}

// OutputRoot is the path passed to NewOutputWriter (parent of results/).
func (w *OutputWriter) OutputRoot() string {
	return w.outputRoot
}

func (w *OutputWriter) marshalJSON(v any) ([]byte, error) {
	if w.prettyPrint {
		return json.MarshalIndent(v, "", "  ")
	}
	return json.Marshal(v)
}

// WriteAuctionResult writes auction-<AuctionID>.json into results/.
func (w *OutputWriter) WriteAuctionResult(result models.AuctionResult) error {
	filename := fmt.Sprintf("auction-%s.json", result.AuctionID)
	path := filepath.Join(w.resultsDir, filename)
	data, err := w.marshalJSON(result)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// WriteSummary writes simulation-summary.json into results/.
func (w *OutputWriter) WriteSummary(summary models.SimulationSummary) error {
	path := filepath.Join(w.resultsDir, "simulation-summary.json")
	data, err := w.marshalJSON(summary)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// WriteTextReport writes simulation-report.txt into results/.
func (w *OutputWriter) WriteTextReport(summary models.SimulationSummary, results []models.AuctionResult) error {
	path := filepath.Join(w.resultsDir, "simulation-report.txt")
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	fmt.Fprintf(f, "AUCTION SIMULATOR REPORT\n")
	fmt.Fprintf(f, "Simulation start: %s\n", summary.FirstAuctionStart.Format(time.RFC3339))
	fmt.Fprintf(f, "Simulation end: %s\n", summary.LastAuctionEnd.Format(time.RFC3339))
	fmt.Fprintf(f, "Total duration (ms): %d\n", summary.TotalDuration.Milliseconds())
	rc := summary.ResourceConfig
	fmt.Fprintf(f, "vCPUs limit           : %d\n", rc.MaxVCPUs)
	if rc.MaxMemoryMB > 0 {
		fmt.Fprintf(f, "Memory limit          : %dMB\n", rc.MaxMemoryMB)
	} else {
		fmt.Fprintln(f, "Memory limit          : off")
	}
	fmt.Fprintf(f, "\n")

	fmt.Fprintf(f, "AuctionID\tFloorPrice\tWinningBid\tWinnerBidderID\tBidsReceived\tDuration(ms)\tTimedOut\n")
	for _, r := range results {
		winnerID := "NO_BID"
		winBid := "NO_BID"
		if r.WinningBid != nil {
			winnerID = r.WinningBid.BidderID
			winBid = fmt.Sprintf("%.2f", r.WinningBid.Amount)
		}
		fmt.Fprintf(f, "%s\t%.2f\t%s\t%s\t%d\t%d\t%t\n",
			r.AuctionID,
			r.Item.FloorPrice,
			winBid,
			winnerID,
			r.BidsReceived,
			r.Duration.Milliseconds(),
			r.TimedOut,
		)
	}

	fmt.Fprintf(f, "\nSUMMARY STATISTICS\n")
	fmt.Fprintf(f, "Auctions with no bids: %d\n", summary.AuctionsWithNoBids)

	return nil
}
