"""HTML 解析（纯函数，便于测试）。"""

from __future__ import annotations

import re

from bs4 import BeautifulSoup

from lsu_course.config import SELECT_MENU_TEXT
from lsu_course.models import Tab

_CLICK_MENU_RE = re.compile(r"clickMenu\(\s*['\"]([^'\"]+)['\"]")
_QUERY_COURSE_RE = re.compile(r"queryCourse\(this,\s*" + r",\s*".join([r"'([^']*)'"] * 5) + r"\s*\)")


def _attr(tag, name: str) -> str:
    value = tag.get(name)
    if isinstance(value, list):
        return value[0] if value else ""
    return "" if value is None else str(value)


def parse_login_execution(html: str) -> str:
    """CAS 登录页上的 ``execution`` 隐藏域。"""
    tag = BeautifulSoup(html, "lxml").find("input", attrs={"name": "execution"})
    value = _attr(tag, "value") if tag else ""
    if not value:
        raise ValueError("CAS 登录页缺少 execution 字段，页面结构可能已变化")
    return value


def parse_menu_code(html: str, text: str = SELECT_MENU_TEXT) -> str | None:
    """从教务首页菜单中找到“自主选课”的 gnmkdm。"""
    soup = BeautifulSoup(html, "lxml")
    for tag in soup.find_all("a"):
        if tag.get_text(strip=True) != text:
            continue
        if match := _CLICK_MENU_RE.search(_attr(tag, "onclick")):
            return match.group(1)
    return None


def parse_hidden_inputs(soup: BeautifulSoup) -> dict[str, str]:
    fields: dict[str, str] = {}
    for tag in soup.find_all("input", type="hidden"):
        name = _attr(tag, "name") or _attr(tag, "id")
        if name:
            fields[name] = _attr(tag, "value")
    return fields


def parse_tabs(soup: BeautifulSoup, fields: dict[str, str]) -> list[Tab]:
    tabs = []
    for tag in soup.select('#nav_tab a[data-toggle="tab"]'):
        if match := _QUERY_COURSE_RE.search(_attr(tag, "onclick")):
            kklxdm, xkkz_id, njdm_id, zyh_id, xkkz_xh = match.groups()
            tabs.append(Tab(tag.get_text(strip=True), kklxdm, xkkz_id, njdm_id, zyh_id, xkkz_xh))

    # 只有一个分页时页面不渲染 nav_tab，参数改放在 first* 隐藏域里
    if not tabs and fields.get("firstKklxdm"):
        tabs.append(
            Tab(
                name=fields.get("firstKklxmc") or "默认",
                kklxdm=fields.get("firstKklxdm", ""),
                xkkz_id=fields.get("firstXkkzId", ""),
                njdm_id=fields.get("firstNjdmId", ""),
                zyh_id=fields.get("firstZyhId", ""),
                xkkz_xh=fields.get("firstXkkzXh", ""),
            )
        )
    return tabs


def parse_selection_page(html: str) -> tuple[dict[str, str], list[Tab]]:
    soup = BeautifulSoup(html, "lxml")
    fields = parse_hidden_inputs(soup)
    return fields, parse_tabs(soup, fields)


def page_message(html: str) -> str:
    """页面无法解析时，尽量提取提示文字（如“当前不属于选课阶段”）。"""
    soup = BeautifulSoup(html, "lxml")
    for selector in (".nodata", ".alert", "#tips", "title"):
        if (tag := soup.select_one(selector)) and (text := tag.get_text(" ", strip=True)):
            return text[:120]
    return ""
