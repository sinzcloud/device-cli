# ==============================================================================
# 配置参数 (根据您的实际发布地址进行修改)
# ==============================================================================
$DownloadBaseUrl = "https://github.com/your-username/device-cli/releases/latest/download"
$AppName = "device-cli"
$InstallDir = "$env:USERPROFILE\.device-cli"
$ExePath = Join-Path $InstallDir "${AppName}.exe"

# ==============================================================================
# 平台与架构检测
# ==============================================================================
# 绝大多数 Windows 用户为 amd64 (x64)，部分较老系统或虚拟机为 386 (x86)
$Arch = "amd64"
if ($env:PROCESSOR_ARCHITECTURE -eq "x86") {
    $Arch = "386"
}

# 拼接出的文件名形如: device-cli-windows-amd64.exe
$RemoteFile = "${AppName}-windows-${Arch}.exe"
$DownloadUrl = "${DownloadBaseUrl}/${RemoteFile}"

Write-Host ">> 正在检测环境... [平台: windows | 架构: $Arch]"
Write-Host ">> 正在创建本地安装目录: $InstallDir"

# 创建目录
if (!(Test-Path $InstallDir)) {
    New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
}

Write-Host ">> 正在下载二进制文件..."
Write-Host "   URL: $DownloadUrl"

# 执行下载
try {
    # 强制使用 TLS 1.2
    [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
    Invoke-WebRequest -Uri $DownloadUrl -OutFile $ExePath -UseBasicParsing
}
catch {
    Write-Error "[错误] 下载失败，请确认您的网络连接或下载链接是否正确。详情: $_"
    exit
}

# 将路径添加至当前用户的 PATH 环境变量
Write-Host ">> 正在配置环境变量..."
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($UserPath -split ';' -notcontains $InstallDir) {
    [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", "User")
    # 更新当前会话的 PATH 变量，免去当前会话重启
    $env:Path += ";$InstallDir"
    Write-Host ">> 已将 $InstallDir 成功加入当前用户的 Path 环境变量中。"
} else {
    Write-Host ">> $InstallDir 已存在于 Path 环境变量中，无需重复添加。"
}

Write-Host "=============================================================================="
Write-Host "🎉 安装完成！请重新打开终端（CMD 或 PowerShell），直接输入 '$AppName' 即可使用。"
Write-Host "=============================================================================="
