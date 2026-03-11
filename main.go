package main

import (
	"darkchess/game"
	"fmt"

	"os"

	"golang.org/x/sys/windows" // 仅Windows需要，其他平台需条件编译
)

// 防多开实现
func preventMultiInstance() bool {
	mutexName := "Local\\darkchess_game_lock198407"
	ptr, _ := windows.UTF16PtrFromString(mutexName)

	// 创建互斥体
	mutex, err := windows.CreateMutex(nil, false, ptr)
	if err != nil {
		return false
	}

	// 检查是否已存在实例
	ERROR_ALREADY_EXISTS := windows.ERROR_ALREADY_EXISTS
	if windows.GetLastError() == ERROR_ALREADY_EXISTS {
		windows.CloseHandle(mutex)
		return false // 已运行，拒绝启动
	}

	// 保存句柄防止被回收
	// 在Go中，我们不需要显式保存句柄，垃圾回收会处理
	return true
}

func main() {

	// 防多开检查
	if !preventMultiInstance() {
		fmt.Println("游戏已在运行中，无法启动多个实例。")
		os.Exit(0)
	}

	game.Main()
}
