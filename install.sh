#!/bin/bash
set -e

# ==============================================================================
# 配置参数 (根据您的实际发布地址进行修改)
# ==============================================================================
# 默认使用的是 GitHub Releases 的下载格式，您可以换成您自己的 OSS/私有服务器地址
DOWNLOAD_BASE_URL="https://github.com/your-username/device-cli/releases/latest/download"
BINARY_NAME="device-cli"
INSTALL_DIR="/usr/local/bin"
TEMP_DIR="/tmp"

# ==============================================================================
# 平台与架构检测
# ==============================================================================
OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"

# 标准化系统类型
if [ "$OS" = "darwin" ]; then
    OS="darwin"
elif [ "$OS" = "linux" ]; then
    OS="linux"
else
    echo "[错误] 不支持的操作系统: $OS"
    exit 1
fi

# 标准化 CPU 架构
case "$ARCH" in
    x86_64|amd64)
        ARCH="amd64"
        ;;
    arm64|aarch64)
        ARCH="arm64"
        ;;
    *)
        echo "[错误] 不支持的架构: $ARCH"
        exit 1
        ;;
esac

# ==============================================================================
# 开始下载与安装
# ==============================================================================
# 拼接出的文件名形如: device-cli-linux-amd64
REMOTE_FILE="${BINARY_NAME}-${OS}-${ARCH}"
DOWNLOAD_URL="${DOWNLOAD_BASE_URL}/${REMOTE_FILE}"

echo ">> 正在检测环境... [平台: ${OS} | 架构: ${ARCH}]"
echo ">> 正在从远程地址下载二进制文件..."
echo "   URL: ${DOWNLOAD_URL}"

# 使用 curl 下载 (若无 curl 尝试 wget)
if command -v curl >/dev/null 2>&1; then
    curl -L -o "${TEMP_DIR}/${BINARY_NAME}" "${DOWNLOAD_URL}"
elif command -v wget >/dev/null 2>&1; then
    wget -O "${TEMP_DIR}/${BINARY_NAME}" "${DOWNLOAD_URL}"
else
    echo "[错误] 您的系统未安装 curl 或 wget，请先安装其中之一后再试。"
    exit 1
fi

# 移动到安装目录，重命名并赋予权限
echo ">> 正在安装到 ${INSTALL_DIR}/${BINARY_NAME}..."
# 需要 sudo 权限
if [ -w "${INSTALL_DIR}" ]; then
    mv "${TEMP_DIR}/${BINARY_NAME}" "${INSTALL_DIR}/${BINARY_NAME}"
    chmod +x "${INSTALL_DIR}/${BINARY_NAME}"
else
    echo "提示: 安装到 ${INSTALL_DIR} 需要 root 权限，请输入密码:"
    sudo mv "${TEMP_DIR}/${BINARY_NAME}" "${INSTALL_DIR}/${BINARY_NAME}"
    sudo chmod +x "${INSTALL_DIR}/${BINARY_NAME}"
fi

echo "=============================================================================="
echo "🎉 安装完成！在新的终端中直接运行 '${BINARY_NAME}' 即可。"
echo "=============================================================================="
