package main

import (
	"fmt"
	"os"

	"github.com/sinzcloud/device-cli/sdks/gosdk" // 导入正确的 Go SDK 路径
)

func main() {
	// 1. 初始化 Go SDK 客户端
	client := gosdk.NewClient()
	fmt.Println("=== Go SDK 客户端初始化成功 ===")

	// 尝试在登录前读取设备列表 (如果本地已经有之前登录保存的 token，这步可以成功，否则应该提示未授权)
	fmt.Println("尝试免登录调用 API...")
	_, err := client.List()
	if err != nil {
		fmt.Printf("免登录调用失败 (符合预期): %v\n", err)
	} else {
		fmt.Println("免登录调用成功 (使用了本地已保存的 Token)")
	}

	// 2. 执行登录授权 (统一认证体系)
	fmt.Println("使用 admin/admin123 执行登录授权...")
	token, err := client.Login("admin", "admin123")
	if err != nil {
		fmt.Printf("登录授权失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("登录授权成功，获取 Token: %s\n\n", token)

	// 3. 获取设备列表
	devices, err := client.List()
	if err != nil {
		fmt.Printf("获取设备列表失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("所有设备列表:")
	for sn, info := range devices {
		fmt.Printf("  设备 SN: %s | 状态: %v | 版本: %v\n", sn, info["status"], info["version"])
	}
	fmt.Println()

	// 4. 激活新设备
	snToActivate := "SN002"
	fmt.Printf("开始激活设备 %s...\n", snToActivate)
	resActivate, err := client.Activate(snToActivate)
	if err != nil {
		fmt.Printf("激活设备失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("激活返回结果:", resActivate)

	status, err := client.Status(snToActivate)
	if err != nil {
		fmt.Printf("查询设备状态失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("激活后设备 %s 的状态: %v\n\n", snToActivate, status)

	// 5. 下发命令
	fmt.Println("向设备 SN001 发送重启命令...")
	resCmd, err := client.Command("SN001", "reboot")
	if err != nil {
		fmt.Printf("下发命令失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("命令下发结果:", resCmd)
	fmt.Println()

	// 6. 统计在线/离线设备
	online, offline, err := client.Stats()
	if err != nil {
		fmt.Printf("统计设备失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("设备统计 - 在线: %d, 离线: %d\n\n", online, offline)

	// 7. 全局发布 OTA 升级
	targetVersion := "v2.0"
	fmt.Printf("开始全局发布 OTA 升级到版本 %s...\n", targetVersion)
	resDeploy, err := client.Deploy(targetVersion)
	if err != nil {
		fmt.Printf("OTA 部署失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("OTA 部署结果:", resDeploy)

	updatedDevices, err := client.List()
	if err != nil {
		fmt.Printf("更新后获取设备列表失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("升级后所有设备列表:")
	for sn, info := range updatedDevices {
		fmt.Printf("  设备 SN: %s | 状态: %v | 版本: %v\n", sn, info["status"], info["version"])
	}
}

