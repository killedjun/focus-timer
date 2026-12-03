//go:build windows

package main

import (
	"fmt"
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

const (
	sessionLength = 25 * time.Minute
	wmDestroy     = 0x0002
	wmCommand     = 0x0111
	wmTimer       = 0x0113
	wmSetFont     = 0x0030
	wsChild       = 0x40000000
	wsVisible     = 0x10000000
	wsTabStop     = 0x00010000
	startID       = 101
	pauseID       = 102
	resetID       = 103
	displayID     = 104
	timerID       = 1
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	gdi32            = syscall.NewLazyDLL("gdi32.dll")
	registerClassEx  = user32.NewProc("RegisterClassExW")
	createWindowEx   = user32.NewProc("CreateWindowExW")
	defWindowProc    = user32.NewProc("DefWindowProcW")
	getMessage       = user32.NewProc("GetMessageW")
	translateMessage = user32.NewProc("TranslateMessage")
	dispatchMessage  = user32.NewProc("DispatchMessageW")
	isDialogMessage  = user32.NewProc("IsDialogMessageW")
	showWindow       = user32.NewProc("ShowWindow")
	updateWindow     = user32.NewProc("UpdateWindow")
	setWindowText    = user32.NewProc("SetWindowTextW")
	sendMessage      = user32.NewProc("SendMessageW")
	enableWindow     = user32.NewProc("EnableWindow")
	setTimer         = user32.NewProc("SetTimer")
	killTimer        = user32.NewProc("KillTimer")
	messageBox       = user32.NewProc("MessageBoxW")
	postQuitMessage  = user32.NewProc("PostQuitMessage")
	loadCursor       = user32.NewProc("LoadCursorW")
	getModuleHandle  = kernel32.NewProc("GetModuleHandleW")
	createFont       = gdi32.NewProc("CreateFontW")
	deleteObject     = gdi32.NewProc("DeleteObject")
	display          uintptr
	startButton      uintptr
	pauseButton      uintptr
	fonts            []uintptr
	clock            = countdown{left: sessionLength}
)

type countdown struct {
	left     time.Duration
	deadline time.Time
	running  bool
}

func (c *countdown) start(now time.Time) {
	if c.running {
		return
	}
	if c.left <= 0 {
		c.left = sessionLength
	}
	c.deadline = now.Add(c.left)
	c.running = true
}

func (c *countdown) tick(now time.Time) bool {
	if !c.running {
		return false
	}
	c.left = c.deadline.Sub(now)
	if c.left <= 0 {
		c.left = 0
		c.running = false
		return true
	}
	return false
}

func (c *countdown) pause(now time.Time) bool {
	finished := c.tick(now)
	c.running = false
	return finished
}

func (c *countdown) reset() {
	*c = countdown{left: sessionLength}
}

func (c *countdown) text() string {
	seconds := int((c.left + time.Second - 1) / time.Second)
	return fmt.Sprintf("%02d:%02d", seconds/60, seconds%60)
}

type windowClass struct {
	size       uint32
	style      uint32
	windowProc uintptr
	classExtra int32
	winExtra   int32
	instance   uintptr
	icon       uintptr
	cursor     uintptr
	background uintptr
	menuName   *uint16
	className  *uint16
	smallIcon  uintptr
}

type point struct{ x, y int32 }

type message struct {
	window  uintptr
	id      uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	point   point
	private uint32
}

func utf16(s string) *uint16 {
	return syscall.StringToUTF16Ptr(s)
}

func render() {
	setWindowText.Call(display, uintptr(unsafe.Pointer(utf16(clock.text()))))
	if clock.running {
		enableWindow.Call(startButton, 0)
		enableWindow.Call(pauseButton, 1)
	} else {
		enableWindow.Call(startButton, 1)
		enableWindow.Call(pauseButton, 0)
	}
}

func finish(window uintptr) {
	killTimer.Call(window, timerID)
	render()
	messageBox.Call(window, uintptr(unsafe.Pointer(utf16("25 分钟专注结束，休息一下吧！"))),
		uintptr(unsafe.Pointer(utf16("FocusTimer"))), 0x40)
}

func windowProc(window uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmCommand:
		if wParam>>16 != 0 { // 只处理 BN_CLICKED。
			break
		}
		switch wParam & 0xffff {
		case startID:
			if !clock.running {
				id, _, err := setTimer.Call(window, timerID, 100, 0)
				if id == 0 {
					messageBox.Call(window, uintptr(unsafe.Pointer(utf16("无法启动计时器："+err.Error()))),
						uintptr(unsafe.Pointer(utf16("FocusTimer"))), 0x10)
					return 0
				}
				clock.start(time.Now())
			}
		case pauseID:
			killTimer.Call(window, timerID)
			if clock.pause(time.Now()) {
				finish(window)
			}
		case resetID:
			killTimer.Call(window, timerID)
			clock.reset()
		}
		render()
		return 0
	case wmTimer:
		if wParam == timerID {
			if clock.tick(time.Now()) {
				finish(window)
			} else {
				render()
			}
		}
		return 0
	case wmDestroy:
		killTimer.Call(window, timerID)
		for _, font := range fonts {
			deleteObject.Call(font)
		}
		postQuitMessage.Call(0)
		return 0
	}
	result, _, _ := defWindowProc.Call(window, uintptr(msg), wParam, lParam)
	return result
}

