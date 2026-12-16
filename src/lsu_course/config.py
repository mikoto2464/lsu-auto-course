"""常量与运行时配置。"""

from __future__ import annotations

import os
import sys
from collections.abc import Mapping
from dataclasses import dataclass
from pathlib import Path

CAS_BASE = "https://cas.lsu.edu.cn/cas"
PORTAL_URL = "https://my.lsu.edu.cn"
JWGL_HOST = "jwgl.lsu.edu.cn"
JWGL_BASE = f"https://{JWGL_HOST}"
XSXK_BASE = f"{JWGL_BASE}/jwglxt/xsxk"

SELECT_MENU_TEXT = "自主选课"

DEFAULT_HEADERS = {
    "User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:155.0) Gecko/20100101 Firefox/155.0",
    "Accept": "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
    "Accept-Language": "zh-CN,zh;q=0.9,zh-TW;q=0.8,zh-HK;q=0.7,en-US;q=0.6,en;q=0.5",
    "Accept-Encoding": "gzip, deflate, br, zstd",
    "Connection": "keep-alive",
    "Upgrade-Insecure-Requests": "1",
    "Sec-Fetch-Dest": "document",
    "Sec-Fetch-Mode": "navigate",
    "Sec-Fetch-Site": "none",
    "Sec-Fetch-User": "?1",
    "Priority": "u=0, i",
}

REQUEST_TIMEOUT = 20.0


@dataclass(frozen=True, slots=True)
class SubmitSettings:
    """并发提交节奏。"""

    stagger: float = 0.1
    """各门课首次请求之间的错开间隔（秒）。"""
    retry_delay: float = 0.1
    """同一门课两次请求之间的等待（秒）。"""
    max_errors: int = 5
    """同一门课连续网络/解析错误的容忍次数，超过后放弃该门。"""


APP_DIR_NAME = "lsu-auto-course"
DATA_FILE_NAMES = ("data.json", "preload.json")


def program_dir() -> Path:
    """打包后为可执行文件所在目录，源码运行时为当前目录。"""
    if getattr(sys, "frozen", False):
        return Path(sys.executable).resolve().parent
    return Path.cwd()


def user_data_dir(platform: str = sys.platform, env: Mapping[str, str] = os.environ, home: Path | None = None) -> Path:
    """各系统的标准用户配置目录。"""
    home = home or Path.home()
    if platform == "win32":
        base = Path(env["APPDATA"]) if env.get("APPDATA") else home / "AppData" / "Roaming"
    elif platform == "darwin":
        base = home / "Library" / "Application Support"
    else:
        base = Path(env["XDG_CONFIG_HOME"]) if env.get("XDG_CONFIG_HOME") else home / ".config"
    return base / APP_DIR_NAME


@dataclass(frozen=True, slots=True)
class DataFiles:
    """本地数据文件位置。文件名与旧版保持一致，升级后可直接沿用。"""

    root: Path

    @property
    def credentials(self) -> Path:
        return self.root / "data.json"

    @property
    def courses(self) -> Path:
        return self.root / "preload.json"

    @classmethod
    def default(cls, *, portable: bool = False) -> DataFiles:
        """数据目录优先级：

        1. 环境变量 ``LSU_COURSE_HOME``；
        2. 便携模式：指定 ``--portable``，或程序目录下已有数据文件（兼容旧版）；
        3. 系统用户配置目录（Windows ``%APPDATA%``、macOS ``~/Library/Application Support``、
           Linux ``~/.config``）。
        """
        if override := os.environ.get("LSU_COURSE_HOME"):
            return cls(Path(override).expanduser())
        local = program_dir()
        if portable or any((local / name).is_file() for name in DATA_FILE_NAMES):
            return cls(local)
        return cls(user_data_dir())
