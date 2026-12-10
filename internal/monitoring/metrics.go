package monitoring

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

type cpuSample struct {
	total uint64
	idle  uint64
}

func parseProcStat(r io.Reader) (cpuSample, error) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 || fields[0] != "cpu" {
			continue
		}

		values := make([]uint64, 0, len(fields)-1)
		for _, field := range fields[1:] {
			value, err := strconv.ParseUint(field, 10, 64)
			if err != nil {
				return cpuSample{}, fmt.Errorf("parse cpu field %q: %w", field, err)
			}
			values = append(values, value)
		}
		if len(values) < 4 {
			return cpuSample{}, fmt.Errorf("cpu line has %d values, want at least 4", len(values))
		}

		var total uint64
		for _, value := range values {
			total += value
		}
		idle := values[3]
		if len(values) > 4 {
			idle += values[4]
		}
		return cpuSample{total: total, idle: idle}, nil
	}
	if err := scanner.Err(); err != nil {
		return cpuSample{}, err
	}
	return cpuSample{}, fmt.Errorf("cpu line not found")
}

func cpuPercent(previous, current cpuSample) float64 {
	if current.total <= previous.total {
		return 0
	}
	totalDelta := current.total - previous.total
	idleDelta := uint64(0)
	if current.idle >= previous.idle {
		idleDelta = current.idle - previous.idle
	}
	if idleDelta > totalDelta {
		idleDelta = totalDelta
	}
	usage := 100 * (1 - float64(idleDelta)/float64(totalDelta))
	if usage < 0 {
		return 0
	}
	if usage > 100 {
		return 100
	}
	return usage
}

type memoryInfo struct {
	total     uint64
	available uint64
	swapTotal uint64
	swapFree  uint64
}

func parseMemInfo(r io.Reader) (memoryInfo, error) {
	values := make(map[string]uint64)
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			continue
		}
		name := strings.TrimSuffix(fields[0], ":")
		value, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			continue
		}
		values[name] = value * 1024
	}
	if err := scanner.Err(); err != nil {
		return memoryInfo{}, err
	}
	if values["MemTotal"] == 0 {
		return memoryInfo{}, fmt.Errorf("MemTotal not found")
	}

	available := values["MemAvailable"]
	if available == 0 {
		available = values["MemFree"] + values["Buffers"] + values["Cached"]
	}

	return memoryInfo{
		total:     values["MemTotal"],
		available: available,
		swapTotal: values["SwapTotal"],
		swapFree:  values["SwapFree"],
	}, nil
}

func parseLoadAvg(r io.Reader) ([3]float64, error) {
	var load [3]float64
	data, err := io.ReadAll(io.LimitReader(r, 512))
	if err != nil {
		return load, err
	}
	fields := strings.Fields(string(data))
	if len(fields) < 3 {
		return load, fmt.Errorf("loadavg has %d fields, want at least 3", len(fields))
	}
	for i := 0; i < 3; i++ {
		value, err := strconv.ParseFloat(fields[i], 64)
		if err != nil {
			return load, fmt.Errorf("parse loadavg field %q: %w", fields[i], err)
		}
		load[i] = value
	}
	return load, nil
}

func parseUptime(r io.Reader) (time.Duration, error) {
	data, err := io.ReadAll(io.LimitReader(r, 256))
	if err != nil {
		return 0, err
	}
	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return 0, fmt.Errorf("uptime is empty")
	}
	seconds, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0, fmt.Errorf("parse uptime %q: %w", fields[0], err)
	}
	if seconds < 0 {
		return 0, fmt.Errorf("negative uptime")
	}
	return time.Duration(seconds * float64(time.Second)), nil
}
