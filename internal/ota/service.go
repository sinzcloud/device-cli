package ota

import (
	"github.com/sinzcloud/device-cli/internal/apiclient"
	"github.com/sinzcloud/device-cli/internal/auth"
)

// Deploy 全局发布 OTA 升级
func Deploy(token string, version string) (string, error) {
	if err := auth.ValidateToken(token); err != nil {
		return "", err
	}

	var resp struct {
		Result string `json:"result"`
	}
	reqBody := map[string]string{
		"version": version,
	}
	err := apiclient.Post("/ota/deploy", reqBody, &resp, token)
	if err != nil {
		return "", err
	}
	return resp.Result, nil
}


