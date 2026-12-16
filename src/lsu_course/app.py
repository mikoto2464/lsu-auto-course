"""交互式选课流程：登录 → 维护预选清单 → 并发提交。"""

from __future__ import annotations

from dataclasses import replace

from rich.live import Live

from lsu_course import storage, ui
from lsu_course.client import CourseError, JwglClient, LoginError, SessionExpiredError
from lsu_course.config import DataFiles, SubmitSettings
from lsu_course.models import Credentials, SavedCourse, SelectionPage
from lsu_course.payloads import build_submit_payload
from lsu_course.submit import Status, make_states, submit_all

MAX_LOGIN_ATTEMPTS = 3


class App:
    def __init__(self, files: DataFiles, settings: SubmitSettings) -> None:
        self.files = files
        self.settings = settings
        self.courses: list[SavedCourse] = []
        self.client = JwglClient()
        self.page: SelectionPage | None = None
        self.xklc = ""

    # ---- 入口 -------------------------------------------------------------

    async def run(self) -> int:
        ui.banner()
        ui.info(f"数据目录：{self.files.root}")
        self._load_courses()

        async with self.client:
            ui.step(1, 3, "登录")
            await self._login()

            ui.step(2, 3, "选课清单")
            go = await self._saved_flow() if self.courses else await self._preselect_flow()
            if not go:
                ui.info("已退出，清单已保存。选课开始后再次运行，登录后回车即可提交。")
                return 0

            ui.step(3, 3, "正式提交")
            return await self._submit(self.courses)

    async def _saved_flow(self) -> bool:
        """已有预选清单（通常是选课当天）：登录后直接复用清单提交。

        选课当天页面往往不显示分页，因此这里不访问选课页面，只有用户要修改清单时才打开。
        """
        while True:
            ui.course_list(self.courses, title="已保存的预选清单")
            ui.console.print("[bold]回车[/] 直接提交  [bold]E[/] 修改清单  [bold]Q[/] 退出")
            choice = ui.ask("操作", default="").upper()
            if choice == "":
                return True
            if choice == "E" and await self._open_page():
                return await self._edit_menu()
            if choice == "Q":
                return False

    async def _preselect_flow(self) -> bool:
        """没有预选清单：打开选课页面挑课，可保存留待选课当天，也可挑完直接提交。"""
        if not await self._open_page():
            raise CourseError("没有预选清单，且当前无法打开选课页面。请在开放预选时先运行一次保存清单。")
        return await self._edit_menu()

    async def _open_page(self) -> bool:
        """打开自主选课页面（只打开一次），失败时提示并返回 ``False``。"""
        if self.page is not None:
            return True
        try:
            with ui.console.status("正在打开选课页面…"):
                self.page = await self.client.load_selection_page()
        except SessionExpiredError:
            raise
        except (CourseError, OSError) as exc:
            ui.error(f"无法打开选课页面：{exc}")
            if self.courses:
                ui.info("选课当天页面通常不显示分页，可以直接使用已保存的清单提交。")
            return False
        ui.success(f"已进入自主选课（{self.page.term}）")
        self._choose_round()
        return True

    # ---- 登录 -------------------------------------------------------------

    async def _login(self) -> None:
        saved = storage.load_credentials(self.files.credentials)
        creds = saved
        for attempt in range(1, MAX_LOGIN_ATTEMPTS + 1):
            if creds is None:
                username = ui.ask("学号")
                creds = Credentials(username, ui.ask("密码", password=True), saved.menu_code if saved else None)
            else:
                ui.info(f"使用已保存的账号 [bold]{creds.username}[/]")
            try:
                with ui.console.status("正在登录…"):
                    creds.menu_code = await self.client.login(creds)
            except LoginError as exc:
                ui.error(str(exc))
                if attempt == MAX_LOGIN_ATTEMPTS:
                    raise
                creds = None
                continue
            break
        assert creds is not None
        ui.success(f"登录成功：{creds.username}")

        if creds != saved and (saved or ui.confirm("在本机保存账号密码，下次免输入？（明文保存在 data.json）")):
            storage.save_credentials(self.files.credentials, creds)

    # ---- 清单 -------------------------------------------------------------

    def _load_courses(self) -> None:
        try:
            self.courses = storage.load_courses(self.files.courses)
        except (ValueError, UnicodeError) as exc:
            ui.warn(f"旧清单无法读取（{exc}），将从空清单开始。")
            self.courses = []

    def _save_courses(self) -> None:
        storage.save_courses(self.files.courses, self.courses)

    def _choose_round(self) -> None:
        assert self.page is not None
        default = next((c.round for c in self.courses if c.round), "") or self.page.default_round or "1"
        self.xklc = ui.ask("选课轮次", default=default)
        changed = [c for c in self.courses if c.round != self.xklc]
        for course in changed:
            course.post_data["xklc"] = self.xklc
        if changed:
            self._save_courses()
            ui.info(f"已将清单中 {len(changed)} 门课的轮次更新为 {self.xklc}")

    async def _edit_menu(self) -> bool:
        """挑选/维护清单。返回 ``True`` 表示立即提交，``False`` 表示保存后退出。"""
        if not self.courses:
            await self._add_courses()
        while True:
            ui.course_list(self.courses)
            actions = "[bold]回车[/] 继续添加  [bold]D[/] 删除  [bold]Q[/] 保存并退出（选课当天再提交）"
            if self.courses:
                actions = "[bold]S[/] 立即提交  " + actions
            ui.console.print(actions)
            choice = ui.ask("操作", default="").upper()

            if choice == "S" and self.courses:
                return True
            if choice == "":
                await self._add_courses()
            elif choice == "D" and self.courses:
                if (index := ui.choose_index("删除第几门", len(self.courses))) is not None:
                    removed = self.courses.pop(index)
                    self._save_courses()
                    ui.success(f"已删除 {removed.name}")
            elif choice == "Q":
                return False

    async def _add_courses(self) -> None:
        """连续添加课程，直到用户在某一步回车返回。"""
        while True:
            try:
                course = await self._pick_course()
            except SessionExpiredError:
                raise
            except (CourseError, OSError) as exc:  # 查询失败不影响已保存的清单，回到菜单即可
                ui.error(f"查询失败：{exc}")
                return
            if course is None:
                return
            self._add(course)

    def _add(self, course: SavedCourse) -> None:
        if any(c.key == course.key for c in self.courses):
            ui.warn("该教学班已在清单中")
            return
        self.courses.append(course)
        self._save_courses()
        ui.success(f"已加入清单：{course.id} {course.name}（共 {len(self.courses)} 门）")

    async def _pick_course(self) -> SavedCourse | None:
        """分页 → 搜索 → 课程 → 教学班，任意一步回车返回。"""
        page = self.page
        assert page is not None

        if len(page.tabs) == 1:
            tab_index = 0
        else:
            ui.tab_list(page.tabs)
            if (tab_index := ui.choose_index("选择分页", len(page.tabs))) is None:
                return None
        tab = page.tabs[tab_index]

        while True:
            keyword = ui.ask(f"[{tab.name}] 搜索课程（建议输入课程号，回车返回）", default="")
            if not keyword:
                return None
            with ui.console.status("正在搜索…"):
                payload, results = await self.client.search_courses(page, tab, tab_index, self.xklc, keyword)
            if not results:
                ui.warn("没有找到课程，换个关键字试试")
                continue

            if len(results) == 1:
                course = results[0]
            else:
                ui.search_results(results)
                if (index := ui.choose_index("选择课程", len(results))) is None:
                    continue
                course = results[index]

            with ui.console.status("正在查询教学班…"):
                options = await self.client.list_classes(payload, course)
            if not options:
                ui.warn("该课程暂无可选教学班")
                continue
            ui.class_options(course, options)
            if (index := ui.choose_index("选择教学班", len(options))) is None:
                continue
            option = options[index]
            return SavedCourse(
                id=course.kch_id,
                name=option.name,
                score=course.credit,
                time=option.time,
                location=option.location,
                teacher=option.teacher,
                post_data=build_submit_payload(page, tab, option, self.xklc),
            )

    # ---- 提交 -------------------------------------------------------------

    async def _submit(self, courses: list[SavedCourse]) -> int:
        delay = ui.ask_seconds("每门课的轮询间隔，回车使用默认值", self.settings.retry_delay)
        self.settings = replace(self.settings, retry_delay=delay)
        ui.info(f"开始提交 {len(courses)} 门课程（轮询间隔 {delay:g} 秒），按 Ctrl+C 可随时停止")
        states = make_states(courses)
        try:
            with Live(
                get_renderable=lambda: ui.submit_table(states), console=ui.console, refresh_per_second=8, transient=True
            ):
                await submit_all(self.client, states, self.settings)
        finally:
            ui.submit_summary(states)
        return 0 if all(s.status is Status.SUCCESS for s in states) else 1


async def run(files: DataFiles, settings: SubmitSettings) -> int:
    try:
        return await App(files, settings).run()
    except CourseError as exc:
        ui.error(str(exc))
        return 1
