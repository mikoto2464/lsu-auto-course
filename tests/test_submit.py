import asyncio
from collections import defaultdict

from lsu_course.client import CourseError, SessionExpiredError
from lsu_course.config import SubmitSettings
from lsu_course.models import SavedCourse
from lsu_course.submit import Status, make_states, submit_all

FAST = SubmitSettings(stagger=0, retry_delay=0, max_errors=3)


def course(jxb: str) -> SavedCourse:
    return SavedCourse(jxb, jxb, "1", "", "", "", {"jxb_ids": jxb})


class FakeClient:
    """按课程脚本化返回：列表元素为 dict（接口返回）或异常。"""

    def __init__(self, scripts):
        self.scripts = scripts
        self.calls = defaultdict(int)

    async def submit(self, post_data):
        jxb = post_data["jxb_ids"]
        script = self.scripts[jxb]
        step = script[min(self.calls[jxb], len(script) - 1)]
        self.calls[jxb] += 1
        await asyncio.sleep(0)
        if isinstance(step, BaseException):
            raise step
        return step


def run(client, courses, settings=FAST):
    states = make_states(courses)
    asyncio.run(submit_all(client, states, settings))
    return states


def test_retries_until_success():
    client = FakeClient({"A": [{"flag": "0", "msg": "人数已满"}] * 3 + [{"flag": "1"}], "B": [{"flag": 1}]})
    a, b = run(client, [course("A"), course("B")])
    assert (a.status, a.attempts, a.message) == (Status.SUCCESS, 4, "选课成功")
    assert (b.status, b.attempts) == (Status.SUCCESS, 1)


def test_duplicates_are_submitted_once():
    client = FakeClient({"A": [{"flag": "1"}]})
    states = run(client, [course("A"), course("A")])
    assert len(states) == 1
    assert client.calls["A"] == 1


def test_gives_up_after_consecutive_errors():
    client = FakeClient({"A": [CourseError("boom")], "B": [{"flag": "1"}]})
    a, b = run(client, [course("A"), course("B")])
    assert a.status is Status.FAILED
    assert a.attempts == FAST.max_errors
    assert b.status is Status.SUCCESS


def test_errors_reset_after_valid_response():
    client = FakeClient({"A": [OSError(), OSError(), {"flag": "0"}, OSError(), OSError(), {"flag": "1"}]})
    (a,) = run(client, [course("A")])
    assert a.status is Status.SUCCESS


def test_session_expired_stops_everyone():
    client = FakeClient({"A": [SessionExpiredError()], "B": [{"flag": "0", "msg": "未开放"}]})
    states = run(client, [course("A"), course("B")], SubmitSettings(stagger=0, retry_delay=0.01))
    assert all(s.status is Status.STOPPED for s in states)
    assert "失效" in states[1].message


def test_cancel_marks_unfinished_as_stopped():
    client = FakeClient({"A": [{"flag": "0"}]})
    states = make_states([course("A")])

    async def scenario():
        task = asyncio.create_task(submit_all(client, states, SubmitSettings(stagger=0, retry_delay=0.01)))
        await asyncio.sleep(0.05)
        task.cancel()
        await asyncio.gather(task, return_exceptions=True)

    asyncio.run(scenario())
    assert states[0].status is Status.STOPPED
    assert states[0].attempts > 1
