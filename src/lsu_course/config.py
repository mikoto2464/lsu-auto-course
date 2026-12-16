"""常量与运行时配置。"""

from __future__ import annotations

import os
import sys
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
    def default(cls) -> DataFiles:
        """打包后的 EXE 把数据放在 EXE 同目录；源码运行时放在当前目录。"""
        if override := os.environ.get("LSU_COURSE_HOME"):
            return cls(Path(override))
        if getattr(sys, "frozen", False):
            return cls(Path(sys.executable).resolve().parent)
        return cls(Path.cwd())
