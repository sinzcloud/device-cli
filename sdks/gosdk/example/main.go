package main

import (
	"fmt"
	"github.com/sinzcloud/device-cli/sdks/gosdk" // 导入正确的 Go SDK 路径
)

func main() {
	// 1. 初始化 Go SDK 客户端
	client := gosdk.NewClient()
	fmt.Println("=== Go SDK 客户端初始化成功 ===")

	// 2. 获取设备列表
	devices := client.List()
	fmt.Println("所有设备列表:")
	for sn, info := range devices {
		fmt.Printf("  设备 SN: %s | 状态: %v | 版本: %v\n", sn, info["status"], info["version"])
	}
	fmt.Println()

	// 3. 激活新设备
	snToActivate := "SN002"
	fmt.Printf("开始激活设备 %s...\n", snToActivate)
	resActivate := client.Activate(snToActivate)
	fmt.Println("激活返回结果:", resActivate)
	fmt.Printf("激活后设备 %s 的状态: %v\n\n", snToActivate, client.Status(snToActivate))

	// 4. 下发命令
	fmt.Println("向设备 SN001 发送重启命令...")
	resCmd := client.Command("SN001", "reboot")
	fmt.Println("命令下发结果:", resCmd)
	fmt.Println()

	// 5. 统计在线/离线设备
	online, offline := client.Stats()
	fmt.Printf("设备统计 - 在线: %d, 离线: %d\n\n", online, offline)

	// 6. 全局发布 OTA 升级
	targetVersion := "v2.0"
	fmt.Printf("开始全局发布 OTA 升级到版本 %s...\n", targetVersion)
	resDeploy := client.Deploy(targetVersion)
	fmt.Println("OTA 部署结果:", resDeploy)
	fmt.Println("升级后所有设备列表:")
	for sn, info := range client.List() {
		fmt.Printf("  设备 SN: %s | 状态: %v | 版本: %v\n", sn, info["status"], info["version"])
	}
}
