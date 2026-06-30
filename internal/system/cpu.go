package system

import (
	"context"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
)

const cpuSampleInterval = 200 * time.Millisecond

type CPUStats struct {
	UsedPercent float64 `json:"used_percent"`
	Cores       int     `json:"cores"`
}

func getCPUStats(ctx context.Context) (CPUStats, error) {
	percentages, err := cpu.PercentWithContext(ctx, cpuSampleInterval, false)
	if err != nil {
		return CPUStats{}, err
	}

	cores, err := cpu.CountsWithContext(ctx, true)
	if err != nil {
		return CPUStats{}, err
	}

	var used float64
	if len(percentages) > 0 {
		used = percentages[0]
	}

	return CPUStats{
		UsedPercent: used,
		Cores:       cores,
	}, nil
}
