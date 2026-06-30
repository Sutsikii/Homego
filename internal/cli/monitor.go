package cli

import (
	"context"
	"fmt"
	"os"

	"homego/internal/alert"
	"homego/internal/config"
	"homego/internal/system"
)

func runMonitor() error {
	ctx := context.Background()

	cfg, err := config.Load(config.Path())
	if err != nil {
		return err
	}

	stats, err := system.GetSystemStats(ctx)
	if err != nil {
		return err
	}
	printStats(stats)

	breaches := alert.Evaluate(stats, cfg.Thresholds)
	if len(breaches) == 0 {
		return nil
	}

	for _, b := range breaches {
		fmt.Fprintln(os.Stderr, "⚠️  "+b.String())
	}

	if !cfg.AlertsEnabled() {
		fmt.Fprintln(os.Stderr, "aucun salon Discord configure (voir 'homego channel add')")
		return nil
	}

	notifier := alert.NewDiscordNotifier(cfg.DiscordWebhooks)
	if err := notifier.Notify(ctx, breaches); err != nil {
		return fmt.Errorf("envoi alerte Discord: %w", err)
	}
	return nil
}

func printStats(stats system.Stats) {
	fmt.Printf("CPU  : %.1f%% utilise (%d coeurs)\n", stats.CPU.UsedPercent, stats.CPU.Cores)
	fmt.Printf("RAM  : %.1f%% utilise (%s / %s)\n",
		stats.Memory.UsedPercent, formatBytes(stats.Memory.Used), formatBytes(stats.Memory.Total))
	fmt.Printf("DISK : %.1f%% utilise (%s / %s)\n",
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
