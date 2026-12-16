from pathlib import Path

import pytest

from lsu_course import config
from lsu_course.config import DataFiles, user_data_dir

HOME = Path("/home/u")


@pytest.mark.parametrize(
    ("platform", "env", "expected"),
    [
        ("win32", {"APPDATA": "C:/Users/u/AppData/Roaming"}, Path("C:/Users/u/AppData/Roaming/lsu-auto-course")),
        ("win32", {}, HOME / "AppData/Roaming/lsu-auto-course"),
        ("darwin", {}, HOME / "Library/Application Support/lsu-auto-course"),
        ("linux", {}, HOME / ".config/lsu-auto-course"),
        ("linux", {"XDG_CONFIG_HOME": "/xdg"}, Path("/xdg/lsu-auto-course")),
    ],
)
def test_user_data_dir(platform, env, expected):
    assert user_data_dir(platform, env, HOME) == expected


@pytest.fixture
def dirs(tmp_path, monkeypatch):
    program, user = tmp_path / "program", tmp_path / "user"
    program.mkdir()
    monkeypatch.delenv("LSU_COURSE_HOME", raising=False)
    monkeypatch.setattr(config, "program_dir", lambda: program)
    monkeypatch.setattr(config, "user_data_dir", lambda: user)
    return program, user


def test_default_uses_user_dir(dirs):
    _, user = dirs
    assert DataFiles.default().root == user


@pytest.mark.parametrize("name", ["data.json", "preload.json"])
def test_existing_files_enable_portable_mode(dirs, name):
    program, _ = dirs
    (program / name).write_text("{}", encoding="utf-8")
    assert DataFiles.default().root == program


def test_portable_flag(dirs):
    program, _ = dirs
    assert DataFiles.default(portable=True).root == program


def test_env_override(dirs, monkeypatch, tmp_path):
    monkeypatch.setenv("LSU_COURSE_HOME", str(tmp_path / "custom"))
    assert DataFiles.default(portable=True).root == tmp_path / "custom"
