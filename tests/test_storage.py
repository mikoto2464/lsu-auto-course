import json

import pytest

from lsu_course import storage
from lsu_course.models import Credentials, SavedCourse


def make_course(jxb: str = "DO1", **extra) -> SavedCourse:
    return SavedCourse(
        "T001", "大学英语-01", "2", "周一1-2节", "A101", "张老师", {"jxb_ids": jxb, "xklc": "1", **extra}
    )


def test_courses_roundtrip(tmp_path):
    path = tmp_path / "preload.json"
    courses = [make_course("A"), make_course("B")]
    storage.save_courses(path, courses)
    assert storage.load_courses(path) == courses
    assert not list(tmp_path.glob("*.tmp"))


def test_load_legacy_file_with_bom_and_duplicates(tmp_path):
    path = tmp_path / "preload.json"
    record = make_course().to_dict()
    path.write_text(json.dumps([record, record]), encoding="utf-8-sig")
    assert storage.load_courses(path) == [make_course()]


def test_missing_file(tmp_path):
    assert storage.load_courses(tmp_path / "nope.json") == []
    assert storage.load_credentials(tmp_path / "nope.json") is None


@pytest.mark.parametrize(
    "content",
    [
        '{"a": 1}',
        '[{"id": "x"}]',
        '[{"id":"x","name":"","score":"","time":"","location":"","teacher":"","post_data":{}}]',
    ],
)
def test_invalid_course_file(tmp_path, content):
    path = tmp_path / "preload.json"
    path.write_text(content, encoding="utf-8")
    with pytest.raises(ValueError, match=r"清单|课程记录"):
        storage.load_courses(path)


def test_credentials_roundtrip(tmp_path):
    path = tmp_path / "data.json"
    creds = Credentials("2024001", "secret", "N253512")
    storage.save_credentials(path, creds)
    assert json.loads(path.read_text(encoding="utf-8")) == {
        "code": "N253512",
        "username": "2024001",
        "password": "secret",
    }
    assert storage.load_credentials(path) == creds
