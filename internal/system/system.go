package system

import (
	"context"
	"fmt"
)

type Stats struct {
	CPU    CPUStats    `json:"cpu"`
	Memory MemoryStats `json:"memory"`
	Disk   DiskStats   `json:"disk"`
}

func GetSystemStats(ctx context.Context) (Stats, error) {
	cpu, err := getCPUStats(ctx)
	if err != nil {
		return Stats{}, fmt.Errorf("collecte CPU: %w", err)
	}

	mem, err := getMemoryStats(ctx)
	if err != nil {
		return Stats{}, fmt.Errorf("collecte memoire: %w", err)
	}

	disk, err := getDiskStats(ctx)
	if err != nil {
		return Stats{}, fmt.Errorf("collecte disque: %w", err)
	}

	return Stats{
		CPU:    cpu,
		Memory: mem,
		Disk:   disk,
	}, nil
}
