package network

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type NetworkInfo struct {
	Interface  string `json:"interface"`
	Speed      string `json:"speed"`       // 网卡速度
	Duplex     string `json:"duplex"`      // 全双工/半双工
	IPAddress  string `json:"ip_address"`  // IP地址
	MACAddress string `json:"mac_address"` // MAC地址
	MTU        int    `json:"mtu"`         // MTU值
	RXBytes    uint64 `json:"rx_bytes"`    // 接收字节数
	TXBytes    uint64 `json:"tx_bytes"`    // 发送字节数
	Errors     int    `json:"errors"`      // 错误数
}

func GetNetworkInfo(output, interfaceName string) (*NetworkInfo, error) {
	info := &NetworkInfo{Interface: interfaceName}

	// 解析 ethtool 输出获取速度和双工模式
	if strings.Contains(output, "Speed:") {
		speedRe := regexp.MustCompile(`Speed:\s*(\d+)\s*(\w+)`)
		duplexRe := regexp.MustCompile(`Duplex:\s*(\w+)`)

		if matches := speedRe.FindStringSubmatch(output); len(matches) > 2 {
			info.Speed = matches[1] + " " + matches[2]
		}

		if matches := duplexRe.FindStringSubmatch(output); len(matches) > 1 {
			info.Duplex = matches[1]
		}
	}

	// 解析 ip addr 输出获取IP和MAC
	ipRe := regexp.MustCompile(`inet\s+(\d+\.\d+\.\d+\.\d+/\d+)`)
	macRe := regexp.MustCompile(`link/ether\s+([a-fA-F0-9:]+)`)

	if matches := ipRe.FindStringSubmatch(output); len(matches) > 1 {
		info.IPAddress = matches[1]
	}

	if matches := macRe.FindStringSubmatch(output); len(matches) > 1 {
		info.MACAddress = matches[1]
	}

	return info, nil
}

func GetNetworkStats(output string) (rxBytes, txBytes uint64, errors int) {
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) >= 11 && fields[0] != "face" {
			if rx, err := strconv.ParseUint(fields[1], 10, 64); err == nil {
				rxBytes += rx
			}
			if tx, err := strconv.ParseUint(fields[9], 10, 64); err == nil {
				txBytes += tx
			}
			if errs, err := strconv.Atoi(fields[3]); err == nil {
				errors += errs
			}
		}
	}
	return
}

// 生成网络检查命令
func GetNetworkCommands(interfaceName string) map[string]string {
	return map[string]string{
		"ethtool":          fmt.Sprintf("ethtool %s 2>/dev/null || echo 'ethtool not available'", interfaceName),
		"ip_addr":          fmt.Sprintf("ip addr show %s", interfaceName),
		"netstat":          "cat /proc/net/dev",
		"interface_status": fmt.Sprintf("ip link show %s", interfaceName),
	}
}
