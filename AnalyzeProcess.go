package main

import (
	"os"
	"path/filepath"
	"strings"
)

func AnalyzeProcess(dir os.DirEntry) (ProcessInfo, error) {
	fullPath := filepath.Join("/proc", dir.Name(), "/status")
	procStat, err := os.ReadFile(fullPath)
	if err != nil {
		return ProcessInfo{}, err
	}

	// Parse the raw stats content into a map for easy handle later on
	lines := strings.Split(string(procStat), "\n")
	stats, err := mapStats(lines)
	if err != nil {
		return ProcessInfo{}, err
	}

	// Get the total memory in usage (physical)
	mem := stats["VmRSS"]
	physicalMemory := GetMemory(mem)

	return ProcessInfo{
		stats["Pid"],
		stats["Name"],
		"x",
		physicalMemory,
		stats["Threads"],
	}, nil
}
