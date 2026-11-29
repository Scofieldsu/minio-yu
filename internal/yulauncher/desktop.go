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

package yulauncher

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/minio/minio/internal/yulauncher/process"
	"github.com/minio/minio/internal/yulauncher/service"
	"github.com/minio/minio/internal/yulauncher/tray"
)

const errTitle = "MinIO Yu"

// runDesktop 运行启动器并显示托盘；托盘“退出”或服务接管时结束。
func runDesktop(home string, echo io.Writer) int {
	a, err := NewApp(home, ModeDesktop, echo)
	if err != nil {
		showError(errTitle, err.Error())
		return 1
	}
	if err := a.Launch(); err != nil {
		var ar *AlreadyRunningError
		if errors.As(err, &ar) {
			openBrowser(ar.URL)
			return 0
		}
		showError(errTitle, err.Error())
		return 1
	}
	go func() {
		<-a.Done()
		tray.Quit()
	}()
	tray.Run(trayAdapter{a}, uiLang())
	a.RequestQuit()
	a.Shutdown()
	return 0
}

type trayAdapter struct{ a *App }

func (t trayAdapter) State() tray.State {
	st := tray.State{AutostartSupported: service.Supported(), Switching: t.a.switching.Load()}
	if !t.a.Initialized() {
		st.Phase = tray.PhaseUninitialized
		return st
	}
	switch t.a.mgr.Status().State {
	case process.StateStarting:
		st.Phase = tray.PhaseStarting
	case process.StateRunning:
		st.Phase = tray.PhaseRunning
	case process.StateStopping:
		st.Phase = tray.PhaseStopping
	case process.StateFailed:
		st.Phase = tray.PhaseFailed
	default:
		st.Phase = tray.PhaseStopped
	}
	if s, err := t.a.svc.Query(); err == nil {
		st.Autostart = s.Installed && s.Autostart
	}
	return st
}

func (t trayAdapter) OpenConsole() {
	if t.a.Initialized() {
		t.a.openURL(t.a.localURL())
	} else {
		t.a.openURL(t.a.localURL() + "#/setup")
	}
}

func (t trayAdapter) StartService() { t.report(t.a.Start()) }

func (t trayAdapter) StopService() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	t.report(t.a.Stop(ctx))
}

func (t trayAdapter) RestartService() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, err := t.a.Restart(ctx)
	t.report(err)
}

func (t trayAdapter) SetAutostart(enabled bool) {
	_, err := t.a.SetAutostart(enabled)
	if errors.Is(err, service.ErrElevationCancelled) {
		return
	}
	t.report(err)
}

func (t trayAdapter) Quit() { t.a.RequestQuit() }

func (t trayAdapter) report(err error) {
	if err != nil {
		showError(errTitle, err.Error())
	}
}
