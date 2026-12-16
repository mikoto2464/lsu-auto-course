"""PyInstaller 入口（打包时以脚本方式运行，不能使用相对导入）。"""

from lsu_course.cli import main

raise SystemExit(main())
