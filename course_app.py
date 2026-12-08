import asyncio
import json
import os
import sys
from pathlib import Path


def choose_saved():
    path = Path('preload.json')
    if not path.is_file():
        return None
    try:
        courses = json.loads(path.read_text(encoding='utf-8-sig'))
        fields = {'id', 'name', 'teacher', 'time', 'location', 'score', 'post_data'}
        if not isinstance(courses, list) or not all(
            isinstance(c, dict) and fields <= c.keys() and isinstance(c['post_data'], dict)
            and c['post_data'].get('jxb_ids') for c in courses
        ):
            raise ValueError('课程记录缺少教学班信息')
    except (ValueError, UnicodeError) as exc:
        print(f'旧清单无法读取（{exc}）。可以重新预选。')
        return None
    if not courses:
        return None
    unique = {}
    for course in courses:
        key = json.dumps(course['post_data'], sort_keys=True)
        unique.setdefault(key, course)
    print(f'已保存的预选清单（{len(unique)} 门）：')
    for course in unique.values():
        print(f"  {course['name']}  {course['teacher']}  {course['time']}")
    while True:
        choice = input('回车沿用清单，R 重新选择并覆盖清单，Q 退出：').strip().upper()
        if choice == '':
            return list(unique.values())
        if choice == 'R':
            return None
        if choice == 'Q':
            return []


async def main():
    if getattr(sys, 'frozen', False):
        os.chdir(Path(sys.executable).parent)
        os.environ['PATH'] = str(Path(__file__).parent) + os.pathsep + os.environ.get('PATH', '')

    saved = choose_saved()
    if saved == []:
        return
    print('[1/3] 登录')
    import login

    await login.main()

    # 两个后续模块在导入时读取上一阶段刚写入的文件。
    if saved is None:
        print('[2/3] 预选课程')
        import preload
        await preload.main()
    else:
        print('[2/3] 已载入预选清单')

    import run
    if saved is not None:
        run.preloads = saved

    print('[3/3] 正式选课')
    for course in run.preloads:
        print(f"{course['id']}  {course['name']}  {course['teacher']}  {course['time']}")
    if input('提交以上课程？输入 Y 确认，其他输入退出：').strip().upper() != 'Y':
        print('已取消提交。')
        return

    run.header.clear()
    await run.main()
    await run.print_header()


if __name__ == '__main__':
    status = 0
    try:
        asyncio.run(main())
    except (KeyboardInterrupt, EOFError):
        print('\n已退出。')
        status = 1
    except Exception as exc:
        print(f'{type(exc).__name__}: {exc}', file=sys.stderr)
        status = 1
    if sys.stdin.isatty():
        try:
            input('按回车关闭窗口。')
        except (KeyboardInterrupt, EOFError):
            pass
    sys.exit(status)
