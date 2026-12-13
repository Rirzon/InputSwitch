package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var user = syscall.NewLazyDLL("user32.dll")
var dx = syscall.NewLazyDLL("dxva2.dll")
var kernel = syscall.NewLazyDLL("kernel32.dll")
var enum = user.NewProc("EnumDisplayMonitors")
var info = user.NewProc("GetMonitorInfoW")
var number = dx.NewProc("GetNumberOfPhysicalMonitorsFromHMONITOR")
var physical = dx.NewProc("GetPhysicalMonitorsFromHMONITOR")
var destroy = dx.NewProc("DestroyPhysicalMonitors")
var get = dx.NewProc("GetVCPFeatureAndVCPFeatureReply")
var set = dx.NewProc("SetVCPFeature")
var msgbox = user.NewProc("MessageBoxW")

func wide(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func message(text string, flags uintptr) {
	msgbox.Call(0, uintptr(unsafe.Pointer(wide(text))), uintptr(unsafe.Pointer(wide("InputSwitch"))), flags)
}

type rect struct{ L, T, R, B int32 }
type monitorInfo struct {
	Size          uint32
	Monitor, Work rect
	Flags         uint32
	Device        [32]uint16
}
type physicalMonitor struct {
	Handle      uintptr
	Description [128]uint16
}
type scan struct {
	candidates []candidate
	opened     [][]physicalMonitor
	notes      []string
}

func (s *scan) close() {
	for _, p := range s.opened {
		destroy.Call(uintptr(len(p)), uintptr(unsafe.Pointer(&p[0])))
	}
}
func discover() *scan {
	s := &scan{}
	var handles []uintptr
	cb := syscall.NewCallback(func(h, dc, r, data uintptr) uintptr { handles = append(handles, h); return 1 })
	if r, _, e := enum.Call(0, 0, cb, 0); r == 0 {
		s.notes = append(s.notes, fmt.Sprint("Enumeration failed: ", e))
		return s
	}
	for _, h := range handles {
		m := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
		if r, _, _ := info.Call(h, uintptr(unsafe.Pointer(&m))); r == 0 {
			continue
		}
		device := syscall.UTF16ToString(m.Device[:])
		var n uint32
		if r, _, e := number.Call(h, uintptr(unsafe.Pointer(&n))); r == 0 || n == 0 || n > 64 {
			s.notes = append(s.notes, fmt.Sprintf("%s: no physical handles (%v)", device, e))
			continue
		}
		p := make([]physicalMonitor, n)
		if r, _, e := physical.Call(h, uintptr(n), uintptr(unsafe.Pointer(&p[0]))); r == 0 {
			s.notes = append(s.notes, fmt.Sprintf("%s: physical lookup failed (%v)", device, e))
			continue
		}
		s.opened = append(s.opened, p)
		for _, v := range p {
			c := candidate{handle: v.Handle, device: device, description: syscall.UTF16ToString(v.Description[:]), primary: m.Flags&1 != 0}
			var typ, maximum uint32
			r, _, e := get.Call(v.Handle, 0x60, uintptr(unsafe.Pointer(&typ)), uintptr(unsafe.Pointer(&c.current)), uintptr(unsafe.Pointer(&maximum)))
			c.readable = r != 0
			if !c.readable {
				c.failure = e.Error()
			}
			s.candidates = append(s.candidates, c)
		}
	}
	return s
}
func configPath() (string, error) {
	d := os.Getenv("LOCALAPPDATA")
	if d == "" {
		return "", fmt.Errorf("LOCALAPPDATA is not available")
	}
	return filepath.Join(d, "InputSwitch", "settings.json"), nil
}
func load() (settings, error) {
	s := defaults()
	p, e := configPath()
	if e != nil {
		return s, e
	}
	b, e := os.ReadFile(p)
	if os.IsNotExist(e) {
		return s, nil
	}
	if e != nil {
		return s, e
	}
	if e = json.Unmarshal(b, &s); e != nil {
		return s, e
	}
	return s, s.validate()
}
func save(s settings) error {
	if e := s.validate(); e != nil {
		return e
	}
	p, e := configPath()
	if e != nil {
		return e
	}
	if e = os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		return e
	}
	b, e := json.MarshalIndent(s, "", "  ")
	if e != nil {
		return e
	}
	return os.WriteFile(p, b, 0600)
}
func perform(s settings, mode string) (uint32, error) {
	if e := s.validate(); e != nil {
		return 0, e
	}
	var last error
	for i := 0; i < 3; i++ {
		sc := discover()
		c, e := choose(sc.candidates, s)
		if e == nil {
			var target uint32
			target, e = nextInput(c.current, s, mode)
			if e == nil {
				if target == c.current {
					sc.close()
					return target, nil
				}
				r, _, err := set.Call(c.handle, 0x60, uintptr(target))
				sc.close()
				if r != 0 {
					return target, nil
				}
				return 0, fmt.Errorf("Switch command failed: %v. Check the selected input and connection.", err)
			}
			sc.close()
			return 0, e
		}
		sc.close()
		last = e
		if i < 2 {
			time.Sleep(350 * time.Millisecond)
		}
	}
	return 0, last
}
func probe() {
	sc := discover()
	defer sc.close()
	lines := []string{"DDC/CI input scan (VCP 0x60)"}
	lines = append(lines, sc.notes...)
	for _, c := range sc.candidates {
		v := c.failure
		if c.readable {
			v = fmt.Sprintf("0x%02X", c.current)
		}
		lines = append(lines, fmt.Sprintf("%s | primary=%t | %s | %s", c.device, c.primary, c.description, v))
	}
	if len(sc.candidates) == 0 {
		lines = append(lines, "No physical monitors found.")
	}
	message(strings.Join(lines, "\r\n"), 0x40)
}
func lockedPerform(s settings, mode string) (uint32, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	mutex, _, e := kernel.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(wide("Local\\InputSwitch.Toggle"))))
	if mutex == 0 {
		return 0, fmt.Errorf("Could not create switch lock: %v", e)
	}
	defer kernel.NewProc("CloseHandle").Call(mutex)
	r, _, _ := kernel.NewProc("WaitForSingleObject").Call(mutex, 0)
	if r != 0 && r != 0x80 {
		return 0, fmt.Errorf("Another input operation is in progress.")
	}
	defer kernel.NewProc("ReleaseMutex").Call(mutex)
	return perform(s, mode)
}
func main() {
	if len(os.Args) > 1 && os.Args[1] == "scan-json" {
		scanJSON()
		return
	}
	if len(os.Args) == 6 && os.Args[1] == "switch" {
		switchJSON(os.Args[2:])
		return
	}
	mode := "toggle"
	if len(os.Args) > 2 {
		message("Usage: InputSwitch.exe [settings | probe | a | b | help]", 0x30)
		return
	}
	if len(os.Args) == 2 {
		mode = strings.ToLower(strings.TrimLeft(os.Args[1], "-"))
	}
	switch mode {
	case "probe":
		probe()
		return
	case "help":
		message("Run InputSwitch to switch inputs.\r\nsettings: configure the display and ports\r\nprobe: inspect monitors\r\na / b: select an input directly", 0x40)
		return
	}
	s, e := load()
	if mode == "settings" || mode == "setup" {
		if e != nil {
			message("Could not load settings. Showing defaults.\r\n"+e.Error(), 0x30)
			s = defaults()
		}
		setup(s)
		return
	}
	if e != nil {
		message(e.Error()+"\r\nOpen InputSwitch settings to repair the configuration.", 0x10)
		return
	}
	if mode != "a" && mode != "b" && mode != "toggle" {
		message("Unknown command. Use help.", 0x30)
		return
	}
	if len(os.Args) == 1 && s.Mode != "" {
		mode = s.Mode
	}
	if _, e = lockedPerform(s, mode); e != nil {
		message(e.Error(), 0x30)
	}
}
