package gosdk

import (
	"github.com/sinzcloud/device-cli/internal/auth"
	device "github.com/sinzcloud/device-cli/internal/device"
	monitor "github.com/sinzcloud/device-cli/internal/monitor"
	ota "github.com/sinzcloud/device-cli/internal/ota"
)

type Client struct {
	token string
}

// NewClient 创建 Go SDK 客户端，可接收一个可选 Token，若未传入则尝试从统一路径读取已保存的登录 Token
func NewClient(token ...string) *Client {
	var t string
	if len(token) > 0 {
		t = token[0]
	} else {
		t, _ = auth.ReadSavedToken()
	}
	return &Client{token: t}
}

// Login 进行登录授权，获取 Token 并自动保存到统一存储体系中
func (c *Client) Login(username, password string) (string, error) {
	t, err := auth.Login(username, password)
	if err != nil {
		return "", err
	}
	c.token = t
	_ = auth.SaveToken(t)
	return t, nil
}

// List 获取所有设备列表
func (c *Client) List() (map[string]map[string]any, error) {
	return device.List(c.token)
}

// Activate 激活指定 SN 的设备
func (c *Client) Activate(sn string) (string, error) {
	return device.Activate(c.token, sn)
}

// Status 查询指定 SN 设备的状态
func (c *Client) Status(sn string) (any, error) {
	return device.Status(c.token, sn)
}

// Command 给指定 SN 设备下发命令
func (c *Client) Command(sn string, cmd string) (string, error) {
	return device.Command(c.token, sn, cmd)
}

// Deploy 全局发布 OTA 升级
func (c *Client) Deploy(v string) (string, error) {
	return ota.Deploy(c.token, v)
}

// Stats 获取在线/离线设备统计数据
func (c *Client) Stats() (online int, offline int, err error) {
	return monitor.Stats(c.token)
}

