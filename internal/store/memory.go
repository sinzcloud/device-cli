package store

// 内存设备库（生产替换DB）
var Devices = map[string]map[string]any{
	"SN001": {"status": "ONLINE", "version": "v1.0"},
	"SN002": {"status": "OFFLINE", "version": "v1.0"},
	"SN003": {"status": "ONLINE", "version": "v1.1"},
}
