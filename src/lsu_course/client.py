"""教务系统 HTTP 客户端：登录、查询、提交。"""

from __future__ import annotations

import time
from collections import defaultdict
from typing import Any, Self

from curl_cffi import AsyncSession
from curl_cffi.requests import Response

from lsu_course import parsing
from lsu_course.config import CAS_BASE, DEFAULT_HEADERS, JWGL_BASE, PORTAL_URL, REQUEST_TIMEOUT, XSXK_BASE
from lsu_course.crypto import encrypt_cas_password
from lsu_course.models import ClassOption, CourseSummary, Credentials, SelectionPage, Tab
from lsu_course.payloads import build_class_query, build_search_payload


class CourseError(Exception):
    """可向用户直接展示的业务错误。"""


class LoginError(CourseError):
    pass


class SessionExpiredError(CourseError):
    def __init__(self, message: str = "登录状态已失效，请重新运行程序登录") -> None:
        super().__init__(message)


class RateLimitedError(CourseError):
    def __init__(self) -> None:
        super().__init__("请求过于频繁（HTTP 429），已全部停止，请稍后再试或调大重试间隔")


class JwglClient:
    def __init__(self) -> None:
        self._session = AsyncSession(headers=DEFAULT_HEADERS, timeout=REQUEST_TIMEOUT)
        self.menu_code: str | None = None

    async def __aenter__(self) -> Self:
        return self

    async def __aexit__(self, *exc: object) -> None:
        await self._session.close()

    # ---- 登录 -------------------------------------------------------------

    async def login(self, credentials: Credentials) -> str:
        """CAS 登录并进入教务系统，返回“自主选课”菜单代码。"""
        resp = await self._session.get(f"{CAS_BASE}/login")
        execution = parsing.parse_login_execution(resp.text)
        # 页面加载时会请求一次验证码，服务端据此初始化会话
        await self._session.get(f"{CAS_BASE}/kaptcha", params={"time": int(time.time() * 1000)})

        key = (await self._session.post(f"{CAS_BASE}/v1/getPubKey", headers={"Accept": "application/json"})).json()
        try:
            encrypted = encrypt_cas_password(key["modulus"], key["exponent"], credentials.password)
        except KeyError as exc:
            raise LoginError("CAS 未返回加密公钥") from exc
        except ValueError as exc:
            raise LoginError(str(exc)) from exc

        resp = await self._session.post(
            f"{CAS_BASE}/login",
            data={
                "username": credentials.username,
                "password": encrypted,
                "authcode": "",
                "execution": execution,
                "_eventId": "submit",
                "type": "zhmm",
            },
            allow_redirects=False,
        )
        if resp.status_code != 302:
            raise LoginError("登录失败：账号或密码错误，或账号需要验证码，请先在浏览器登录一次")

        await self._session.get(PORTAL_URL)
        resp = await self._session.get(f"{JWGL_BASE}/")
        self.menu_code = parsing.parse_menu_code(resp.text) or credentials.menu_code
        if not self.menu_code:
            raise CourseError("教务首页没有“自主选课”入口，可能尚未开放选课")
        return self.menu_code

    # ---- 查询 -------------------------------------------------------------

    def _url(self, endpoint: str, **params: str) -> str:
        if not self.menu_code:
            raise RuntimeError("尚未登录")
        query = "&".join(f"{k}={v}" for k, v in {"gnmkdm": self.menu_code, **params}.items())
        return f"{XSXK_BASE}/{endpoint}?{query}"

    @staticmethod
    def _json(resp: Response) -> Any:
        if resp.status_code in (301, 302, 401, 403) or "/cas/login" in str(resp.url):
            raise SessionExpiredError()
        try:
            return resp.json()
        except ValueError as exc:
            if "login" in resp.text[:2000].lower():
                raise SessionExpiredError() from exc
            raise CourseError(f"接口返回了非 JSON 内容（HTTP {resp.status_code}）") from exc

    async def load_selection_page(self) -> SelectionPage:
        resp = await self._session.get(self._url("zzxkyzb_cxZzxkYzbIndex.html", layout="default"))
        if "/cas/login" in str(resp.url):
            raise SessionExpiredError()
        fields, tabs = parsing.parse_selection_page(resp.text)
        if not tabs:
            hint = parsing.page_message(resp.text)
            raise CourseError(f"选课页面没有可用分页{f'：{hint}' if hint else '，可能尚未开放选课'}")
        return SelectionPage(fields=fields, tabs=tabs)

    async def search_courses(
        self, page: SelectionPage, tab: Tab, tab_index: int, xklc: str, keyword: str
    ) -> tuple[dict[str, Any], list[CourseSummary]]:
        """按关键字搜索课程，结果按课程号分组。返回 (搜索表单, 课程列表)。"""
        payload = build_search_payload(page, tab, tab_index, xklc, keyword)
        data = self._json(await self._session.post(self._url("zzxkyzb_cxZzxkYzbPartDisplay.html"), data=payload))
        rows = data.get("tmpList") if isinstance(data, dict) else None
        groups: dict[str, list[dict[str, Any]]] = defaultdict(list)
        for row in rows or []:
            groups[str(row.get("kch_id", ""))].append(row)
        courses = [
            CourseSummary(kch_id=kch, kcmc=str(r[0].get("kcmc", "")), credit=str(r[0].get("xf", "")), rows=tuple(r))
            for kch, r in groups.items()
            if kch
        ]
        return payload, courses

    async def list_classes(self, search_payload: dict[str, Any], course: CourseSummary) -> list[ClassOption]:
        """查询课程全部教学班详情（时间、地点、教师），与搜索结果按 jxb_id 对齐。"""
        payload = build_class_query(search_payload, course.kch_id)
        data = self._json(await self._session.post(self._url("zzxkyzbjk_cxJxbWithKchZzxkYzb.html"), data=payload))
        details = {str(d.get("jxb_id")): d for d in (data if isinstance(data, list) else []) if isinstance(d, dict)}
        return [
            ClassOption(row=row, detail=details[str(row.get("jxb_id"))])
            for row in course.rows
            if str(row.get("jxb_id")) in details and details[str(row.get("jxb_id"))].get("do_jxb_id")
        ]

    # ---- 提交 -------------------------------------------------------------

    async def submit(self, post_data: dict[str, Any]) -> dict[str, Any]:
        """提交一次选课请求，返回接口 JSON（``flag == "1"`` 表示成功）。"""
        resp = await self._session.post(self._url("zzxkyzbjk_xkBcZyZzxkYzb.html"), data=post_data)
        if resp.status_code == 429:
            raise RateLimitedError()
        resp.raise_for_status()
        data = self._json(resp)
        if not isinstance(data, dict):
            raise CourseError(f"无法识别的返回：{str(data)[:80]}")
        return data
