package main

import (
	"context"
	"fmt"
	"os"

	"homego/internal/system"
)

func main() {
	ctx := context.Background()

	stats, err := system.GetSystemStats(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "erreur:", err)
		os.Exit(1)
	}

	fmt.Printf("CPU  : %.1f%% utilisé (%d cœurs)\n", stats.CPU.UsedPercent, stats.CPU.Cores)
	fmt.Printf("RAM  : %.1f%% utilisé (%s / %s)\n",
		stats.Memory.UsedPercent, formatBytes(stats.Memory.Used), formatBytes(stats.Memory.Total))
	fmt.Printf("DISK : %.1f%% utilisé (%s / %s)\n",
		stats.Disk.UsedPercent, formatBytes(stats.Disk.Used), formatBytes(stats.Disk.Total))
}

func formatBytes(b uint64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d o", b)
	}
	div, exp := uint64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %co", float64(b)/float64(div), "KMGTPE"[exp])
}
