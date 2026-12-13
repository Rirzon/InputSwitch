package main

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

var createWindow = user.NewProc("CreateWindowExW")
var send = user.NewProc("SendMessageW")
var setText = user.NewProc("SetWindowTextW")
var getText = user.NewProc("GetWindowTextW")
var defWindow = user.NewProc("DefWindowProcW")
var quit = user.NewProc("PostQuitMessage")
var destroyWindow = user.NewProc("DestroyWindow")
var (
	window                                 uintptr
	targetCombo, aCombo, bCombo, modeCombo uintptr
	displays                               []string
	font                                   uintptr
)

type wndClass struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	MenuName, ClassName                *uint16
	IconSmall                          uintptr
}
type point struct{ X, Y int32 }
type winMsg struct {
	Hwnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             point
	Private        uint32
}

func addControl(class, text string, style uintptr, x, y, w, h, id uintptr) uintptr {
	v, _, _ := createWindow.Call(0, uintptr(unsafe.Pointer(wide(class))), uintptr(unsafe.Pointer(wide(text))), 0x50000000|style, x, y, w, h, window, id, 0, 0)
	if font != 0 {
		send.Call(v, 0x30, font, 1)
	}
	return v
}
func addCombo(c uintptr, label string) { send.Call(c, 0x143, 0, uintptr(unsafe.Pointer(wide(label)))) }
func selected(c uintptr) int           { r, _, _ := send.Call(c, 0x147, 0, 0); return int(r) }
func textOf(c uintptr) string {
	b := make([]uint16, 256)
	getText.Call(c, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	return fromUTF16(b)
}
func fromUTF16(b []uint16) string { return syscall.UTF16ToString(b) }
func codeOf(s string) (uint32, error) {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, " - "); i >= 0 {
		s = s[:i]
	}
	base := 10
	if strings.HasPrefix(strings.ToLower(s), "0x") {
		base = 16
		s = s[2:]
	}
	n, e := strconv.ParseUint(s, base, 16)
	if e != nil || n == 0 {
		return 0, fmt.Errorf("Enter an input code such as 0x0F or 0x11.")
	}
	return uint32(n), nil
}

var portValues = []struct {
	v    uint32
	name string
}{{0x0f, "DisplayPort 1"}, {0x10, "DisplayPort 2"}, {0x11, "HDMI 1"}, {0x12, "HDMI 2"}, {0x1b, "USB-C (common code)"}, {0x03, "DVI 1"}, {0x04, "DVI 2"}, {0x01, "VGA 1"}}

