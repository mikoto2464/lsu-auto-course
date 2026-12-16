//go:build !windows

package main

func enableVirtualTerminal() bool { return true }

// launchedByDoubleClick macOS / Linux 的终端在程序退出后不会自动关闭，无需暂停。
func launchedByDoubleClick() bool { return false }

func legacyConsole() bool { return false }
