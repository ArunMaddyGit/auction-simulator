package config

import (
	"fmt"
	"math"
	"runtime"
	"runtime/debug"

	"auction-simulator/models"
)

// ResourceManager applies and restores process-wide CPU and memory limits for reproducible runs.
type ResourceManager struct {
	cfg               models.ResourceConfig
	originalMaxProcs  int
	appliedVCPUs      int
	appliedMemoryMB   int64
}

// NewResourceManager captures the current GOMAXPROCS and stores the target config (Apply is separate).
func NewResourceManager(cfg models.ResourceConfig) *ResourceManager {
	return &ResourceManager{
		cfg:              cfg,
		originalMaxProcs: runtime.GOMAXPROCS(0),
	}
}

// Apply sets GOMAXPROCS and optionally a soft memory limit from cfg.
func (rm *ResourceManager) Apply() error {
	n := runtime.NumCPU()
	if rm.cfg.MaxVCPUs <= 0 {
		rm.appliedVCPUs = n
	} else if rm.cfg.MaxVCPUs < n {
		rm.appliedVCPUs = rm.cfg.MaxVCPUs
	} else {
		rm.appliedVCPUs = n
	}
	runtime.GOMAXPROCS(rm.appliedVCPUs)

	if rm.cfg.MaxMemoryMB <= 0 {
		rm.appliedMemoryMB = 0
	} else {
		rm.appliedMemoryMB = rm.cfg.MaxMemoryMB
		debug.SetMemoryLimit(rm.cfg.MaxMemoryMB * 1024 * 1024)
	}

	return nil
}

// Restore reverts GOMAXPROCS and clears the memory limit.
func (rm *ResourceManager) Restore() {
	runtime.GOMAXPROCS(rm.originalMaxProcs)
	debug.SetMemoryLimit(math.MaxInt64)
}

// Report returns a ResourceConfig reflecting limits actually applied (other fields copied from cfg).
func (rm *ResourceManager) Report() models.ResourceConfig {
	return models.ResourceConfig{
		MaxVCPUs:         rm.appliedVCPUs,
		MaxMemoryMB:      rm.appliedMemoryMB,
		NumAuctions:      rm.cfg.NumAuctions,
		NumBidders:       rm.cfg.NumBidders,
		AuctionTimeoutMS: rm.cfg.AuctionTimeoutMS,
	}
}

// String summarizes applied resources for logs.
func (rm *ResourceManager) String() string {
	avail := runtime.NumCPU()
	memPart := "off"
	if rm.appliedMemoryMB > 0 {
		memPart = fmt.Sprintf("%dMB", rm.appliedMemoryMB)
	}
	return fmt.Sprintf("Resources: vCPUs=%d/%d (of %d available), MemoryLimit=%s",
		rm.appliedVCPUs, avail, avail, memPart)
}
