"""数据模型。"""

from __future__ import annotations

import json
import re
from dataclasses import dataclass, field
from typing import Any, ClassVar


@dataclass(slots=True)
class Credentials:
    username: str
    password: str
    menu_code: str | None = None
    """“自主选课”菜单的 gnmkdm，登录后从教务首页解析。"""


@dataclass(frozen=True, slots=True)
class Tab:
    """选课页面上的一个分页（如“通识选修课”“专业课”）。"""

    name: str
    kklxdm: str
    xkkz_id: str
    njdm_id: str
    zyh_id: str
    xkkz_xh: str


@dataclass(slots=True)
class SelectionPage:
    """自主选课首页解析结果。"""

    fields: dict[str, str]
    """页面上的全部隐藏域。"""
    tabs: list[Tab]

    @property
    def default_round(self) -> str | None:
        return self.fields.get("xklc") or None

    @property
    def term(self) -> str:
        year, term = self.fields.get("xkxnm", ""), self.fields.get("xkxqm", "")
        return f"{year} 学年 / 学期代码 {term}" if year else "未知学期"


@dataclass(frozen=True, slots=True)
class CourseSummary:
    """搜索结果中的一门课程（可能包含多个教学班）。"""

    kch_id: str
    kcmc: str
    credit: str
    rows: tuple[dict[str, Any], ...]
    """该课程在搜索结果中的原始行，每行一个教学班。"""


_BR_RE = re.compile(r"<br\s*/?>", re.IGNORECASE)
_TAG_RE = re.compile(r"<[^>]+>")


def clean_text(value: Any) -> str:
    """接口字段常夹带 ``<br/>`` 与分号分隔的多段内容，统一整理为多行纯文本。"""
    if value is None:
        return ""
    text = _TAG_RE.sub("", _BR_RE.sub("\n", str(value)))
    lines = (line.strip() for part in text.split("\n") for line in part.split(";"))
    return "\n".join(dict.fromkeys(line for line in lines if line))


def format_teachers(value: Any) -> str:
    """``jsxx`` 形如 ``工号/姓名/职称;工号/姓名/职称``，整理为 ``姓名（职称）``。"""
    names = []
    for item in clean_text(value).splitlines():
        parts = [p.strip() for p in item.split("/") if p.strip()]
        if len(parts) >= 3:
            names.append(f"{parts[1]}（{parts[2]}）")
        elif len(parts) == 2:
            names.append(parts[1])
        elif parts:
            names.append(parts[0])
    return "\n".join(names)


@dataclass(frozen=True, slots=True)
class ClassOption:
    """一个可选的教学班：搜索结果行 + 教学班详情。"""

    row: dict[str, Any]
    detail: dict[str, Any]

    # 教学班表格中可能出现的附加列：(标题, 字段名)。接口返回为空的列不显示。
    EXTRA_COLUMNS: ClassVar[tuple[tuple[str, str], ...]] = (
        ("校区", "xqumc"),
        ("开课学院", "kkxymc"),
        ("课程性质", "kcxzmc"),
        ("课程类别", "kclbmc"),
        ("教学模式", "jxms"),
        ("授课方式", "skfsmc"),
        ("考核方式", "khfsmc"),
        ("备注", "xkbz"),
    )

    def get(self, key: str) -> str:
        """优先取教学班详情，其次取搜索结果行。"""
        for source in (self.detail, self.row):
            if (value := clean_text(source.get(key))) != "":
                return value
        return ""

    @property
    def name(self) -> str:
        return str(self.row.get("jxbmc", ""))

    @property
    def teacher(self) -> str:
        """保存到清单的原始教师信息（与旧版一致）。"""
        return str(self.detail.get("jsxx", ""))

    @property
    def teacher_display(self) -> str:
        return format_teachers(self.detail.get("jsxx") or self.row.get("jsxx"))

    @property
    def time(self) -> str:
        return str(self.detail.get("sksj") or self.row.get("sksj") or "")

    @property
    def location(self) -> str:
        return str(self.detail.get("jxdd", ""))

    @property
    def credit(self) -> str:
        return self.get("xf")

    @property
    def capacity(self) -> str:
        """已选/容量，接口没给就留空。"""
        taken, total = self.get("yxzrs"), self.get("jxbrl")
        if not taken and not total:
            return ""
        return f"{taken or '?'}/{total or '?'}"

    @property
    def is_full(self) -> bool:
        try:
            return int(self.get("yxzrs")) >= int(self.get("jxbrl"))
        except ValueError:
            return False


@dataclass(slots=True)
class SavedCourse:
    """预选清单中的一条记录，``post_data`` 即正式提交时发送的表单。

    字段与旧版 ``preload.json`` 完全兼容。
    """

    id: str
    name: str
    score: str
    time: str
    location: str
    teacher: str
    post_data: dict[str, Any] = field(default_factory=dict)

    @property
    def key(self) -> str:
        """去重键：表单内容完全相同即视为同一门。"""
        return json.dumps(self.post_data, sort_keys=True, ensure_ascii=False)

    @property
    def round(self) -> str:
        return str(self.post_data.get("xklc", ""))

    def to_dict(self) -> dict[str, Any]:
        return {
            "post_data": self.post_data,
            "id": self.id,
            "name": self.name,
            "score": self.score,
            "time": self.time,
            "location": self.location,
            "teacher": self.teacher,
        }

    @classmethod
    def from_dict(cls, data: Any) -> SavedCourse:
        required = ("id", "name", "score", "time", "location", "teacher", "post_data")
        if not isinstance(data, dict) or any(k not in data for k in required):
            raise ValueError("课程记录字段不完整")
        post_data = data["post_data"]
        if not isinstance(post_data, dict) or not post_data.get("jxb_ids"):
            raise ValueError("课程记录缺少教学班信息")
        return cls(
            id=str(data["id"]),
            name=str(data["name"]),
            score=str(data["score"]),
            time=str(data["time"] or ""),
            location=str(data["location"] or ""),
            teacher=str(data["teacher"] or ""),
            post_data=dict(post_data),
        )
