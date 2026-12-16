"""命令行入口。"""

from __future__ import annotations

import argparse
import asyncio
import contextlib
import sys
from pathlib import Path

from lsu_course import __version__, ui
from lsu_course.app import run
from lsu_course.config import DataFiles, SubmitSettings


def _non_negative(value: str) -> float:
    number = float(value)
    if number < 0:
        raise argparse.ArgumentTypeError("不能为负数")
    return number


def parse_args(argv: list[str] | None = None) -> argparse.Namespace:
    defaults = SubmitSettings()
    parser = argparse.ArgumentParser(prog="lsu-course", description="丽水学院正方教务系统自动选课")
    parser.add_argument("-V", "--version", action="version", version=f"%(prog)s {__version__}")
    data = parser.add_mutually_exclusive_group()
    data.add_argument("--data-dir", type=Path, help="账号与清单的保存目录")
    data.add_argument("--portable", action="store_true", help="便携模式：数据保存在程序所在目录")
    parser.add_argument(
        "--stagger", type=_non_negative, default=defaults.stagger, help=f"各门课首发间隔秒数（默认 {defaults.stagger}）"
    )
    parser.add_argument(
        "--retry-delay",
        type=_non_negative,
        default=defaults.retry_delay,
        help=f"同一门课重试间隔秒数（默认 {defaults.retry_delay}）",
    )
    return parser.parse_args(argv)


def _pause_if_double_clicked() -> None:
    """Windows 双击 EXE 时窗口会在退出后立即关闭，留一个回车让用户看清结果。

    macOS / Linux 的终端在程序退出后不会自动关闭，无需暂停。
    """
    if sys.platform == "win32" and getattr(sys, "frozen", False) and sys.stdin and sys.stdin.isatty():
        with contextlib.suppress(KeyboardInterrupt, EOFError):
            input("按回车关闭窗口。")


def main(argv: list[str] | None = None) -> int:
    args = parse_args(argv)
    files = DataFiles(args.data_dir.expanduser()) if args.data_dir else DataFiles.default(portable=args.portable)
    settings = SubmitSettings(stagger=args.stagger, retry_delay=args.retry_delay)

    try:
        status = asyncio.run(run(files, settings))
    except (KeyboardInterrupt, EOFError):
        ui.console.print("\n[dim]已退出。[/]")
        status = 130
    except Exception as exc:  # noqa: BLE001 - 顶层兜底，给出可读信息而不是堆栈
        ui.error(f"{type(exc).__name__}: {exc}")
        status = 1
    _pause_if_double_clicked()
    return status


if __name__ == "__main__":
    raise SystemExit(main())
