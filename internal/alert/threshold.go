package alert

import (
	"fmt"

	"homego/internal/config"
	"homego/internal/system"
)

type Breach struct {
	Metric    string
	Value     float64
	Threshold float64
}

func (b Breach) String() string {
	return fmt.Sprintf("%s : %.1f%% (seuil %.1f%%)", b.Metric, b.Value, b.Threshold)
}

func Evaluate(stats system.Stats, t config.Thresholds) []Breach {
	var breaches []Breach

	if stats.CPU.UsedPercent > t.CPU {
		breaches = append(breaches, Breach{"CPU", stats.CPU.UsedPercent, t.CPU})
	}
	if stats.Memory.UsedPercent > t.RAM {
		breaches = append(breaches, Breach{"RAM", stats.Memory.UsedPercent, t.RAM})
	}
	if stats.Disk.UsedPercent > t.Disk {
		breaches = append(breaches, Breach{"DISK", stats.Disk.UsedPercent, t.Disk})
	}

	return breaches
}
