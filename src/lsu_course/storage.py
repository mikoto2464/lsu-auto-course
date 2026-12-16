"""本地 JSON 文件读写（原子写入、容错读取）。"""

from __future__ import annotations

import json
import os
from pathlib import Path
from tempfile import NamedTemporaryFile
from typing import Any

from lsu_course.models import Credentials, SavedCourse


def read_json(path: Path) -> Any | None:
    """读取 JSON；文件不存在返回 ``None``。兼容 Windows 记事本写入的 BOM。"""
    try:
        return json.loads(path.read_text(encoding="utf-8-sig"))
    except FileNotFoundError:
        return None


def write_json(path: Path, data: Any) -> None:
    """先写临时文件再替换，避免中途退出留下半个文件。"""
    path.parent.mkdir(parents=True, exist_ok=True)
    with NamedTemporaryFile("w", encoding="utf-8", dir=path.parent, delete=False, suffix=".tmp") as tmp:
        json.dump(data, tmp, ensure_ascii=False, indent=2)
        tmp.flush()
        os.fsync(tmp.fileno())
    Path(tmp.name).replace(path)


def load_credentials(path: Path) -> Credentials | None:
    data = read_json(path)
    if not isinstance(data, dict) or not data.get("username") or not data.get("password"):
        return None
    return Credentials(username=str(data["username"]), password=str(data["password"]), menu_code=data.get("code"))


def save_credentials(path: Path, credentials: Credentials) -> None:
    write_json(
        path,
        {"code": credentials.menu_code, "username": credentials.username, "password": credentials.password},
    )


def load_courses(path: Path) -> list[SavedCourse]:
    """读取预选清单；格式不对时抛出 ``ValueError``。会自动去重。"""
    data = read_json(path)
    if data is None:
        return []
    if not isinstance(data, list):
        raise ValueError("清单不是列表")
    unique: dict[str, SavedCourse] = {}
    for item in data:
        course = SavedCourse.from_dict(item)
        unique.setdefault(course.key, course)
    return list(unique.values())


def save_courses(path: Path, courses: list[SavedCourse]) -> None:
    write_json(path, [c.to_dict() for c in courses])
