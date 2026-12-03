//go:build windows

package main

import (
	"path/filepath"
	"testing"

	"github.com/killedjun/focus-timer/internal/store"
	"time"
	"unsafe"
)

func TestCountdown(t *testing.T) {
	now := time.Unix(1000, 0)
	c := countdown{left: sessionLength}
	if c.text() != "25:00" {
		t.Fatal(c.text())
	}
	c.start(now)
	c.start(now.Add(time.Second))
	if !c.deadline.Equal(now.Add(sessionLength)) {
		t.Fatal("重复开始改变截止时间")
	}
	if c.tick(now.Add(1500*time.Millisecond)) || c.text() != "24:59" {
		t.Fatalf("运行显示不正确：%s", c.text())
	}
	if c.pause(now.Add(2500*time.Millisecond)) || c.running {
		t.Fatal("暂停未保留计时状态")
	}
	left := c.left
	if c.tick(now.Add(time.Hour)) || c.left != left {
		t.Fatal("暂停后时间继续减少")
	}
	c.start(now.Add(time.Hour))
	if !c.deadline.Equal(now.Add(time.Hour).Add(left)) {
		t.Fatal("继续没有使用剩余时间")
	}
	if !c.tick(c.deadline) || c.running || c.text() != "00:00" {
		t.Fatal("归零未停止")
	}
	if c.tick(c.deadline.Add(time.Second)) {
		t.Fatal("重复触发归零提示")
	}
	c.start(now)
	if c.left != sessionLength || !c.running {
		t.Fatal("归零后不能启动下一轮")
	}
	c.reset()
	if c.running || c.text() != "25:00" {
		t.Fatal("重置失败")
	}
}

func TestDelayedTickAndPauseAtZero(t *testing.T) {
	now := time.Unix(1000, 0)
	c := countdown{left: sessionLength}
	c.start(now)
	if !c.pause(now.Add(sessionLength+time.Hour)) || c.left != 0 || c.running {
		t.Fatal("延迟消息导致负时间或漏掉归零")
	}
}

func TestZeroIncrementsAndWrites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "saves.json")
	if err := store.Save(path, store.Saves{Total: 7}); err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1000, 0)
	c := countdown{left: sessionLength}
	c.start(now)
	if !c.tick(now.Add(sessionLength)) {
		t.Fatal("not finished")
	}
	if _, err := recordFinished(path, now.Add(sessionLength)); err != nil {
		t.Fatal(err)
	}
	s, err := store.Load(path)
	if err != nil || s.Total != 8 || len(s.Sessions) != 1 {
		t.Fatal(s, err)
	}
	if c.tick(now.Add(sessionLength + time.Second)) {
		t.Fatal("duplicate completion")
	}
}

func TestGUIFallbackWithoutAgentPort(t *testing.T) {
	label := guardianText(filepath.Join(t.TempDir(), "agent.port"), 7)
	if label != "守护：未连接  累计番茄：7" {
		t.Fatal(label)
	}
}

func TestWin32Layouts(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) == 8 {
		if unsafe.Sizeof(windowClass{}) != 80 || unsafe.Sizeof(message{}) != 48 {
			t.Fatal("Win32 amd64 结构布局不正确")
		}
	}
}
