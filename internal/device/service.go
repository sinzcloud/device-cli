package device

import (
	"fmt"

	"github.com/sinzcloud/device-cli/internal/apiclient"
	"github.com/sinzcloud/device-cli/internal/auth"
)

// List 获取所有设备列表
func List(token string) (map[string]map[string]any, error) {
	if err := auth.ValidateToken(token); err != nil {
		return nil, err
	}

	var res map[string]map[string]any
	err := apiclient.Get("/device/list", &res, token)
	if err != nil {
		return nil, err
	}
	return res, nil
}

// Activate 激活指定 SN 的设备
func Activate(token string, sn string) (string, error) {
	if err := auth.ValidateToken(token); err != nil {
		return "", err
	}

	var resp struct {
		Result string `json:"result"`
	}
	reqBody := map[string]string{
		"sn": sn,
	}
	err := apiclient.Post("/device/activate", reqBody, &resp, token)
	if err != nil {
		return "", err
	}
	return resp.Result, nil
}

// Status 查询指定 SN 设备的状态
func Status(token string, sn string) (any, error) {
	if err := auth.ValidateToken(token); err != nil {
		return nil, err
	}

	var res map[string]any
	err := apiclient.Get(fmt.Sprintf("/device/status/%s", sn), &res, token)
	if err != nil {
		return nil, err
	}
	return res, nil
}

// Command 给指定 SN 设备下发命令
func Command(token string, sn, cmd string) (string, error) {
	if err := auth.ValidateToken(token); err != nil {
		return "", err
	}

	var resp struct {
		Result string `json:"result"`
	}
	reqBody := map[string]string{
		"sn":  sn,
		"cmd": cmd,
	}
	err := apiclient.Post("/device/command", reqBody, &resp, token)
	if err != nil {
		return "", err
	}
	return resp.Result, nil
}


