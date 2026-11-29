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

package process

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

// LogHub 接收子进程输出：写入滚动日志文件、保留最近若干行、推送给订阅者。
type LogHub struct {
	mu       sync.Mutex
	path     string
	maxBytes int64
	backups  int
	file     *os.File
	size     int64
	partial  []byte
	ring     []string
	subs     map[chan string]struct{}
	echo     io.Writer // 前台运行时同时输出到控制台，可为 nil
}

const ringMax = 1000

// NewLogHub 打开（或创建）日志文件，超过 maxMB 时滚动，保留 backups 个旧文件。
func NewLogHub(path string, maxMB, backups int, echo io.Writer) (*LogHub, error) {
	if maxMB <= 0 {
		maxMB = 50
	}
	if backups <= 0 {
		backups = 5
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	h := &LogHub{path: path, maxBytes: int64(maxMB) << 20, backups: backups,
		subs: map[chan string]struct{}{}, echo: echo}
	if err := h.open(); err != nil {
		return nil, err
	}
	return h, nil
}

func (h *LogHub) open() error {
	f, err := os.OpenFile(h.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}
	h.file, h.size = f, st.Size()
	return nil
}

// Write 实现 io.Writer。按行拆分后推送给订阅者。
func (h *LogHub) Write(p []byte) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.echo != nil {
		h.echo.Write(p)
	}
	if h.size+int64(len(p)) > h.maxBytes {
		h.rotate()
	}
	if h.file != nil {
		n, _ := h.file.Write(p)
		h.size += int64(n)
	}
	data := append(h.partial, p...)
	for {
		i := bytes.IndexByte(data, '\n')
		if i < 0 {
			break
		}
		h.emit(string(bytes.TrimRight(data[:i], "\r")))
		data = data[i+1:]
	}
	h.partial = append([]byte(nil), data...)
	return len(p), nil
}

func (h *LogHub) emit(line string) {
	h.ring = append(h.ring, line)
	if len(h.ring) > ringMax {
		h.ring = append([]string(nil), h.ring[len(h.ring)-ringMax:]...)
	}
	for ch := range h.subs {
		select {
		case ch <- line:
		default: // 订阅者太慢就丢行，绝不阻塞 minio 的输出
		}
	}
}

func (h *LogHub) rotate() {
	if h.file != nil {
		h.file.Close()
	}
	for i := h.backups - 1; i >= 1; i-- {
		os.Rename(fmt.Sprintf("%s.%d", h.path, i), fmt.Sprintf("%s.%d", h.path, i+1))
	}
	os.Rename(h.path, h.path+".1")
	if err := h.open(); err != nil {
		h.file, _ = os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	}
	h.size = 0
}

// Recent 返回最近的日志行（拷贝）。
func (h *LogHub) Recent() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]string(nil), h.ring...)
}

// Subscribe 订阅新日志行，返回通道及取消函数。
func (h *LogHub) Subscribe() (<-chan string, func()) {
	ch := make(chan string, 256)
	h.mu.Lock()
	h.subs[ch] = struct{}{}
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		delete(h.subs, ch)
		h.mu.Unlock()
		close(ch)
	}
}

// Close 关闭日志文件。
func (h *LogHub) Close() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.file != nil {
		return h.file.Close()
	}
	return nil
}
