package device

import "github.com/sinzcloud/device-cli/internal/store"

// 设备列表
func List() map[string]map[string]any {
	return store.Devices
}

// 激活设备
func Activate(sn string) string {
	store.Devices[sn]["status"] = "ONLINE"
	return "设备激活: " + sn
}

// 状态查询
func Status(sn string) any {
	return store.Devices[sn]
}

// 下发命令
func Command(sn, cmd string) string {
	return "命令[" + cmd + "]已发送到设备 " + sn
}
