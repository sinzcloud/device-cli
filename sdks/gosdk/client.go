package gosdk

import (
	device "github.com/sinzcloud/device-cli/internal/device"
	monitor "github.com/sinzcloud/device-cli/internal/monitor"
	ota "github.com/sinzcloud/device-cli/internal/ota"
)

type Client struct{}

func NewClient() *Client {
	return &Client{}
}

// List 获取所有设备列表
func (c *Client) List() map[string]map[string]any {
	return device.List()
}

// Activate 激活指定 SN 的设备
func (c *Client) Activate(sn string) string {
	return device.Activate(sn)
}

// Status 查询指定 SN 设备的状态
func (c *Client) Status(sn string) any {
	return device.Status(sn)
}

// Command 给指定 SN 设备下发命令
func (c *Client) Command(sn string, cmd string) string {
	return device.Command(sn, cmd)
}

// Deploy 全局发布 OTA 升级
func (c *Client) Deploy(v string) string {
	return ota.Deploy(v)
}

// Stats 获取在线/离线设备统计数据
func (c *Client) Stats() (online int, offline int) {
	return monitor.Stats()
}
