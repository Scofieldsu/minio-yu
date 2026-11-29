//go:build (windows || darwin) && !notray

package tray

import (
	"github.com/getlantern/systray"
)

// Run 启动系统托盘（阻塞）。onReady 回调在托盘就绪后执行，
// openConsole/openManager/quit 分别返回可等待的通道，点击时有信号。
func Run(onReady func(openConsole, openManager, quit func() <-chan struct{})) {
	systray.Run(func() {
		systray.SetTitle("MinIO Yu")
		systray.SetTooltip("MinIO Yu Console")
		mConsole := systray.AddMenuItem("打开控制台", "")
		mManager := systray.AddMenuItem("管理器", "")
		systray.AddSeparator()
		mQuit := systray.AddMenuItem("退出", "")
		onReady(
			func() <-chan struct{} { return mConsole.ClickedCh },
			func() <-chan struct{} { return mManager.ClickedCh },
			func() <-chan struct{} { return mQuit.ClickedCh },
		)
	}, func() {})
}

// Quit 退出托盘。
func Quit() { systray.Quit() }

