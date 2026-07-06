# IoT DeviceOps CLI v2（企业级结构）

## 🚀 运行

```bash
go mod tidy
go run main.go device list
```

## 📌 命令

### 设备管理
device-cli device list
device-cli device activate SN001
device-cli device status SN001
device-cli device command SN001 reboot

### OTA
device-cli ota deploy v2.0

### 监控
device-cli monitor
```

## 🏗️ 架构

cmd -> internal(service) -> store
pkg -> SDK


## 📦 跨平台构建与打包 (`build.bat`)

项目根目录下的 `build.bat` 支持一键将 Go 程序打包输出至 `dist/` 文件夹下。该脚本支持默认构建（所有平台）以及指定单一平台构建。

### 使用前提
- 本机已安装 Go 环境（需支持 `go build` 并配置在系统环境变量 `PATH` 中）。
- 本项目已运行过 `go mod tidy` 下载依赖。

### 使用方法

#### 1. 默认构建（全部平台）
直接运行 `build.bat`（不加任何参数，或直接在文件管理器中双击运行）：
```cmd
build.bat
```
* **构建产物**：会自动在 `dist/` 目录下生成以下 6 个版本的可执行文件：
  - **Windows**: `device-cli-windows-amd64.exe` (64位), `device-cli-windows-386.exe` (32位)
  - **Linux**: `device-cli-linux-amd64` (64位), `device-cli-linux-arm64` (ARM64 架构)
  - **macOS**: `device-cli-darwin-amd64` (Intel 芯片), `device-cli-darwin-arm64` (M1/M2/M3 芯片)
* **注意**：双击或无参数运行时，编译完成后控制台会保持开启状态（`pause`），方便确认编译结果。

#### 2. 定制平台构建
在终端（Cmd 或 PowerShell）执行时，可以传入指定平台参数，仅编译所需的可执行程序：

* **只编译 Windows (AMD64 & 386)**：
  ```cmd
  build.bat win
  # 或
  build.bat windows
  ```
* **只编译 Linux (AMD64 & ARM64)**：
  ```cmd
  build.bat linux
  ```
* **只编译 macOS/Darwin (AMD64 & ARM64)**：
  ```cmd
  build.bat mac
  # 或
  build.bat darwin
  ```
* **只编译所有平台（非交互模式）**：
  ```cmd
  build.bat all
  ```

* **提示**：传入平台参数编译时，脚本完成后会自动退出不暂停，方便用于 CI/CD 自动化部署脚本中。

### 优化说明
- 脚本中编译命令默认附加了 Go 编译优化参数 `-ldflags="-w -s"`，该参数会去除调试信息和符号表，可将生成的二进制文件体积减小 30%~50%，更方便跨平台传输和分发。


## 🚀 一键安装指南（缩短为干净的 `device-cli` 命令）

为了让用户能直接在终端中运行干净的 `device-cli` 命令（不带平台和架构后缀），我们提供了自动安装脚本。

> [!IMPORTANT]
> **发布前准备**：
> 在实际部署前，请先将 [install.sh](file:///c:/Users/Administrator/Downloads/device-cli-v2-full/install.sh) 和 [install.ps1](file:///c:/Users/Administrator/Downloads/device-cli-v2-full/install.ps1) 顶部的 `DOWNLOAD_BASE_URL` 变量值修改为您的实际二进制文件托管地址（如 GitHub Release 的下载地址，或您的阿里云/腾讯云 OSS 等对象存储服务地址）。

### 1. macOS / Linux 用户
在终端运行以下命令进行一键下载、重命名并安装到 `/usr/local/bin`：
```bash
curl -fsSL https://your-server.com/install.sh | bash
```

### 2. Windows 用户
在 PowerShell 终端运行以下命令进行一键下载、创建安装目录并自动配好环境变量 `PATH`：
```powershell
irm https://your-server.com/install.ps1 | iex
```
*(注：`irm` 是 `Invoke-RestMethod` 的简写，`iex` 是 `Invoke-Expression` 的简写)*


### 3. 本地离线安装（无需联网，从本地 `dist` 目录进行安装）

如果您已经通过 `build.bat` 在本地编译生成了 `dist` 目录下的可执行文件，或者向用户提供了包含编译产物和安装脚本的压缩包，可以直接使用本地安装脚本。

* **macOS / Linux 用户**：
  在项目根目录下执行：
  ```bash
  chmod +x install_local.sh
  ./install_local.sh
  ```
  *(这会自动根据您的系统类型和架构，从本地 `dist` 文件夹中复制对应的文件，重命名为干净的 `device-cli` 并安装到 `/usr/local/bin`)*

* **Windows 用户**：
  在 PowerShell 终端以管理员身份在项目根目录下执行：
  ```powershell
  ./install_local.ps1
  ```
  *(这会自动读取本地 `dist` 目录中匹配您电脑架构的 `.exe`，将其复制并重命名到 `~/.device-cli/device-cli.exe`，并为您配置好系统环境变量 `PATH`)*


## 🔌 SDK 使用指南 (Go + Python 双 SDK)

本项目提供了 Go 语言和 Python 语言的双版本 SDK，以供外部程序以代码形式调用设备管理及 OTA 部署能力。

### 1. Go SDK
Go SDK 位于 [sdk/gosdk/](file:///c:/Users/Administrator/Downloads/device-cli-v2-full/sdk/gosdk/)。它是进程内 SDK，可以直接导入项目的内部服务逻辑：

```go
package main

