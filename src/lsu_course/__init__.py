"""丽水学院正方教务系统自动选课工具。"""

from importlib.metadata import PackageNotFoundError, version

try:
    __version__ = version("lsu-auto-course")
except PackageNotFoundError:  # pragma: no cover - 未安装时直接运行源码
    __version__ = "0.0.0+unknown"

__all__ = ["__version__"]
