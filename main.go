package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/dreamsxin/ssh-benchmark/benchmark"
	"github.com/dreamsxin/ssh-benchmark/config"
	"github.com/dreamsxin/ssh-benchmark/network"
	"github.com/dreamsxin/ssh-benchmark/output"
	"github.com/dreamsxin/ssh-benchmark/ssh"
)

var (
	debugMode = true // 可以通过命令行参数控制
)

func debugLog(format string, args ...interface{}) {
	if debugMode {
		timestamp := time.Now().Format("15:04:05")
		fmt.Printf("[%s] %s\n", timestamp, fmt.Sprintf(format, args...))
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Printf("Usage: %s <config-file> [--verbose]\n", os.Args[0])
		fmt.Println("Example config:")
		printExampleConfig()
		os.Exit(1)
	}

	// 检查是否启用详细模式
	if len(os.Args) > 2 && os.Args[2] == "--verbose" {
		debugMode = true
	}

	debugLog("Starting SSH Benchmark Tool")
	debugLog("Loading configuration from: %s", os.Args[1])

	// 加载配置
	cfg, err := config.LoadConfig(os.Args[1])
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	debugLog("Configuration loaded successfully")
	debugLog("Target servers: %d", len(cfg.Servers))
	debugLog("WRK configuration: %s with %d threads, %d connections for %s",
		cfg.Wrk.URL, cfg.Wrk.Threads, cfg.Wrk.Connections, cfg.Wrk.Duration)

	results := make(chan output.ServerResult, len(cfg.Servers))
	var wg sync.WaitGroup

	startTime := time.Now()

	// 对每个服务器执行检查
	for i, server := range cfg.Servers {
		wg.Add(1)
		go func(s config.ServerConfig, index int) {
			defer wg.Done()

			debugLog("[%d/%d] Starting checks for server: %s", index+1, len(cfg.Servers), s.Host)

			result := output.ServerResult{
				Host:      s.Host,
				Timestamp: time.Now(),
			}

			// 建立SSH连接
			debugLog("[%s] Establishing SSH connection...", s.Host)
			client, err := ssh.NewClient(s.Host, s.Port, s.Username, s.Password, s.KeyFile, cfg.Timeout)
			if err != nil {
				debugLog("[%s] SSH connection failed: %v", s.Host, err)
				result.Error = fmt.Sprintf("SSH connection failed: %v", err)
				results <- result
				return
			}
			defer client.Close()
			debugLog("[%s] SSH connection established successfully", s.Host)

			// 检查网络信息
			debugLog("[%s] Checking network interface: %s", s.Host, s.NetworkInterface)
			networkInfo, err := checkNetworkInfo(client, s.NetworkInterface)
			if err != nil {
				debugLog("[%s] Network check failed: %v", s.Host, err)
				result.Error = fmt.Sprintf("Network check failed: %v", err)
				results <- result
				return
			}
			result.NetworkInfo = networkInfo
			debugLog("[%s] Network information collected: %s %s", s.Host, networkInfo.Speed, networkInfo.IPAddress)

			// 执行wrk测试
			debugLog("[%s] Starting WRK benchmark test...", s.Host)
			wrkResult, err := runWrkTest(client, cfg.Wrk)
			if err != nil {
				debugLog("[%s] WRK test failed: %v", s.Host, err)
				result.Error = fmt.Sprintf("WRK test failed: %v", err)
				results <- result
				return
			}
			result.WrkResult = wrkResult
			debugLog("[%s] WRK test completed: %.0f req/sec, %s avg latency",
				s.Host, wrkResult.RequestsPerSecond, wrkResult.LatencyAvg)

			debugLog("[%s] All checks completed successfully", s.Host)
			results <- result
		}(server, i)
	}

	// 显示进度
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				completed := len(results)
				total := len(cfg.Servers)
				debugLog("Progress: %d/%d servers completed (%.0f%%)",
					completed, total, float64(completed)/float64(total)*100)
			}
		}
	}()

	debugLog("Waiting for all tasks to complete...")
	wg.Wait()
	close(results)

	// 收集结果
	var serverResults []output.ServerResult
	for result := range results {
		serverResults = append(serverResults, result)
	}

	elapsedTime := time.Since(startTime)
	debugLog("All tasks completed in %v", elapsedTime)

	// 生成报告
	debugLog("Generating report...")
	report := generateReport(serverResults)

	// 输出结果
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("BENCHMARK RESULTS")
	fmt.Println(strings.Repeat("=", 80))
	output.PrintTableReport(report)

	// 输出详细延迟报告
	if cfg.Wrk.Latency {
		output.PrintLatencyReport(report)
	}

	// 保存JSON报告
	debugLog("Saving JSON report to benchmark-report.json")
	if err := output.SaveJSONReport(report, "benchmark-report.json"); err != nil {
		log.Printf("Error saving JSON report: %v", err)
	} else {
		debugLog("JSON report saved successfully")
	}

	fmt.Printf("\nTotal execution time: %v\n", elapsedTime)
}

