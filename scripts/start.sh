#!/bin/sh
# macOS / Linux 启动脚本：补上执行权限、去除 macOS 下载隔离标记后运行
cd "$(dirname "$0")" || exit 1
chmod +x ./lsu-course 2>/dev/null
[ "$(uname)" = "Darwin" ] && xattr -d com.apple.quarantine ./lsu-course 2>/dev/null
exec ./lsu-course "$@"
