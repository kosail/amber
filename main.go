package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"
)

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
	for {
		// Clear console on every iteration
		fmt.Print("\033[H\033[2J")

		entries, err := os.ReadDir("/proc")
		if err != nil {
			log.Fatal(err)
		}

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

		results := make(chan ProcessResult)
		for _, dir := range procDirs {
			go func(dir os.DirEntry) {
				results <- AnalyzeProcess(dir)
			}(dir)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 8, ' ', 0)
		_, _ = fmt.Fprintln(w, "INDEX\tPID\tNAME\tCPU\tMEM\tTHREADS")
		_, _ = fmt.Fprintln(w, "---\t---\t---\t---\t---\t---")

		for index := range procDirs {
			result := <-results

			if result.Err != nil {
				continue
			}

			_, _ = fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\n",
				index,
				result.Info.PID,
				result.Info.Name,
				result.Info.CPU,
				result.Info.Mem,
				result.Info.Threads)
		}

		_ = w.Flush()

		time.Sleep(time.Second)
	}
}
