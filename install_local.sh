#!/bin/bash
set -e

# ==============================================================================
# 本地打包安装脚本 (从本地 dist 文件夹安装)
# ==============================================================================
BINARY_NAME="device-cli"
INSTALL_DIR="/usr/local/bin"

# 获取脚本所在目录
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
SOURCE_DIST_DIR="${SCRIPT_DIR}/dist"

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

# 本地源文件名，形如: dist/device-cli-linux-amd64
LOCAL_FILE="${BINARY_NAME}-${OS}-${ARCH}"
SOURCE_FILE_PATH="${SOURCE_DIST_DIR}/${LOCAL_FILE}"

echo ">> 正在检测环境... [平台: ${OS} | 架构: ${ARCH}]"
echo ">> 检测本地源文件: ${SOURCE_FILE_PATH}"

if [ ! -f "${SOURCE_FILE_PATH}" ]; then
    echo "[错误] 未在本地 dist 目录下找到编译好的文件: ${SOURCE_FILE_PATH}"
    echo "       请先运行 build.bat 生成打包文件！"
    exit 1
fi

# 移动到安装目录，重命名并赋予权限
echo ">> 正在安装到 ${INSTALL_DIR}/${BINARY_NAME}..."
if [ -w "${INSTALL_DIR}" ]; then
    cp "${SOURCE_FILE_PATH}" "${INSTALL_DIR}/${BINARY_NAME}"
    chmod +x "${INSTALL_DIR}/${BINARY_NAME}"
else
    echo "提示: 安装到 ${INSTALL_DIR} 需要 root 权限，请输入密码:"
    sudo cp "${SOURCE_FILE_PATH}" "${INSTALL_DIR}/${BINARY_NAME}"
    sudo chmod +x "${INSTALL_DIR}/${BINARY_NAME}"
fi

echo "=============================================================================="
echo "🎉 本地安装完成！在新的终端中直接运行 '${BINARY_NAME}' 即可。"
echo "=============================================================================="
