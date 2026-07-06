package device

import (
	"github.com/sinzcloud/device-cli/internal/auth"
	"github.com/sinzcloud/device-cli/internal/store"
)

// 设备列表
func List(token string) (map[string]map[string]any, error) {
	if err := auth.ValidateToken(token); err != nil {
		return nil, err
	}
	return store.Devices, nil
}

// 激活设备
func Activate(token string, sn string) (string, error) {
	if err := auth.ValidateToken(token); err != nil {
		return "", err
	}
	if store.Devices[sn] == nil {
		store.Devices[sn] = make(map[string]any)
	}
	store.Devices[sn]["status"] = "ONLINE"
	return "设备激活: " + sn, nil
}

// 状态查询
func Status(token string, sn string) (any, error) {
	if err := auth.ValidateToken(token); err != nil {
		return nil, err
	}
	return store.Devices[sn], nil
}

// 下发命令
func Command(token string, sn, cmd string) (string, error) {
	if err := auth.ValidateToken(token); err != nil {
		return "", err
	}
	return "命令[" + cmd + "]已发送到设备 " + sn, nil
}

