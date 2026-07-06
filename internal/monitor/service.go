package monitor

import (
	"github.com/sinzcloud/device-cli/internal/auth"
	"github.com/sinzcloud/device-cli/internal/store"
)

// 设备统计
func Stats(token string) (online int, offline int, err error) {
	if err = auth.ValidateToken(token); err != nil {
		return 0, 0, err
	}
	for _, v := range store.Devices {
		if v["status"] == "ONLINE" {
			online++
		} else {
			offline++
		}
	}
	return
}

