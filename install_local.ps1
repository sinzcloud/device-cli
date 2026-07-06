# ==============================================================================
# 本地打包安装脚本 (从本地 dist 文件夹安装)
# ==============================================================================
$AppName = "device-cli"
$InstallDir = "$env:USERPROFILE\.device-cli"
$ExePath = Join-Path $InstallDir "${AppName}.exe"

# 获取脚本所在目录下的 dist 文件夹
$ScriptDir = if ($PSScriptRoot) { $PSScriptRoot } else { Get-Location }
$SourceDistDir = Join-Path $ScriptDir "dist"

# ==============================================================================
# 平台与架构检测
# ==============================================================================
$Arch = "amd64"
if ($env:PROCESSOR_ARCHITECTURE -eq "x86") {
    $Arch = "386"
}

# 匹配本地文件名，形如: dist/device-cli-windows-amd64.exe
$LocalFileName = "${AppName}-windows-${Arch}.exe"
$SourceFilePath = Join-Path $SourceDistDir $LocalFileName

Write-Host ">> 正在检测环境... [平台: windows | 架构: $Arch]"
Write-Host ">> 检测本地源文件: $SourceFilePath"

if (!(Test-Path $SourceFilePath)) {
    Write-Error "[错误] 未在本地 dist 目录下找到编译好的文件: $SourceFilePath`n请先运行 build.bat 生成打包文件！"
    exit
}

# 创建安装目录
if (!(Test-Path $InstallDir)) {
    New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
    Write-Host ">> 正在创建本地安装目录: $InstallDir"
}

# 执行复制并重命名
try {
    Copy-Item -Path $SourceFilePath -Destination $ExePath -Force
    Write-Host ">> 已成功将 $LocalFileName 复制并重命名为 $ExePath"
}
catch {
    Write-Error "[错误] 复制文件失败。详情: $_"
    exit
}

# 将路径添加至当前用户的 PATH 环境变量
Write-Host ">> 正在配置环境变量..."
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($UserPath -split ';' -notcontains $InstallDir) {
    [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", "User")
    $env:Path += ";$InstallDir"
    Write-Host ">> 已将 $InstallDir 成功加入当前用户的 Path 环境变量中。"
} else {
    Write-Host ">> $InstallDir 已存在于 Path 环境变量中，无需重复添加。"
}

Write-Host "=============================================================================="
Write-Host "🎉 本地安装完成！请重新打开终端，直接输入 '$AppName' 即可使用。"
Write-Host "=============================================================================="
