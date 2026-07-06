package monitor

import "github.com/sinzcloud/device-cli/internal/store"

// 设备统计
func Stats() (online int, offline int) {
	for _, v := range store.Devices {
		if v["status"] == "ONLINE" {
			online++
		} else {
			offline++
		}
	}
	return
}
