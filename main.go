package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/tabwriter"
)

func validateErr(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func mapStats(file []string) (map[string]string, error) {
	m := make(map[string]string)

	for _, line := range file {
		parts := strings.Split(line, "\t")

		if len(parts) == 2 {
			key, _, _ := strings.Cut(parts[0], ":")
			value := parts[len(parts)-1]

			m[key] = value
		}
	}

	if len(m) > 0 {
		return m, nil
	}

	return nil, errors.New("invalid input slice")
}

func main() {
	entries, err := os.ReadDir("/proc")
	validateErr(err)

	// Filter out to get only the directories that are actual processes.
	// All processes are a folder, which folder name is the actual process ID (PID)
	var procDirs []os.DirEntry

	for _, entry := range entries {
		if entry.IsDir() {
			if _, err := strconv.Atoi(entry.Name()); err == nil {
				procDirs = append(procDirs, entry)
			}
		}
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 8, ' ', 0)

	_, _ = fmt.Fprintln(w, "INDEX\tPID\tNAME\tCPU\tMEM\tTHREADS")
	_, _ = fmt.Fprintln(w, "---\t---\t---\t---\t---\t---")

	for index, dir := range procDirs {
		fullPath := filepath.Join("/proc", dir.Name(), "/status")
		procStat, err := os.ReadFile(fullPath)
		if err != nil {
			continue
		}

		// Parse the raw stats content into a map for easy handle later on
		lines := strings.Split(string(procStat), "\n")
		stats, err := mapStats(lines)
		validateErr(err)

		// Get the total memory in usage (physical)
		mem := stats["VmRSS"]
		physicalMemory := GetMemory(mem)

		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\n",
			index,
			stats["Pid"],
			stats["Name"],
			"x",
			physicalMemory,
			stats["Threads"])
	}

	_ = w.Flush()
}
