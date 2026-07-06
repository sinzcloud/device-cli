package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
)

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "检查并自动更新 CLI 工具至最新版本",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("当前版本: %s\n", Version)
		fmt.Println("正在检查最新版本...")

		// GitHub Releases API 地址 (您可以替换为您的实际 GitHub 仓库用户名/项目名)
		repo := "your-username/device-cli"
		url := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", repo)

		// 允许通过环境变量修改更新源，方便开发和私有部署测试
		if customURL := os.Getenv("DEVICE_CLI_UPDATE_URL"); customURL != "" {
			url = customURL
		}

		resp, err := http.Get(url)
		if err != nil {
			fmt.Printf("检查更新失败: %v\n", err)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			fmt.Printf("检查更新失败，状态码: %d (可能是未发布或仓库不存在)\n", resp.StatusCode)
			return
		}

		var release struct {
			TagName string `json:"tag_name"`
			Assets  []struct {
				Name        string `json:"name"`
				DownloadURL string `json:"browser_download_url"`
			} `json:"assets"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
			fmt.Printf("解析版本信息失败: %v\n", err)
			return
		}

		latestVersion := strings.TrimSpace(release.TagName)
		if latestVersion == "" {
			fmt.Println("未找到有效的最新版本")
			return
		}

		fmt.Printf("最新版本: %s\n", latestVersion)
		if latestVersion == Version {
			fmt.Println("已是最新版本，无需更新。")
			return
		}

		// 匹配当前平台/架构的包
		// 格式形如: device-cli-windows-amd64.exe 或 device-cli-linux-amd64
		ext := ""
		if runtime.GOOS == "windows" {
			ext = ".exe"
		}
		targetAssetName := fmt.Sprintf("device-cli-%s-%s%s", runtime.GOOS, runtime.GOARCH, ext)

		var downloadURL string
		for _, asset := range release.Assets {
			if asset.Name == targetAssetName {
				downloadURL = asset.DownloadURL
				break
			}
		}

		if downloadURL == "" {
			fmt.Printf("未在最新版本中找到匹配当前系统 (%s/%s) 的构建包 (%s)\n", runtime.GOOS, runtime.GOARCH, targetAssetName)
			return
		}

		fmt.Printf("发现新版本，正在下载 %s...\n", targetAssetName)

		exePath, err := os.Executable()
		if err != nil {
			fmt.Printf("获取当前程序路径失败: %v\n", err)
			return
		}

		// 下载新二进制至临时文件
		tempFile := exePath + ".tmp"
		out, err := os.Create(tempFile)
		if err != nil {
			fmt.Printf("创建临时文件失败: %v\n", err)
			return
		}
		defer func() {
			out.Close()
			_ = os.Remove(tempFile) // 清理临时文件
		}()

		// 执行下载
		downloadResp, err := http.Get(downloadURL)
		if err != nil {
			fmt.Printf("下载更新包失败: %v\n", err)
			return
		}
		defer downloadResp.Body.Close()

		if downloadResp.StatusCode != http.StatusOK {
			fmt.Printf("下载更新包失败，状态码: %d\n", downloadResp.StatusCode)
			return
		}

		_, err = io.Copy(out, downloadResp.Body)
		if err != nil {
			fmt.Printf("保存更新包失败: %v\n", err)
			return
		}
		out.Close() // 提前关闭，以便后续重命名

		// 应用更新
		oldExe := exePath + ".old"
		_ = os.Remove(oldExe) // 移除旧的 .old 备份（如果有）

		// Windows 重命名技巧：先重命名正在运行的原程序，再把新程序放入原位，规避正在运行文件锁定报错
		err = os.Rename(exePath, oldExe)
		if err != nil {
			fmt.Printf("备份旧版本失败: %v\n", err)
			return
		}

		err = os.Rename(tempFile, exePath)
		if err != nil {
			fmt.Printf("更新失败 (正在尝试恢复旧版本): %v\n", err)
			_ = os.Rename(oldExe, exePath) // 恢复
			return
		}

		// Linux / macOS 赋予执行权限
		if runtime.GOOS != "windows" {
			_ = os.Chmod(exePath, 0755)
		}

		fmt.Println("🎉 更新成功！")
	},
}

func init() {
	rootCmd.AddCommand(updateCmd)
}
