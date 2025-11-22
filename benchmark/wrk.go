package benchmark

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type WrkResult struct {
	RequestsPerSecond  float64           `json:"requests_per_second"`
	TransferPerSecond  string            `json:"transfer_per_second"`
	LatencyAvg         string            `json:"latency_avg"`
	LatencyStdev       string            `json:"latency_stdev"`
	LatencyMax         string            `json:"latency_max"`
	LatencyPercentiles map[string]string `json:"latency_percentiles"` // 延迟百分位
	RequestsTotal      int               `json:"requests_total"`
	ErrorsTotal        int               `json:"errors_total"`
	Duration           string            `json:"duration"`
	SocketErrors       SocketErrors      `json:"socket_errors"`
	RequestsPerThread  float64           `json:"requests_per_thread"`
	TransferTotal      string            `json:"transfer_total"`
}

type SocketErrors struct {
	Connect int `json:"connect"`
	Read    int `json:"read"`
	Write   int `json:"write"`
	Timeout int `json:"timeout"`
}

func ParseWrkOutput(output string) (*WrkResult, error) {
	result := &WrkResult{
		LatencyPercentiles: make(map[string]string),
	}

	// 解析每秒请求数
	rpsRe := regexp.MustCompile(`Requests/sec:\s+([\d.]+)`)
	if matches := rpsRe.FindStringSubmatch(output); len(matches) > 1 {
		if rps, err := strconv.ParseFloat(matches[1], 64); err == nil {
			result.RequestsPerSecond = rps
		}
	}

	// 解析传输速率
	transferRe := regexp.MustCompile(`Transfer/sec:\s+([\d.]+\s*\w+)`)
	if matches := transferRe.FindStringSubmatch(output); len(matches) > 1 {
		result.TransferPerSecond = matches[1]
	}

	// 解析总传输量
	transferTotalRe := regexp.MustCompile(`(\d+\.?\d*\w+)\s+received`)
	if matches := transferTotalRe.FindStringSubmatch(output); len(matches) > 1 {
		result.TransferTotal = matches[1]
	}

	// 解析延迟统计
	latencyRe := regexp.MustCompile(`Latency\s+([\d.]+\w+)\s+([\d.]+\w+)\s+([\d.]+\w+)`)
	if matches := latencyRe.FindStringSubmatch(output); len(matches) > 3 {
		result.LatencyAvg = matches[1]
		result.LatencyStdev = matches[2]
		result.LatencyMax = matches[3]
	}

	// 解析延迟百分位
	percentileRe := regexp.MustCompile(`\s+(\d+\.?\d*)%\s+([\d.]+\w+)`)
	lines := strings.Split(output, "\n")
	inLatencySection := false

	for _, line := range lines {
		if strings.Contains(line, "Latency Distribution") {
			inLatencySection = true
			continue
		}
		if inLatencySection {
			if matches := percentileRe.FindStringSubmatch(line); len(matches) > 2 {
				percentile := matches[1] + "%"
				result.LatencyPercentiles[percentile] = matches[2]
			}
			// 如果遇到空行，退出延迟分布区域
			if strings.TrimSpace(line) == "" {
				inLatencySection = false
			}
		}
	}

	// 解析总请求数
	totalRe := regexp.MustCompile(`(\d+)\s+requests in`)
	if matches := totalRe.FindStringSubmatch(output); len(matches) > 1 {
		if total, err := strconv.Atoi(matches[1]); err == nil {
			result.RequestsTotal = total
		}
	}

	// 解析错误数
	errorsRe := regexp.MustCompile(`Non-2xx or 3xx responses:\s+(\d+)`)
	if matches := errorsRe.FindStringSubmatch(output); len(matches) > 1 {
		if errors, err := strconv.Atoi(matches[1]); err == nil {
			result.ErrorsTotal = errors
		}
	}

	// 解析socket错误
	connectErrorsRe := regexp.MustCompile(`Socket errors: connect (\d+)`)
	readErrorsRe := regexp.MustCompile(`read (\d+)`)
	writeErrorsRe := regexp.MustCompile(`write (\d+)`)
	timeoutErrorsRe := regexp.MustCompile(`timeout (\d+)`)

	if matches := connectErrorsRe.FindStringSubmatch(output); len(matches) > 1 {
		if val, err := strconv.Atoi(matches[1]); err == nil {
			result.SocketErrors.Connect = val
		}
	}
	if matches := readErrorsRe.FindStringSubmatch(output); len(matches) > 1 {
		if val, err := strconv.Atoi(matches[1]); err == nil {
			result.SocketErrors.Read = val
		}
	}
	if matches := writeErrorsRe.FindStringSubmatch(output); len(matches) > 1 {
		if val, err := strconv.Atoi(matches[1]); err == nil {
			result.SocketErrors.Write = val
		}
	}
	if matches := timeoutErrorsRe.FindStringSubmatch(output); len(matches) > 1 {
		if val, err := strconv.Atoi(matches[1]); err == nil {
			result.SocketErrors.Timeout = val
		}
	}

	// 解析测试时长
	durationRe := regexp.MustCompile(`requests in ([\d.]+[a-z]+),`)
	if matches := durationRe.FindStringSubmatch(output); len(matches) > 1 {
		result.Duration = matches[1]
	}

	// 计算每线程请求数
	if result.RequestsTotal > 0 && result.RequestsPerSecond > 0 {
		result.RequestsPerThread = result.RequestsPerSecond / float64(result.RequestsTotal) * float64(result.RequestsTotal)
	}

	return result, nil
}

func BuildWrkCommand(url string, threads, connections int, duration, script string, latency bool) string {
	cmd := fmt.Sprintf("wrk -t%d -c%d -d%s", threads, connections, duration)

	if script != "" {
		cmd += fmt.Sprintf(" -s %s", script)
	}

	// 添加详细统计信息，包括延迟分布
	cmd += " --latency"

	cmd += fmt.Sprintf(" %s", url)
	return cmd
}

// 检查 wrk 是否安装
func CheckWrkInstalled() string {
	return "which wrk || echo 'wrk not installed'"
}

// 安装 wrk (适用于基于 apt 的系统)
func InstallWrkCommand() string {
	return "apt-get update && apt-get install -y build-essential libssl-dev git && " +
		"git clone https://github.com/wg/wrk.git /tmp/wrk && " +
		"cd /tmp/wrk && make && cp wrk /usr/local/bin/"
}
