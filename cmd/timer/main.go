//go:build windows

package main

import (
	"encoding/binary"
	"fmt"

	"github.com/killedjun/focus-timer/assets"
	"github.com/killedjun/focus-timer/internal/ipc"
	"github.com/killedjun/focus-timer/internal/store"
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

//go:generate go run ../../scripts/winres -root ../..

const (
	sessionLength   = 25 * time.Minute
	wmDestroy       = 0x0002
	wmCommand       = 0x0111
	wmTimer         = 0x0113
	wmSetFont       = 0x0030
	wsChild         = 0x40000000
	wsVisible       = 0x10000000
	wsTabStop       = 0x00010000
	startID         = 101
	pauseID         = 102
	resetID         = 103
	displayID       = 104
	timerID         = 1
	statsID         = 105
	trayMessage     = 0x8001
	restoreID       = 201
	exitID          = 202
	guardianID      = 106
	guardianMessage = 0x8002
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
	shell32          = syscall.NewLazyDLL("shell32.dll")
	shellNotifyIcon  = shell32.NewProc("Shell_NotifyIconW")
	createIcon       = user32.NewProc("CreateIconFromResourceEx")
	destroyIcon      = user32.NewProc("DestroyIcon")
	setForeground    = user32.NewProc("SetForegroundWindow")
	createPopupMenu  = user32.NewProc("CreatePopupMenu")
	appendMenu       = user32.NewProc("AppendMenuW")
	trackPopupMenu   = user32.NewProc("TrackPopupMenu")
	destroyMenu      = user32.NewProc("DestroyMenu")
	getCursorPos     = user32.NewProc("GetCursorPos")
	destroyWindow    = user32.NewProc("DestroyWindow")
	createMutex      = kernel32.NewProc("CreateMutexW")
	closeHandle      = kernel32.NewProc("CloseHandle")
	findWindow       = user32.NewProc("FindWindowW")
	registerMessage  = user32.NewProc("RegisterWindowMessageW")
	tray             notifyIconData
	icon             uintptr
	taskbarCreated   uintptr
	savePath         string
	statistics       store.Saves
	guardianLabel    uintptr
	guardianUpdates  = make(chan string, 1)
	postMessage      = user32.NewProc("PostMessageW")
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

func guardianText(path string, total int) string {
	response, err := ipc.Call(path, "status")
	if err != nil {
		return fmt.Sprintf("守护：未连接  累计番茄：%d", total)
	}
	return fmt.Sprintf("守护：已连接  累计番茄：%d", response.Total)
}

func sendGuardian(action string) {
	go func() {
		if path, err := ipc.PortPath(); err == nil {
			_, _ = ipc.Call(path, action)
		}
	}()
}

func monitorGuardian(window uintptr, stop <-chan struct{}, done chan<- struct{}) {
	defer close(done)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	path, _ := ipc.PortPath()
	for {
		saves, _ := store.Load(savePath)
		label := guardianText(path, saves.Total)
		select {
		case guardianUpdates <- label:
			postMessage.Call(window, guardianMessage, 0, 0)
		default:
		}
		select {
		case <-stop:
			return
		case <-ticker.C:
		}
	}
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

type notifyIconData struct {
	Size                uint32
	Window              uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, StateMask    uint32
	Info                [256]uint16
	Timeout             uint32
	InfoTitle           [64]uint16
	InfoFlags           uint32
	GUID                [16]byte
	BalloonIcon         uintptr
}

func showReport(window uintptr) {
	s, err := store.Load(savePath)
	if err != nil {
		messageBox.Call(window, uintptr(unsafe.Pointer(utf16(err.Error()))), uintptr(unsafe.Pointer(utf16("存档错误"))), 0x10)
		return
	}
	statistics = s
	messageBox.Call(window, uintptr(unsafe.Pointer(utf16(statistics.Report(time.Now())))), uintptr(unsafe.Pointer(utf16("FocusTimer 统计报表"))), 0x40)
}

func restoreWindow(window uintptr) {
	showWindow.Call(window, 9)
	setForeground.Call(window)
}

func trayMenu(window uintptr) {
	menu, _, _ := createPopupMenu.Call()
	if menu == 0 {
		return
	}
	defer destroyMenu.Call(menu)
	for _, entry := range []struct {
		id    uintptr
		title string
	}{{restoreID, "显示窗口"}, {statsID, "统计报表"}, {exitID, "退出"}} {
		appendMenu.Call(menu, 0, entry.id, uintptr(unsafe.Pointer(utf16(entry.title))))
	}
	var pos point
	getCursorPos.Call(uintptr(unsafe.Pointer(&pos)))
	setForeground.Call(window)
	command, _, _ := trackPopupMenu.Call(menu, 0x0102, uintptr(pos.x), uintptr(pos.y), 0, window, 0)
	switch command {
	case restoreID:
		restoreWindow(window)
	case statsID:
		showReport(window)
	case exitID:
		destroyWindow.Call(window)
	}
}

func recordFinished(path string, at time.Time) (store.Saves, error) {
	return store.Complete(path, at)
}

func finish(window uintptr) {
	sendGuardian("pause")
	killTimer.Call(window, timerID)
	s, err := recordFinished(savePath, time.Now())
	if err != nil {
		messageBox.Call(window, uintptr(unsafe.Pointer(utf16("本次完成未能存档："+err.Error()))), uintptr(unsafe.Pointer(utf16("FocusTimer 存档错误"))), 0x10)
	} else {
		statistics = s
	}
	render()
	messageBox.Call(window, uintptr(unsafe.Pointer(utf16("25 分钟专注结束，休息一下吧！"))),
		uintptr(unsafe.Pointer(utf16("FocusTimer"))), 0x40)
}

func windowProc(window uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	if taskbarCreated != 0 && uintptr(msg) == taskbarCreated {
		shellNotifyIcon.Call(0, uintptr(unsafe.Pointer(&tray)))
		return 0
	}
	switch msg {
	case guardianMessage:
		select {
		case label := <-guardianUpdates:
			setWindowText.Call(guardianLabel, uintptr(unsafe.Pointer(utf16(label))))
		default:
		}
		return 0
	case 0x0005:
		if wParam == 1 {
			showWindow.Call(window, 0)
		}
		return 0
	case trayMessage:
		switch lParam & 0xffff {
		case 0x0203:
			restoreWindow(window)
		case 0x0205:
			trayMenu(window)
		}
		return 0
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
				sendGuardian("resume")
			}
		case pauseID:
			sendGuardian("pause")
			killTimer.Call(window, timerID)
			if clock.pause(time.Now()) {
				finish(window)
			}
		case resetID:
			sendGuardian("pause")
			killTimer.Call(window, timerID)
			clock.reset()
		case statsID:
			showReport(window)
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
		shellNotifyIcon.Call(2, uintptr(unsafe.Pointer(&tray)))
		if icon != 0 {
			destroyIcon.Call(icon)
		}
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
	mutex, _, mutexErr := createMutex.Call(0, 0, uintptr(unsafe.Pointer(utf16("Local\\FocusTimer"))))
	if mutex == 0 {
		return fmt.Errorf("CreateMutexW: %w", mutexErr)
	}
	defer closeHandle.Call(mutex)
	if mutexErr == syscall.Errno(183) {
		existing, _, _ := findWindow.Call(uintptr(unsafe.Pointer(utf16("FocusTimerWindow"))), 0)
		if existing != 0 {
			restoreWindow(existing)
		}
		return nil
	}
	var err error
	savePath, err = store.Path()
	if err != nil {
		return err
	}
	statistics, err = store.Load(savePath)
	if err != nil {
		return err
	}
	if err := store.Save(savePath, statistics); err != nil {
		return err
	}
	if len(assets.Icon) < 22 {
		return fmt.Errorf("invalid embedded icon")
	}
	offset := int(binary.LittleEndian.Uint32(assets.Icon[18:22]))
	if offset < 22 || offset >= len(assets.Icon) {
		return fmt.Errorf("invalid icon offset")
	}
	icon, _, err = createIcon.Call(uintptr(unsafe.Pointer(&assets.Icon[offset])), uintptr(len(assets.Icon)-offset), 1, 0x00030000, 32, 32, 0)
	if icon == 0 {
		return fmt.Errorf("CreateIconFromResourceEx: %w", err)
	}
	instance, _, err := getModuleHandle.Call(0)
	if instance == 0 {
		return fmt.Errorf("GetModuleHandleW: %w", err)
	}
	cursor, _, _ := loadCursor.Call(0, 32512)
	wc := windowClass{
		size: uint32(unsafe.Sizeof(windowClass{})), windowProc: syscall.NewCallback(windowProc),
		instance: instance, icon: icon, smallIcon: icon, cursor: cursor, background: 16, className: utf16("FocusTimerWindow"),
	}
	atom, _, err := registerClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 {
		return fmt.Errorf("RegisterClassExW: %w", err)
	}
	// 固定大小，保留标题栏、系统菜单和最小化按钮。
	window, _, err := createWindowEx.Call(0, uintptr(unsafe.Pointer(wc.className)),
		uintptr(unsafe.Pointer(utf16("FocusTimer"))), 0x00ca0000,
		0x80000000, 0x80000000, 360, 322, 0, 0, instance, 0)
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
	statsButton, err := control(window, instance, "BUTTON", "统计报表", wsTabStop, 26, 176, 292, 34, statsID)
	if err != nil {
		return err
	}
	guardianLabel, err = control(window, instance, "STATIC", fmt.Sprintf("守护：未连接  累计番茄：%d", statistics.Total), 1, 14, 224, 320, 26, guardianID)
	if err != nil {
		return err
	}
	stopMonitor, monitorDone := make(chan struct{}), make(chan struct{})
	go monitorGuardian(window, stopMonitor, monitorDone)
	defer func() { close(stopMonitor); <-monitorDone }()
	tray = notifyIconData{Size: uint32(unsafe.Sizeof(notifyIconData{})), Window: window, ID: 1, Flags: 1 | 2 | 4, Callback: trayMessage, Icon: icon}
	copy(tray.Tip[:], syscall.StringToUTF16("FocusTimer v0.3.0 — 双击显示，右键菜单"))
	added, _, _ := shellNotifyIcon.Call(0, uintptr(unsafe.Pointer(&tray)))
	if added == 0 {
		return fmt.Errorf("could not add tray icon")
	}
	taskbarCreated, _, _ = registerMessage.Call(uintptr(unsafe.Pointer(utf16("TaskbarCreated"))))
	for _, spec := range []struct {
		height   uintptr
		controls []uintptr
	}{{56, []uintptr{display}}, {18, []uintptr{startButton, pauseButton, resetButton, statsButton, guardianLabel}}} {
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