func fillPorts(c uintptr, value uint32) {
	idx := -1
	for i, p := range portValues {
		addCombo(c, fmt.Sprintf("0x%02X - %s", p.v, p.name))
		if value == p.v {
			idx = i
		}
	}
	if idx >= 0 {
		send.Call(c, 0x14e, uintptr(idx), 0)
	} else {
		setText.Call(c, uintptr(unsafe.Pointer(wide(fmt.Sprintf("0x%02X", value)))))
	}
}
func setupProc(h, msg, w, l uintptr) uintptr {
	switch msg {
	case 0x111:
		switch w & 0xffff {
		case 101:
			idx := selected(targetCombo)
			if idx < 0 || idx >= len(displays) {
				message("Select a display first.", 0x30)
				return 0
			}
			a, e := codeOf(textOf(aCombo))
			if e != nil {
				message(e.Error(), 0x30)
				return 0
			}
			b, e := codeOf(textOf(bCombo))
			if e != nil {
				message(e.Error(), 0x30)
				return 0
			}
			mode := "toggle"
			if selected(modeCombo) == 1 {
				mode = "a"
			} else if selected(modeCombo) == 2 {
				mode = "b"
			}
			s := settings{Display: displays[idx], A: a, B: b, Mode: mode}
			if e = save(s); e != nil {
				message(e.Error(), 0x30)
				return 0
			}
			destroyWindow.Call(h)
			return 0
		case 102:
			destroyWindow.Call(h)
			return 0
		case 103:
			probe()
			return 0
		}
	case 0x2:
		quit.Call(0)
		return 0
	}
	r, _, _ := defWindow.Call(h, msg, w, l)
	return r
}
func setup(s settings) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	inst, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	cursor, _, _ := user.NewProc("LoadCursorW").Call(0, 32512)
	name := wide("InputSwitchSetupWindow")
	wc := wndClass{Size: uint32(unsafe.Sizeof(wndClass{})), Proc: syscall.NewCallback(setupProc), Instance: inst, Cursor: cursor, Background: 16, ClassName: name}
	if r, _, e := user.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		message(fmt.Sprint("Settings initialization failed: ", e), 0x10)
		return
	}
	window, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(wide("InputSwitch Settings"))), 0x00CA0000, 0x80000000, 0x80000000, 510, 385, 0, 0, inst, 0)
	if window == 0 {
		message("Could not create Settings window.", 0x10)
		return
	}
	font, _, _ = syscall.NewLazyDLL("gdi32.dll").NewProc("GetStockObject").Call(17)
	addControl("STATIC", "Target display", 0, 20, 18, 450, 20, 0)
	targetCombo = addControl("COMBOBOX", "", 0x00210003, 20, 41, 462, 200, 0)
	displays = []string{"primary"}
	addCombo(targetCombo, "Automatic - current primary display (recommended)")
	sc := discover()
	seen := map[string]bool{}
	idx := 0
	for _, c := range sc.candidates {
		if !c.readable || seen[c.device] {
			continue
		}
		seen[c.device] = true
		label := c.device + " - " + c.description
		if c.primary {
			label += " (primary)"
		}
		displays = append(displays, c.device)
		addCombo(targetCombo, label)
		if strings.EqualFold(s.Display, c.device) {
			idx = len(displays) - 1
		}
	}
	sc.close()
	if s.Display != "primary" && idx == 0 {
		displays = append(displays, s.Display)
		addCombo(targetCombo, s.Display+" (not currently available)")
		idx = len(displays) - 1
	}
	send.Call(targetCombo, 0x14e, uintptr(idx), 0)
	addControl("STATIC", "Input A", 0, 20, 81, 450, 20, 0)
	aCombo = addControl("COMBOBOX", "", 0x00210002, 20, 104, 462, 200, 0)
	fillPorts(aCombo, s.A)
	addControl("STATIC", "Input B", 0, 20, 144, 450, 20, 0)
	bCombo = addControl("COMBOBOX", "", 0x00210002, 20, 167, 462, 200, 0)
	fillPorts(bCombo, s.B)
	addControl("STATIC", "Default action", 0, 20, 205, 450, 20, 0)
	modeCombo = addControl("COMBOBOX", "", 0x00210003, 20, 228, 462, 140, 0)
	for _, label := range []string{"Toggle A / B", "Select input A", "Select input B"} {
		addCombo(modeCombo, label)
	}
	modeIndex := 0
	if s.Mode == "a" {
		modeIndex = 1
	} else if s.Mode == "b" {
		modeIndex = 2
	}
	send.Call(modeCombo, 0x14e, uintptr(modeIndex), 0)
	addControl("STATIC", "Select a port or enter a custom hexadecimal code.", 0, 20, 266, 462, 22, 0)
	addControl("BUTTON", "Probe", 0x10000, 20, 296, 100, 30, 103)
	addControl("BUTTON", "Save", 0x10001, 268, 296, 100, 30, 101)
	addControl("BUTTON", "Cancel", 0x10000, 382, 296, 100, 30, 102)
	user.NewProc("ShowWindow").Call(window, 5)
	user.NewProc("UpdateWindow").Call(window)
	getMessage := user.NewProc("GetMessageW")
	translate := user.NewProc("TranslateMessage")
	dispatch := user.NewProc("DispatchMessageW")
	dialog := user.NewProc("IsDialogMessageW")
	var m winMsg
	for {
		r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		if r, _, _ := dialog.Call(window, uintptr(unsafe.Pointer(&m))); r == 0 {
			translate.Call(uintptr(unsafe.Pointer(&m)))
			dispatch.Call(uintptr(unsafe.Pointer(&m)))
		}
	}
	runtime.KeepAlive(name)
}
