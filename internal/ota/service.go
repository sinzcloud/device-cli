package ota

import "github.com/sinzcloud/device-cli/internal/store"

// OTA升级
func Deploy(version string) string {
	for k := range store.Devices {
		store.Devices[k]["version"] = version
	}
	return "OTA升级完成 -> " + version
}
