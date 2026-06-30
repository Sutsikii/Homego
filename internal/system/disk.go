package system

import (
	"context"

	"github.com/shirou/gopsutil/v4/disk"
)

// Sous Windows, gopsutil accepte "/" et l'interprète comme le volume système.
const diskRootPath = "/"

type DiskStats struct {
	Path        string  `json:"path"`
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	Free        uint64  `json:"free"`
	UsedPercent float64 `json:"used_percent"`
}

func getDiskStats(ctx context.Context) (DiskStats, error) {
	usage, err := disk.UsageWithContext(ctx, diskRootPath)
	if err != nil {
		return DiskStats{}, err
	}

	return DiskStats{
		Path:        usage.Path,
		Total:       usage.Total,
		Used:        usage.Used,
		Free:        usage.Free,
		UsedPercent: usage.UsedPercent,
	}, nil
}
