# -*- coding: utf-8 -*-
import os
import sys

# 将当前目录和项目根目录加入 Python Path，确保可以从任意路径运行该脚本
script_dir = os.path.dirname(os.path.abspath(__file__))
project_root = os.path.dirname(os.path.dirname(script_dir))
sys.path.append(script_dir)
sys.path.append(project_root)

from device_sdk import NativeClient, CLIClient, DeviceCliError

def demo_native_sdk():
    print("========================================")
    print("   1. Native Python SDK Demo (In-Memory)")
    print("========================================")
    client = NativeClient()

    # 尝试免登录调用
    try:
        print("尝试免登录获取设备列表...")
        client.list_devices()
    except DeviceCliError as e:
        print(f"免登录调用失败 (符合预期): {e}")

    # 执行登录
    print("执行登录 auth (admin/admin123)...")
    token = client.login("admin", "admin123")
    print(f"登录成功，获取 Token: {token}")

    # 1. 列表
    print("所有设备:", client.list_devices())

    # 2. 状态
    print("SN001 状态:", client.status("SN001"))

    # 3. 激活新设备
    print(client.activate("SN004"))
    print("SN004 状态:", client.status("SN004"))

    # 4. 下发命令
    print(client.command("SN001", "reboot"))

    # 5. OTA
    print(client.deploy_ota("v3.0"))
    print("OTA 升级后 SN001 状态:", client.status("SN001"))
    print()


def demo_cli_sdk():
    print("========================================")
    print("   2. CLI Wrapper Python SDK Demo")
    print("========================================")
    
    # 查找本仓库编译出来的可执行程序路径
    cli_exe = os.path.join(project_root, "device-cli.exe")
    if not os.path.exists(cli_exe):
        # 尝试去 dist 目录下找
        cli_exe = os.path.join(project_root, "dist", "device-cli-windows-amd64.exe")

    if not os.path.exists(cli_exe):
        print(f"[警告] 未在项目根目录或 dist 目录下找到编译好的 device-cli 终端程序: {cli_exe}")
        print("请先在根目录下运行 build.bat 生成二进制文件后，再测试此 CLI SDK！")
        return

    print(f"使用本地编译的 CLI 可执行程序: {cli_exe}")
    client = CLIClient(cli_path=cli_exe)

    try:
        # 尝试免登录
        try:
            print("尝试免登录调用 CLI...")
            client.list_devices()
        except DeviceCliError as e:
            print(f"免登录调用失败 (符合预期): {e}")

        # 执行登录
        print("执行 CLI 登录 auth (admin/admin123)...")
        res = client.login("admin", "admin123")
        print(res)

        # 1. 列表
        print("所有设备 (来自 Go CLI 输出):")
        print(client.list_devices())
        print()

        # 2. 状态
        print("SN001 状态:")
        print(client.status("SN001"))
        print()

        # 3. 激活
        print(client.activate("SN002"))
        print()

        # 4. 下发命令
        print(client.command("SN001", "shutdown"))
        print()

        # 5. OTA
        print(client.deploy_ota("v2.5"))
        print()

    except DeviceCliError as e:
        print(f"执行发生错误: {e}")


if __name__ == "__main__":
    demo_native_sdk()
    demo_cli_sdk()

