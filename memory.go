package main

import (
	"strconv"
	"strings"
)

func GetMemory(vmRssLine string) string {
	vmRssRaw := strings.Fields(vmRssLine)

	if len(vmRssRaw) != 2 {
		return "0 B"
	}

	value, err := strconv.ParseUint(vmRssRaw[0], 10, 64)
	if err != nil {
		return "0 KB"
	}

	if value < 1024 {
		return vmRssRaw[0] + " KB"
	}

	return strconv.FormatUint(value/1024, 10) + " MB"
}
