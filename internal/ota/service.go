package ota

import (
	"github.com/sinzcloud/device-cli/internal/auth"
	"github.com/sinzcloud/device-cli/internal/store"
)

// OTA升级
func Deploy(token string, version string) (string, error) {
	if err := auth.ValidateToken(token); err != nil {
		return "", err
	}
	for k := range store.Devices {
		store.Devices[k]["version"] = version
	}
	return "OTA升级完成 -> " + version, nil
}

