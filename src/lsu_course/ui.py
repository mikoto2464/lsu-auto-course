"""终端界面（基于 rich）。"""

from __future__ import annotations

from collections.abc import Callable, Sequence
from typing import Any

from rich import box
from rich.console import Console, Group
from rich.panel import Panel
from rich.prompt import Confirm, Prompt
from rich.table import Table
from rich.text import Text

from lsu_course import __version__
from lsu_course.models import ClassOption, CourseSummary, SavedCourse, Tab, clean_text, format_teachers
from lsu_course.submit import Status, TaskState

console = Console(highlight=False)

_STATUS_STYLE = {
    Status.WAITING: "dim",
    Status.RUNNING: "yellow",
    Status.SUCCESS: "bold green",
    Status.FAILED: "bold red",
    Status.STOPPED: "magenta",
}


def banner() -> None:
    title = Text.assemble(("丽水学院自动选课", "bold cyan"), ("  v" + __version__, "dim"))
    console.print(Panel(title, subtitle="Ctrl+C 随时退出", box=box.ROUNDED, expand=False))


def step(index: int, total: int, text: str) -> None:
    console.rule(f"[bold cyan][{index}/{total}][/] {text}", align="left", style="cyan")


def info(text: str) -> None:
    console.print(f"[cyan]›[/] {text}")


def success(text: str) -> None:
    console.print(f"[green]✓[/] {text}")


def warn(text: str) -> None:
    console.print(f"[yellow]![/] {text}")


def error(text: str) -> None:
    console.print(f"[bold red]✗[/] {text}")


def ask(prompt: str, default: str | None = None, *, password: bool = False) -> str:
    if default is None:
        return Prompt.ask(prompt, console=console, password=password).strip()
    return Prompt.ask(prompt, console=console, default=default, show_default=bool(default), password=password).strip()


def ask_seconds(prompt: str, default: float) -> float:
    """输入非负秒数，回车使用默认值。"""
    while True:
        raw = ask(f"{prompt} [dim](秒)[/]", default=f"{default:g}")
        try:
            value = float(raw)
        except ValueError:
            value = -1.0
        if value >= 0:
            return value
        warn("请输入不小于 0 的数字，例如 0.1")


def confirm(prompt: str, default: bool = True) -> bool:
    return Confirm.ask(prompt, console=console, default=default)


def choose_index(prompt: str, count: int, *, allow_back: bool = True) -> int | None:
    """让用户输入 1..count 的序号；回车（允许返回时）返回 ``None``。"""
    hint = "回车返回" if allow_back else ""
    while True:
        raw = ask(f"{prompt} [dim](1-{count}{'，' + hint if hint else ''})[/]", default="")
        if not raw and allow_back:
            return None
        if raw.isdigit() and 1 <= int(raw) <= count:
            return int(raw) - 1
        warn("序号无效，请重新输入")


def _table(title: str | None = None) -> Table:
    return Table(title=title, box=box.SIMPLE_HEAVY, header_style="bold", title_justify="left", pad_edge=False)


def course_list(courses: Sequence[SavedCourse], *, title: str = "预选清单") -> None:
    if not courses:
        console.print(Panel("清单为空，先添加课程吧", title=title, border_style="dim", expand=False))
        return
    table = _table(f"{title}（{len(courses)} 门）")
    table.show_lines = True
    table.add_column("#", justify="right", style="dim")
    table.add_column("课程号", style="cyan", no_wrap=True)
    table.add_column("教学班")
    table.add_column("教师")
    table.add_column("时间")
    table.add_column("地点")
    table.add_column("学分", justify="right")
    table.add_column("轮次", justify="center")
    for i, c in enumerate(courses, 1):
        teacher, time, location = format_teachers(c.teacher), clean_text(c.time), clean_text(c.location)
        table.add_row(str(i), c.id, c.name, teacher, time, location, c.score, c.round)
    console.print(table)


def tab_list(tabs: Sequence[Tab]) -> None:
    table = _table("可选分页")
    table.add_column("#", justify="right", style="dim")
    table.add_column("分页")
    for i, tab in enumerate(tabs, 1):
        table.add_row(str(i), tab.name)
    console.print(table)


def search_results(courses: Sequence[CourseSummary]) -> None:
    table = _table("搜索结果")
    table.add_column("#", justify="right", style="dim")
    table.add_column("课程号", style="cyan", no_wrap=True)
    table.add_column("课程名称")
    table.add_column("学分", justify="right")
    table.add_column("教学班数", justify="right")
    for i, c in enumerate(courses, 1):
        table.add_row(str(i), c.kch_id, c.kcmc, c.credit, str(len(c.rows)))
    console.print(table)


def class_options(course: CourseSummary, options: Sequence[ClassOption]) -> None:
    """展示一门课的全部教学班。教师、时间、地点等多段内容分行显示，空列自动隐藏。"""
    table = Table(
        title=f"{course.kch_id}  {course.kcmc}  ·  {course.credit} 学分  ·  共 {len(options)} 个教学班",
        title_justify="left",
        title_style="bold",
        box=box.ROUNDED,
        header_style="bold cyan",
        show_lines=True,
    )
    columns: list[tuple[str, dict[str, Any], Callable[[ClassOption], str]]] = [
        ("教学班", {"style": "bold"}, lambda o: o.name),
        ("教师", {}, lambda o: o.teacher_display),
        ("上课时间", {}, lambda o: clean_text(o.time)),
        ("上课地点", {}, lambda o: clean_text(o.location)),
        ("已选/容量", {"justify": "right", "no_wrap": True}, lambda o: o.capacity),
    ]
    columns += [(title, {}, lambda o, k=key: o.get(k)) for title, key in ClassOption.EXTRA_COLUMNS]
    columns = [c for c in columns if any(c[2](o) for o in options)]

    table.add_column("#", justify="right", style="dim", no_wrap=True)
    for title, kwargs, _ in columns:
        table.add_column(title, **kwargs)
    for i, option in enumerate(options, 1):
        style = "dim" if option.is_full else None
        table.add_row(str(i), *(getter(option) or "-" for _, _, getter in columns), style=style)
    console.print(table)
    if any(o.is_full for o in options):
        console.print("[dim]灰色行表示人数已满[/]")


def submit_table(states: Sequence[TaskState]) -> Table:
    table = _table()
    table.add_column("课程号", style="cyan", no_wrap=True)
    table.add_column("教学班")
    table.add_column("状态", no_wrap=True)
    table.add_column("次数", justify="right")
    table.add_column("最近返回", overflow="fold")
    for s in states:
        status = Text(s.status.value, style=_STATUS_STYLE[s.status])
        table.add_row(s.course.id, s.course.name, status, str(s.attempts), s.message)
    return table


def submit_summary(states: Sequence[TaskState]) -> None:
    ok = sum(s.status is Status.SUCCESS for s in states)
    style = "green" if ok == len(states) else "yellow" if ok else "red"
    console.print(
        Panel(
            Group(submit_table(states), Text(f"成功 {ok} / {len(states)} 门", style=f"bold {style}")),
            title="提交结果",
            border_style=style,
            expand=False,
        )
    )
