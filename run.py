import json
import asyncio

from curl_cffi import AsyncSession
from utils import header, print_header

initial_delay = 0.1
retry_delay = 0.5

with open("data.json", "r", encoding="utf-8-sig") as f:
    global_data = json.load(f)

with open("cookies.json", "r", encoding="utf-8-sig") as f:
    cookies = json.load(f)

with open("preload.json", "r", encoding="utf-8-sig") as f:
    preloads = json.load(f)

async def main():
    async with AsyncSession(headers={
        "Host": "jwgl.lsu.edu.cn",
        "User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:155.0) Gecko/20100101 Firefox/155.0",
        "Accept": "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
        "Accept-Language": "zh-CN,zh;q=0.9,zh-TW;q=0.8,zh-HK;q=0.7,en-US;q=0.6,en;q=0.5",
        "Accept-Encoding": "gzip, deflate, br, zstd",
        "Connection": "keep-alive",
        "Upgrade-Insecure-Requests": "1",
        "Sec-Fetch-Dest": "document",
        "Sec-Fetch-Mode": "navigate",
        "Sec-Fetch-Site": "none",
        "Sec-Fetch-User": "?1",
        "Priority": "u=0, i"
    }, cookies=cookies) as session:
        await submit_courses(session, preloads, global_data['code'])


async def submit_courses(session, courses, code):
    url = f'https://jwgl.lsu.edu.cn/jwglxt/xsxk/zzxkyzbjk_xkBcZyZzxkYzb.html?gnmkdm={code}'
    gate = asyncio.Lock()
    loop = asyncio.get_running_loop()
    last_start = float('-inf')
    stop_reason = ''

    async def submit(course):
        nonlocal last_start, stop_reason
        interval = initial_delay
        while True:
            # 只在安排发送时间时加锁，等待服务器响应时让其他课程继续。
            async with gate:
                await asyncio.sleep(max(0, last_start + interval - loop.time()))
                if stop_reason:
                    return stop_reason
                last_start = loop.time()

            try:
                response = await session.post(url, data=course['post_data'], timeout=20)
                if response.status_code in (401, 403, 429):
                    stop_reason = f'HTTP {response.status_code}，已停止继续提交'
                    return stop_reason
                response.raise_for_status()
                data = response.json()
                if str(data['flag']) == '1':
                    return '选课成功'
            except Exception as exc:
                return f'提交结果未确认，请到教务系统核对（{exc}）'
            print(f"{course['name']}：{data}，等待重试", flush=True)
            interval = retry_delay

    async def worker(course):
        result = await submit(course)
        message = f"{course['name']}：{result}"
        header.append(message)
        print(message, flush=True)

    seen = set()
    async with asyncio.TaskGroup() as group:
        for course in courses:
            payload = json.dumps(course['post_data'], sort_keys=True)
            if payload not in seen:
                seen.add(payload)
                group.create_task(worker(course))

if __name__ == '__main__':
    asyncio.run(main())