func checkNetworkInfo(client *ssh.Client, interfaceName string) (*network.NetworkInfo, error) {
	commands := network.GetNetworkCommands(interfaceName)

	var combinedOutput string
	for name, cmd := range commands {
		debugLog("[Network] Executing command: %s", name)
		output, err := client.ExecuteCommand(cmd)
		if err != nil {
			return nil, fmt.Errorf("command %s failed: %v", name, err)
		}
		combinedOutput += output + "\n"
	}

	return network.GetNetworkInfo(combinedOutput, interfaceName)
}

func runWrkTest(client *ssh.Client, wrkConfig config.WrkConfig) (*benchmark.WrkResult, error) {
	// 检查wrk是否安装
	debugLog("[WRK] Checking if wrk is installed...")
	output, err := client.ExecuteCommand(benchmark.CheckWrkInstalled())
	if err != nil {
		return nil, fmt.Errorf("wrk check failed: %v", err)
	}

	if strings.Contains(output, "wrk not installed") {
		debugLog("[WRK] wrk not found, attempting to install...")
		installOutput, err := client.ExecuteCommand(benchmark.InstallWrkCommand())
		if err != nil {
			return nil, fmt.Errorf("wrk installation failed: %v\nOutput: %s", err, installOutput)
		}
		debugLog("[WRK] Installation completed")
	} else {
		debugLog("[WRK] wrk is already installed")
	}

	// 执行wrk测试
	wrkCmd := benchmark.BuildWrkCommand(
		wrkConfig.URL,
		wrkConfig.Threads,
		wrkConfig.Connections,
		wrkConfig.Duration,
		wrkConfig.Script,
		wrkConfig.Latency,
	)

	debugLog("[WRK] Executing benchmark: %s", wrkCmd)
	debugLog("[WRK] This may take a while (%s)...", wrkConfig.Duration)

	output, err = client.ExecuteCommandWithOutput(wrkCmd)
	if err != nil {
		return nil, fmt.Errorf("wrk execution failed: %v\nOutput: %s", err, output)
	}

	debugLog("[WRK] Benchmark completed, parsing results...")
	return benchmark.ParseWrkOutput(output)
}

func generateReport(results []output.ServerResult) *output.Report {
	debugLog("Generating summary report...")
	report := &output.Report{
		Results: results,
		Summary: output.Summary{
			TotalServers: len(results),
		},
	}

	var successfulRPS []float64
	var latencies []string

	for _, result := range results {
		if result.Error == "" {
			report.Summary.SuccessCount++
			if result.WrkResult != nil {
				successfulRPS = append(successfulRPS, result.WrkResult.RequestsPerSecond)
				if result.WrkResult.LatencyAvg != "" {
					latencies = append(latencies, result.WrkResult.LatencyAvg)
				}
			}
		} else {
			report.Summary.FailedCount++
		}
	}

	// 计算RPS统计
	if len(successfulRPS) > 0 {
		var total float64
		report.Summary.MinRPS = successfulRPS[0]
		report.Summary.MaxRPS = successfulRPS[0]

		for _, rps := range successfulRPS {
			total += rps
			if rps < report.Summary.MinRPS {
				report.Summary.MinRPS = rps
			}
			if rps > report.Summary.MaxRPS {
				report.Summary.MaxRPS = rps
			}
		}
		report.Summary.AvgRPS = total / float64(len(successfulRPS))
	}

	// 设置平均延迟（简单示例，实际应该解析延迟值）
	if len(latencies) > 0 {
		report.Summary.AvgLatency = latencies[0] // 这里应该计算实际平均值
	}

	debugLog("Report generated: %d successful, %d failed",
		report.Summary.SuccessCount, report.Summary.FailedCount)

	return report
}

func printExampleConfig() {
	exampleConfig := config.Config{
		Servers: []config.ServerConfig{
			{
				Host:             "192.168.1.100",
				Port:             22,
				Username:         "root",
				Password:         "your-password",
				NetworkInterface: "eth0",
			},
			{
				Host:             "192.168.1.101",
				Port:             22,
				Username:         "ubuntu",
				KeyFile:          "/path/to/private_key",
				NetworkInterface: "ens33",
			},
		},
		Wrk: config.WrkConfig{
			URL:         "http://example.com",
			Threads:     4,
			Connections: 100,
			Duration:    "30s",
			Latency:     true, // 启用详细延迟报告
		},
		Timeout: 30,
	}

	jsonData, _ := json.MarshalIndent(exampleConfig, "", "  ")
	fmt.Println(string(jsonData))
}
