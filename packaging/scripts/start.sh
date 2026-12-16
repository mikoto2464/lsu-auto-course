#!/bin/sh
# macOS / Linux 启动脚本：去除下载隔离标记、补上执行权限后运行
cd "$(dirname "$0")" || exit 1
chmod +x ./lsu-course 2>/dev/null
[ "$(uname)" = "Darwin" ] && xattr -d com.apple.quarantine ./lsu-course 2>/dev/null
exec ./lsu-course "$@"
