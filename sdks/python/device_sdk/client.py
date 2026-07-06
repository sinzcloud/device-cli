# -*- coding: utf-8 -*-
import subprocess
import shutil
import sys
import os
import time

class DeviceCliError(Exception):
    """SDK 异常类"""
    pass

class NativeClient:
    """
    原生 Python SDK 客户端 (内存模拟版)
    直接在 Python 进程内存中实现与 Go SDK 相同的业务逻辑，无需依赖 Go 二进制编译。
    """
    def __init__(self, token=None):
        # 初始模拟数据，与 Go internal/store/memory.go 一致
        self._devices = {
            "SN001": {"status": "ONLINE", "version": "v1.0"},
            "SN002": {"status": "OFFLINE", "version": "v1.0"},
            "SN003": {"status": "ONLINE", "version": "v1.1"},
        }
        if token is None:
            token = self._read_saved_token()
        self.token = token

    def _read_saved_token(self) -> str:
        home = os.path.expanduser("~")
        token_path = os.path.join(home, ".device-cli", "token")
        if os.path.exists(token_path):
            try:
                with open(token_path, "r", encoding="utf-8") as f:
                    return f.read().strip()
            except Exception:
                pass
        return ""

    def _save_token(self, token: str) -> None:
        home = os.path.expanduser("~")
        token_dir = os.path.join(home, ".device-cli")
        token_path = os.path.join(token_dir, "token")
        try:
            os.makedirs(token_dir, exist_ok=True)
            with open(token_path, "w", encoding="utf-8") as f:
                f.write(token)
        except Exception:
            pass

    def _validate_token(self) -> None:
        if not self.token:
            raise DeviceCliError("unauthorized: missing token")
        parts = self.token.split("_")
        if len(parts) != 3 or parts[0] != "token":
            raise DeviceCliError("unauthorized: invalid token format")
        username = parts[1]
        timestamp_str = parts[2]
        try:
            timestamp = int(timestamp_str)
        except ValueError:
            raise DeviceCliError("unauthorized: invalid token timestamp")
        
        # 2 小时过期
        if time.time() - timestamp > 7200:
            raise DeviceCliError("unauthorized: token expired")
        
        if username != "admin":
            raise DeviceCliError("unauthorized: invalid user")

    def login(self, username, password) -> str:
        """进行登录授权，获取 Token 并自动保存到统一存储体系中"""
        if username == "admin" and password == "admin123":
            self.token = f"token_admin_{int(time.time())}"
            self._save_token(self.token)
            return self.token
        else:
            raise DeviceCliError("unauthorized: invalid username or password")

    def list_devices(self):
        """获取所有设备"""
        self._validate_token()
        return self._devices

    def activate(self, sn: str) -> str:
        """激活指定设备"""
        self._validate_token()
        if sn not in self._devices:
            self._devices[sn] = {}
        self._devices[sn]["status"] = "ONLINE"
        return f"设备激活: {sn}"

    def status(self, sn: str):
        """查询设备状态"""
        self._validate_token()
        return self._devices.get(sn)

    def command(self, sn: str, cmd: str) -> str:
        """下发命令给设备"""
        self._validate_token()
        return f"命令[{cmd}]已发送到设备 {sn}"

    def deploy_ota(self, version: str) -> str:
        """全局 OTA 升级"""
        self._validate_token()
        for sn in self._devices:
            self._devices[sn]["version"] = version
        return f"OTA升级完成 -> {version}"


class CLIClient:
    """
    CLI 包装器 Python SDK 客户端
    通过调用系统编译好的 device-cli 可执行文件来执行命令。
    """
    def __init__(self, cli_path=None, token=None):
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
        self.token = token

    def _run(self, args: list) -> str:
        cmd_args = []
        if self.token:
            cmd_args += ["-t", self.token]
        cmd_args += args

        try:
            result = subprocess.run(
                [self.cli_path] + cmd_args,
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

    def login(self, username, password) -> str:
        """运行 CLI 的 login 命令获取并保存 Token，同时更新本地实例的 token"""
        out = self._run(["login", "-u", username, "-p", password])
        # 从本地的 ~/.device-cli/token 读取最新保存的 token
        home = os.path.expanduser("~")
        token_path = os.path.join(home, ".device-cli", "token")
        if os.path.exists(token_path):
            try:
                with open(token_path, "r", encoding="utf-8") as f:
                    self.token = f.read().strip()
            except Exception:
                pass
        return out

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
