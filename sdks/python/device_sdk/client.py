# -*- coding: utf-8 -*-
import subprocess
import shutil
import sys

class DeviceCliError(Exception):
    """SDK 异常类"""
    pass

class NativeClient:
    """
    原生 Python SDK 客户端 (内存模拟版)
    直接在 Python 进程内存中实现与 Go SDK 相同的业务逻辑，无需依赖 Go 二进制编译。
    """
    def __init__(self):
        # 初始模拟数据，与 Go internal/store/memory.go 一致
        self._devices = {
            "SN001": {"status": "ONLINE", "version": "v1.0"},
            "SN002": {"status": "OFFLINE", "version": "v1.0"},
            "SN003": {"status": "ONLINE", "version": "v1.1"},
        }

    def list_devices(self):
        """获取所有设备"""
        return self._devices

    def activate(self, sn: str) -> str:
        """激活指定设备"""
        if sn not in self._devices:
            self._devices[sn] = {}
        self._devices[sn]["status"] = "ONLINE"
        return f"设备激活: {sn}"

    def status(self, sn: str):
        """查询设备状态"""
        return self._devices.get(sn)

    def command(self, sn: str, cmd: str) -> str:
        """下发命令给设备"""
        return f"命令[{cmd}]已发送到设备 {sn}"

    def deploy_ota(self, version: str) -> str:
        """全局 OTA 升级"""
        for sn in self._devices:
            self._devices[sn]["version"] = version
        return f"OTA升级完成 -> {version}"


class CLIClient:
    """
    CLI 包装器 Python SDK 客户端
    通过调用系统编译好的 device-cli 可执行文件来执行命令。
    """
    def __init__(self, cli_path=None):
        if cli_path is None:
            # 自动在环境变量 PATH 中查找
            cli_path = shutil.which("device-cli")
            if not cli_path:
                # 回退到当前目录下的默认文件名
                if sys.platform == "win32":
                    cli_path = "device-cli.exe"
                else:
                    cli_path = "./device-cli"
        self.cli_path = cli_path

    def _run(self, args: list) -> str:
        try:
            result = subprocess.run(
                [self.cli_path] + args,
                capture_output=True,
                text=True,
                encoding="utf-8",
                check=True
            )
            return result.stdout.strip()
        except subprocess.CalledProcessError as e:
            raise DeviceCliError(e.stderr.strip() or e.stdout.strip() or str(e))
        except FileNotFoundError:
            raise DeviceCliError(f"可执行程序 {self.cli_path} 未找到，请确认其是否存在或已加入 PATH 中。")

    def list_devices(self) -> str:
        """获取所有设备列表"""
        return self._run(["device", "list"])

    def activate(self, sn: str) -> str:
        """激活指定设备"""
        return self._run(["device", "activate", sn])

    def status(self, sn: str) -> str:
        """查询设备状态"""
        return self._run(["device", "status", sn])

    def command(self, sn: str, cmd: str) -> str:
        """下发命令给设备"""
        return self._run(["device", "command", sn, cmd])

    def deploy_ota(self, version: str) -> str:
        """全局 OTA 升级"""
        return self._run(["ota", "deploy", version])
