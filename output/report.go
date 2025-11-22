package output

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"github.com/dreamsxin/ssh-benchmark/benchmark"
	"github.com/dreamsxin/ssh-benchmark/network"
)

type ServerResult struct {
	Host        string               `json:"host"`
	NetworkInfo *network.NetworkInfo `json:"network_info"`
	WrkResult   *benchmark.WrkResult `json:"wrk_result"`
	Error       string               `json:"error,omitempty"`
	Timestamp   time.Time            `json:"timestamp"`
}

type Report struct {
	Results []ServerResult `json:"results"`
	Summary Summary        `json:"summary"`
}

type Summary struct {
	TotalServers int     `json:"total_servers"`
	SuccessCount int     `json:"success_count"`
	FailedCount  int     `json:"failed_count"`
	AvgRPS       float64 `json:"avg_rps"`
	MaxRPS       float64 `json:"max_rps"`
	MinRPS       float64 `json:"min_rps"`
	AvgLatency   string  `json:"avg_latency"`
}

func PrintTableReport(report *Report) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)

	fmt.Fprintln(w, "HOST\tNETWORK SPEED\tIP ADDRESS\tREQUESTS/S\tLATENCY AVG\tERRORS\tSTATUS")
	fmt.Fprintln(w, "----\t------------\t----------\t----------\t-----------\t------\t------")

	for _, result := range report.Results {
		status := "✓"
		networkSpeed := "N/A"
		ipAddress := "N/A"
		rps := "N/A"
		latency := "N/A"
		errors := "N/A"

		if result.Error != "" {
			status = "✗"
		} else {
			if result.NetworkInfo != nil {
				networkSpeed = result.NetworkInfo.Speed
				ipAddress = result.NetworkInfo.IPAddress
			}
			if result.WrkResult != nil {
				rps = fmt.Sprintf("%.0f", result.WrkResult.RequestsPerSecond)
				latency = result.WrkResult.LatencyAvg
				errors = fmt.Sprintf("%d", result.WrkResult.ErrorsTotal)
			}
		}

		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			result.Host, networkSpeed, ipAddress, rps, latency, errors, status)
	}

	w.Flush()

	// 打印摘要
	fmt.Printf("\nSUMMARY:\n")
	fmt.Printf("Total Servers: %d\n", report.Summary.TotalServers)
	fmt.Printf("Successful: %d\n", report.Summary.SuccessCount)
	fmt.Printf("Failed: %d\n", report.Summary.FailedCount)
	fmt.Printf("Average RPS: %.0f\n", report.Summary.AvgRPS)
	fmt.Printf("Max RPS: %.0f\n", report.Summary.MaxRPS)
	fmt.Printf("Min RPS: %.0f\n", report.Summary.MinRPS)
	if report.Summary.AvgLatency != "" {
		fmt.Printf("Average Latency: %s\n", report.Summary.AvgLatency)
	}
}

// 打印详细的延迟报告
func PrintLatencyReport(report *Report) {
	fmt.Println("\nDETAILED LATENCY REPORT:")
	fmt.Println("========================")

	for _, result := range report.Results {
		if result.Error == "" && result.WrkResult != nil {
			fmt.Printf("\nHost: %s\n", result.Host)
			fmt.Printf("Average Latency: %s\n", result.WrkResult.LatencyAvg)
			fmt.Printf("Max Latency: %s\n", result.WrkResult.LatencyMax)
			fmt.Printf("Standard Deviation: %s\n", result.WrkResult.LatencyStdev)

			if len(result.WrkResult.LatencyPercentiles) > 0 {
				fmt.Println("Latency Percentiles:")
				// 按照百分比排序显示
				percentiles := []string{"50%", "75%", "90%", "99%"}
				for _, p := range percentiles {
					if value, exists := result.WrkResult.LatencyPercentiles[p]; exists {
						fmt.Printf("  %s: %s\n", p, value)
					}
				}
			}

			if result.WrkResult.SocketErrors.Connect > 0 ||
				result.WrkResult.SocketErrors.Read > 0 ||
				result.WrkResult.SocketErrors.Write > 0 ||
				result.WrkResult.SocketErrors.Timeout > 0 {
				fmt.Println("Socket Errors:")
				fmt.Printf("  Connect: %d, Read: %d, Write: %d, Timeout: %d\n",
					result.WrkResult.SocketErrors.Connect,
					result.WrkResult.SocketErrors.Read,
					result.WrkResult.SocketErrors.Write,
					result.WrkResult.SocketErrors.Timeout)
			}
			fmt.Println("---")
		}
	}
}

func SaveJSONReport(report *Report, filename string) error {
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}
