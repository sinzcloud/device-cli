# -*- coding: utf-8 -*-
import subprocess
import shutil
import sys
import os
import time
import urllib.request
import urllib.error
import json
import base64

class DeviceCliError(Exception):
    """SDK 异常类"""
    pass

class NativeClient:
    """
    原生 Python SDK 客户端 (HTTP API 版)
    直接调用 device-api 服务来实现与 Go SDK 相同的业务逻辑，无需依赖 Go 二进制编译。
    """
    def __init__(self, token=None):
        self.base_url = os.environ.get("DEVICE_API_URL", "http://localhost:8080").rstrip("/")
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
        parts = self.token.split(".")
        if len(parts) != 3:
            if self.token.startswith("token_"):
                return
            raise DeviceCliError("unauthorized: invalid token format")
        
        try:
            payload_b64 = parts[1]
            padding = '=' * (4 - len(payload_b64) % 4)
            payload_bytes = base64.urlsafe_b64decode(payload_b64 + padding)
            claims = json.loads(payload_bytes.decode('utf-8'))
        except Exception:
            raise DeviceCliError("unauthorized: invalid token format")
        
        exp = claims.get("exp")
        if exp and time.time() > exp:
            raise DeviceCliError("unauthorized: token expired")

    def _request(self, method: str, path: str, body=None):
        url = f"{self.base_url}/{path.lstrip('/')}"
        headers = {}
        if self.token:
            headers["Authorization"] = f"Bearer {self.token}"
        
        data = None
        if body is not None:
            data = json.dumps(body).encode("utf-8")
            headers["Content-Type"] = "application/json"
            
        req = urllib.request.Request(url, data=data, headers=headers, method=method)
        try:
            with urllib.request.urlopen(req) as resp:
                resp_bytes = resp.read()
                if resp_bytes:
                    return json.loads(resp_bytes.decode("utf-8"))
                return None
        except urllib.error.HTTPError as e:
            try:
                err_data = json.loads(e.read().decode("utf-8"))
                err_msg = err_data.get("error", str(e))
            except Exception:
                err_msg = str(e)
            raise DeviceCliError(err_msg)
        except Exception as e:
            raise DeviceCliError(f"HTTP request failed: {e}")

    def login(self, username, password) -> str:
        """进行登录授权，获取 Token 并自动保存到统一存储体系中"""
        res = self._request("POST", "/login", {"username": username, "password": password})
        self.token = res.get("token")
        self._save_token(self.token)
        return self.token

    def list_devices(self):
        """获取所有设备"""
        self._validate_token()
        return self._request("GET", "/device/list")

    def activate(self, sn: str) -> str:
        """激活指定设备"""
        self._validate_token()
        res = self._request("POST", "/device/activate", {"sn": sn})
        return res.get("result")

    def status(self, sn: str):
        """查询设备状态"""
        self._validate_token()
        try:
            return self._request("GET", f"/device/status/{sn}")
        except DeviceCliError as e:
            if "device not found" in str(e):
                return None
            raise

    def command(self, sn: str, cmd: str) -> str:
        """下发命令给设备"""
        self._validate_token()
        res = self._request("POST", "/device/command", {"sn": sn, "cmd": cmd})
        return res.get("result")

    def deploy_ota(self, version: str) -> str:
        """全局 OTA 升级"""
        self._validate_token()
        res = self._request("POST", "/ota/deploy", {"version": version})
        return res.get("result")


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
