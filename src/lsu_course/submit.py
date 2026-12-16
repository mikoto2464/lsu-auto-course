"""并发提交引擎。

每门课一个协程：按 ``stagger`` 错开首发，失败后隔 ``retry_delay`` 重试，直到成功、
被用户中断，或遇到需要全局停止的错误（登录失效、限流）。
"""

from __future__ import annotations

import asyncio
from collections.abc import Sequence
from dataclasses import dataclass
from enum import Enum
from typing import Any, Protocol

from lsu_course.client import RateLimitedError, SessionExpiredError
from lsu_course.config import SubmitSettings
from lsu_course.models import SavedCourse


class Submitter(Protocol):
    async def submit(self, post_data: dict[str, Any]) -> dict[str, Any]: ...


class Status(Enum):
    WAITING = "等待"
    RUNNING = "提交中"
    SUCCESS = "成功"
    FAILED = "放弃"
    STOPPED = "已停止"

    @property
    def finished(self) -> bool:
        return self in (Status.SUCCESS, Status.FAILED, Status.STOPPED)


@dataclass(slots=True)
class TaskState:
    course: SavedCourse
    status: Status = Status.WAITING
    attempts: int = 0
    message: str = ""


def response_message(data: dict[str, Any]) -> str:
    return str(data.get("msg") or data.get("message") or f"flag={data.get('flag')}")


def make_states(courses: Sequence[SavedCourse]) -> list[TaskState]:
    """为每门课建立状态（按表单去重）。界面可在提交过程中实时读取这些对象。"""
    unique: dict[str, SavedCourse] = {}
    for course in courses:
        unique.setdefault(course.key, course)
    return [TaskState(course) for course in unique.values()]


async def submit_all(client: Submitter, states: Sequence[TaskState], settings: SubmitSettings) -> None:
    """并发提交，原地更新 ``states``。被取消（Ctrl+C）时未完成的任务标为已停止。"""
    stop = asyncio.Event()
    stop_reason = ""

    def update(state: TaskState, status: Status, message: str) -> None:
        state.status, state.message = status, message

    async def run(state: TaskState, delay: float) -> None:
        nonlocal stop_reason
        if delay:
            await asyncio.sleep(delay)
        errors = 0
        while not stop.is_set():
            state.attempts += 1
            update(state, Status.RUNNING, state.message)
            try:
                data = await client.submit(state.course.post_data)
            except (SessionExpiredError, RateLimitedError) as exc:
                stop_reason = str(exc)
                stop.set()
                break
            except Exception as exc:  # noqa: BLE001 - 网络层异常类型繁多，统一按可重试处理
                errors += 1
                if errors >= settings.max_errors:
                    update(state, Status.FAILED, f"连续 {errors} 次出错，请到教务系统核对：{exc}")
                    return
                update(state, Status.RUNNING, f"出错，重试中：{exc}")
            else:
                errors = 0
                if str(data.get("flag")) == "1":
                    update(state, Status.SUCCESS, "选课成功")
                    return
                update(state, Status.RUNNING, response_message(data))
            await asyncio.sleep(settings.retry_delay)
        update(state, Status.STOPPED, stop_reason or "已停止")

    try:
        async with asyncio.TaskGroup() as group:
            for index, state in enumerate(states):
                group.create_task(run(state, index * settings.stagger))
    finally:
        for state in states:
            if not state.status.finished:
                state.status = Status.STOPPED
                state.message = state.message or "已中断"