import (
	"fmt"
	"device-cli/sdk/gosdk" // 导入全新的 Go SDK 包
)

func main() {
	// 创建 SDK 客户端
	client := gosdk.NewClient()

	// 1. 激活设备
	res1 := client.Activate("SN001")
	fmt.Println(res1) // 输出: 设备激活: SN001

	// 2. 部署 OTA 升级
	res2 := client.Deploy("v3.0")
	fmt.Println(res2) // 输出: OTA升级完成 -> v3.0
}
```
完整的 Go SDK 演示可参见并直接运行 [sdk/gosdk/example/main.go](file:///c:/Users/Administrator/Downloads/device-cli-v2-full/sdk/gosdk/example/main.go)。

---

### 2. Python SDK
Python SDK 位于 [sdk/pythonsdk/](file:///c:/Users/Administrator/Downloads/device-cli-v2-full/sdk/pythonsdk/) 目录。为了满足不同开发场景的需求，它支持两种工作模式：

1. **`NativeClient`（进程内内存模拟版）**：
   * 纯 Python 编写，直接在 Python 进程内完成所有业务状态的处理。
   * 无需编译 Go 二进制即可直接运行，非常适合 Python 环境下对控制流程进行开发和单元测试。
2. **`CLIClient`（CLI 终端包装版）**：
   * 通过 `subprocess` 去调用本仓库编译出来的 `device-cli` 终端工具。
   * 状态和终端输入完全共享同步，适合在生产环境下与 CLI 配合使用。

#### 示例代码：
```python
from sdk.pythonsdk import NativeClient, CLIClient

# 使用模式 A: 原生模拟 SDK
client_native = NativeClient()
print(client_native.activate("SN001"))       # 设备激活: SN001
print(client_native.deploy_ota("v3.0"))     # OTA升级完成 -> v3.0

# 使用模式 B: CLI 命令行包装 SDK
# （参数中可指定编译出来的 device-cli 可执行文件路径，若不指定会自动在系统 PATH 中搜寻）
client_cli = CLIClient(cli_path="./dist/device-cli-windows-amd64.exe")
print(client_cli.activate("SN001"))
print(client_cli.deploy_ota("v3.0"))
```
完整的 Python SDK 演示可参见并直接运行 [sdk/pythonsdk/example.py](file:///c:/Users/Administrator/Downloads/device-cli-v2-full/sdk/pythonsdk/example.py)。
