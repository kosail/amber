package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"runtime"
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

func getCPUTicks() (uint64, error) {
	cpuStatFile, err := os.ReadFile("/proc/stat")
	if err != nil {
		return 0, err
	}

	cpuStat := strings.Split(string(cpuStatFile), "\n")
	if len(cpuStat) < 1 || !strings.HasPrefix(cpuStat[0], "cpu") {
		return 0, errors.New("cannot read CPU usage. Unrecognized /proc/stat format")
	}

	cpuFields := strings.Fields(cpuStat[0])
	var cpuTicks uint64
	for _, t := range cpuFields[1:] {
		value, err := strconv.ParseUint(t, 10, 0)
		if err != nil {
			value = 0
		}

		cpuTicks = cpuTicks + value
	}

	return cpuTicks, nil
}

func main() {
	// Get the CPU ticks since the computer is on.
	totalTicks, err := getCPUTicks()
	prevProcTicks := make(map[string]uint64)

	if err != nil {
		log.Fatal(err)
	}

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

		// Get the CPU ticks for the last second, by getting the difference between
		// the current ticks and the total ticks.
		ticksNow, err := getCPUTicks()
		nextProcTicks := make(map[string]uint64, len(procDirs))

		if err != nil {
			log.Fatal(err)
		}

		var ticks uint64
		if ticksNow > totalTicks {
			ticks = ticksNow - totalTicks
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

			pid := result.Info.PID
			curProc := result.Info.CPUTicks
			nextProcTicks[result.Info.PID] = curProc

			cpuUsage := 0.0
			if prevProc, ok := prevProcTicks[pid]; ok && ticks > 0 && curProc >= prevProc {
				deltaProc := curProc - prevProc
				cpuUsage = (float64(deltaProc) / float64(ticks)) * float64(runtime.NumCPU()) * 100
			}

			cpuStr := fmt.Sprintf("%.1f%%", cpuUsage)

			_, _ = fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\n",
				index,
				result.Info.PID,
				result.Info.Name,
				cpuStr,
				result.Info.Mem,
				result.Info.Threads)
		}

		_ = w.Flush()

		time.Sleep(time.Second)
		totalTicks = ticksNow
		prevProcTicks = nextProcTicks
	}
}
