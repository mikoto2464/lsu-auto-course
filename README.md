# 丽水学院选课启动器

Windows 启动器位于 [`launcher/LSU-Course-Concurrent.exe`](launcher/LSU-Course-Concurrent.exe)。在 GitHub 文件页点击 **Download raw file**，将 EXE 放入可写的文件夹后双击运行。

1. 首次使用时，按提示登录、选择轮次和课程。每选好一门，程序就会保存清单。
2. 再次启动时，按回车沿用清单，输入 `R` 重新选课，输入 `Q` 退出。
3. 核对课程和教学班后，输入 `Y` 正式提交。各门课依次错开至少 `0.1` 秒发起首次请求，重试共用 `0.5` 秒的发送间隔。某门收到成功响应后便停止该门任务，其他课程继续。按 `Ctrl+C` 可以停止程序。

## 本地数据

程序将 `data.json`、`cookies.json` 和 `preload.json` 保存在 EXE 同目录。它们分别包含明文登录凭据、登录会话和个人课程清单。分享启动器时只发送 EXE。

## 从源码运行

安装 Python 3.13、Node.js 和 `uv`，在仓库根目录运行：

```powershell
uv sync --frozen
uv run python course_app.py
```
