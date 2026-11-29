// Copyright (c) 2015-2026 MinIO, Inc.
//
// This file is part of MinIO Object Storage stack
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

package tray

import (
	_ "embed"
	"log"
	"sync"
	"time"

	"github.com/getlantern/systray"
	"golang.org/x/sys/windows"
)

//go:embed icon.ico
var icon []byte

const wmQuit = 0x0012

var procPostThreadMessage = windows.NewLazySystemDLL("user32.dll").NewProc("PostThreadMessageW")

var (
	mu            sync.Mutex
	ready         bool
	quitRequested bool
	loopThread    uint32
	loopDone      = make(chan struct{})
)

// Run 显示托盘并阻塞，直到 Quit 被调用。必须在主 goroutine 调用。
func Run(c Controller, lang string) {
	defer close(loopDone)
	mu.Lock()
	loopThread = windows.GetCurrentThreadId()
	q := quitRequested
	mu.Unlock()
	if q {
		return
	}
	go func() {
		select {
		case <-loopDone:
		case <-time.After(10 * time.Second):
			mu.Lock()
			r := ready
			mu.Unlock()
			if !r {
				log.Printf("[launcher] 无法在通知区域显示托盘图标（被系统拒绝），可在浏览器中管理服务")
			}
		}
	}()
	systray.Run(func() { onReady(c, textsFor(lang)) }, nil)
}

// Quit 关闭托盘，使 Run 返回。在托盘就绪前、或托盘图标创建失败时调用也有效。
func Quit() {
	mu.Lock()
	quitRequested = true
	r := ready
	mu.Unlock()
	if r {
		systray.Quit()
		return
	}
	// 托盘未就绪时 systray.Quit 不起作用（图标创建失败则永远不会就绪）：
	// 直接结束主线程的消息循环；循环可能还没开始，重试到 Run 返回为止
	go func() {
		for {
			mu.Lock()
			tid := loopThread
			mu.Unlock()
			if tid != 0 {
				procPostThreadMessage.Call(uintptr(tid), wmQuit, 0, 0)
			}
			select {
			case <-loopDone:
				return
			case <-time.After(300 * time.Millisecond):
			}
		}
	}()
}

func onReady(c Controller, t texts) {
	systray.SetIcon(icon)
	systray.SetTooltip(t.tooltip)

	mOpen := systray.AddMenuItem(t.open, "")
	systray.AddSeparator()
	mStatus := systray.AddMenuItem(t.status, "")
	mStatus.Disable()
	mStart := systray.AddMenuItem(t.start, "")
	mStop := systray.AddMenuItem(t.stop, "")
	mRestart := systray.AddMenuItem(t.restart, "")
	systray.AddSeparator()
	mAuto := systray.AddMenuItemCheckbox(t.autostart, "", false)
	systray.AddSeparator()
	mQuit := systray.AddMenuItem(t.quit, "")

	setEnabled := func(item *systray.MenuItem, on bool) {
		if on {
			item.Enable()
		} else {
			item.Disable()
		}
	}
	refresh := func() {
		st := c.State()
		label := t.phases[st.Phase]
		if st.Switching {
			label = t.switching
		}
		mStatus.SetTitle(t.status + label)
		idle := st.Phase == PhaseStopped || st.Phase == PhaseFailed
		live := st.Phase == PhaseRunning || st.Phase == PhaseStarting
		setEnabled(mStart, idle && !st.Switching)
		setEnabled(mStop, live && !st.Switching)
		setEnabled(mRestart, (live || idle) && !st.Switching)
		setEnabled(mAuto, st.AutostartSupported && st.Phase != PhaseUninitialized && !st.Switching)
		if st.Autostart {
			mAuto.Check()
		} else {
			mAuto.Uncheck()
		}
		systray.SetTooltip(t.tooltip + " - " + label)
	}
	refresh()

	mu.Lock()
	ready = true
	q := quitRequested
	mu.Unlock()
	if q {
		systray.Quit()
		return
	}

	go func() {
		tick := time.NewTicker(2 * time.Second)
		defer tick.Stop()
		for {
			select {
			case <-mOpen.ClickedCh:
				go c.OpenConsole()
			case <-mStart.ClickedCh:
				go c.StartService()
			case <-mStop.ClickedCh:
				go c.StopService()
			case <-mRestart.ClickedCh:
				go c.RestartService()
			case <-mAuto.ClickedCh:
				go c.SetAutostart(!mAuto.Checked())
			case <-mQuit.ClickedCh:
				c.Quit()
				return
			case <-tick.C:
				refresh()
			}
		}
	}()
}
