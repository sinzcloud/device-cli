package monitor

import (
	"github.com/sinzcloud/device-cli/internal/apiclient"
	"github.com/sinzcloud/device-cli/internal/auth"
)

// Stats 获取在线/离线设备统计数据
func Stats(token string) (online int, offline int, err error) {
	if err = auth.ValidateToken(token); err != nil {
		return 0, 0, err
	}

	var resp struct {
		Online  int `json:"online"`
		Offline int `json:"offline"`
	}
	err = apiclient.Get("/monitor/stats", &resp, token)
	if err != nil {
		return 0, 0, err
	}
	return resp.Online, resp.Offline, nil
}


