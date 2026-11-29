//go:build (!windows && !darwin) || notray

package tray

// Supported 表示当前构建是否包含托盘。
const Supported = false

// Run 在不支持托盘的平台上直接调用 onReady，并返回永不触发的通道。
func Run(onReady func(openConsole, openManager, quit func() <-chan struct{})) {
	never := func() <-chan struct{} { return nil }
	onReady(never, never, never)
}

// Quit 是空操作。
func Quit() {}
