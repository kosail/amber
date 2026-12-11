package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func AnalyzeProcess(dir os.DirEntry) ProcessResult {
	// Get the process information (name, Pid, mem, threads)
	statusPath := filepath.Join("/proc", dir.Name(), "/status")
	procStat, err := os.ReadFile(statusPath)
	if err != nil {
		return ProcessResult{
			ProcessInfo{}, err,
		}
	}

	// Get the process CPU ticks
	cpuPath := filepath.Join("/proc", dir.Name(), "/stat")
	cpuStatFile, err := os.ReadFile(cpuPath)
	if err != nil {
		return ProcessResult{
			ProcessInfo{}, err,
		}
	}

	cpuStat := string(cpuStatFile)
	if len(cpuStat) < 1 {
		return ProcessResult{
			ProcessInfo{}, err,
		}
	}

	// Field 2 (the process name in parentheses) can contain spaces and parentheses,
	// like (Web Content) or (foo (bar)). Thus, we count starting in the last )
	startIndex := strings.LastIndexByte(cpuStat, ')')
	if startIndex == -1 {
		return ProcessResult{
			ProcessInfo{}, err,
		}
	}

	cpuFields := strings.Fields(cpuStat[startIndex+1:]) // Add 1 to omit the ')'
	utime, uErr := strconv.ParseUint(cpuFields[11], 10, 0)
	stime, sErr := strconv.ParseUint(cpuFields[12], 10, 0)
	if uErr != nil {
		return ProcessResult{
			ProcessInfo{}, uErr,
		}
	}
	if sErr != nil {
		return ProcessResult{
			ProcessInfo{}, sErr,
		}
	}

	// Parse the raw stats content into a map for easy handle later on
	lines := strings.Split(string(procStat), "\n")
	stats, err := mapStats(lines)
	if err != nil {
		return ProcessResult{
			ProcessInfo{}, err,
		}
	}

	// Get the total memory in usage (physical)
	mem := stats["VmRSS"]
	physicalMemory := GetMemory(mem)

	return ProcessResult{
		ProcessInfo{
			stats["Pid"],
			stats["Name"],
			utime + stime,
			physicalMemory,
			stats["Threads"],
		},
		nil,
	}
}