func control(parent, instance uintptr, class, text string, style uintptr, x, y, w, h int, id uintptr) (uintptr, error) {
	window, _, err := createWindowEx.Call(0, uintptr(unsafe.Pointer(utf16(class))),
		uintptr(unsafe.Pointer(utf16(text))), wsChild|wsVisible|style,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h), parent, id, instance, 0)
	if window == 0 {
		return 0, fmt.Errorf("创建 %s 控件失败：%w", text, err)
	}
	return window, nil
}

func run() error {
	instance, _, err := getModuleHandle.Call(0)
	if instance == 0 {
		return fmt.Errorf("GetModuleHandleW: %w", err)
	}
	cursor, _, _ := loadCursor.Call(0, 32512)
	wc := windowClass{
		size: uint32(unsafe.Sizeof(windowClass{})), windowProc: syscall.NewCallback(windowProc),
		instance: instance, cursor: cursor, background: 16, className: utf16("FocusTimerWindow"),
	}
	atom, _, err := registerClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 {
		return fmt.Errorf("RegisterClassExW: %w", err)
	}
	// 固定大小，保留标题栏、系统菜单和最小化按钮。
	window, _, err := createWindowEx.Call(0, uintptr(unsafe.Pointer(wc.className)),
		uintptr(unsafe.Pointer(utf16("FocusTimer"))), 0x00ca0000,
		0x80000000, 0x80000000, 360, 230, 0, 0, instance, 0)
	if window == 0 {
		return fmt.Errorf("CreateWindowExW: %w", err)
	}
	display, err = control(window, instance, "STATIC", "25:00", 1, 20, 24, 304, 76, displayID)
	if err != nil {
		return err
	}
	startButton, err = control(window, instance, "BUTTON", "开始", wsTabStop, 26, 126, 88, 36, startID)
	if err != nil {
		return err
	}
	pauseButton, err = control(window, instance, "BUTTON", "暂停", wsTabStop, 128, 126, 88, 36, pauseID)
	if err != nil {
		return err
	}
	resetButton, err := control(window, instance, "BUTTON", "重置", wsTabStop, 230, 126, 88, 36, resetID)
	if err != nil {
		return err
	}
	for _, spec := range []struct {
		height   uintptr
		controls []uintptr
	}{{56, []uintptr{display}}, {18, []uintptr{startButton, pauseButton, resetButton}}} {
		font, _, _ := createFont.Call(spec.height, 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0,
			uintptr(unsafe.Pointer(utf16("Segoe UI"))))
		if font != 0 {
			fonts = append(fonts, font)
			for _, child := range spec.controls {
				sendMessage.Call(child, wmSetFont, font, 1)
			}
		}
	}
	render()
	showWindow.Call(window, 5)
	updateWindow.Call(window)
	var msg message
	for {
		result, _, err := getMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(result) == -1 {
			return fmt.Errorf("GetMessageW: %w", err)
		}
		if result == 0 {
			return nil
		}
		handled, _, _ := isDialogMessage.Call(window, uintptr(unsafe.Pointer(&msg)))
		if handled == 0 {
			translateMessage.Call(uintptr(unsafe.Pointer(&msg)))
			dispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
		}
	}
}

func main() {
	runtime.LockOSThread()
	if err := run(); err != nil {
		messageBox.Call(0, uintptr(unsafe.Pointer(utf16(err.Error()))),
			uintptr(unsafe.Pointer(utf16("FocusTimer 错误"))), 0x10)
		os.Exit(1)
	}
}
