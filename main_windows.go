package main

import (
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var u = syscall.NewLazyDLL("user32.dll")
var g = syscall.NewLazyDLL("gdi32.dll")
var k = syscall.NewLazyDLL("kernel32.dll")

func call(d *syscall.LazyDLL, n string, a ...uintptr) uintptr {
	r, _, _ := d.NewProc(n).Call(a...)
	return r
}
func w(s string) uintptr { p, _ := syscall.UTF16PtrFromString(s); return uintptr(unsafe.Pointer(p)) }
func send(h uintptr, m uint32, a, b uintptr) uintptr {
	return call(u, "SendMessageW", h, uintptr(m), a, b)
}
func set(h uintptr, s string) { call(u, "SetWindowTextW", h, w(s)) }
func get(h uintptr) string {
	n := call(u, "GetWindowTextLengthW", h)
	buf := make([]uint16, n+1)
	call(u, "GetWindowTextW", h, uintptr(unsafe.Pointer(&buf[0])), n+1)
	return syscall.UTF16ToString(buf)
}

type point struct{ x, y int32 }
type rect struct{ l, t, r, b int32 }
type msg struct {
	hwnd           uintptr
	message        uint32
	wparam, lparam uintptr
	time           uint32
	pt             point
	private        uint32
}
type wc struct {
	size, style                                           uint32
	proc                                                  uintptr
	clsExtra, wndExtra                                    int32
	instance, icon, cursor, brush, menu, class, smallIcon uintptr
}

var mainH, inputH, resultH, helpH, labelH, traceH, modeH, calcH, copyH, copyTraceH, clearH, exitH uintptr
var font, large, brush uintptr
var last float64
var lastOK bool
var instance uintptr

const (
	wsChild          = 0x40000000
	wsVisible        = 0x10000000
	wsTab            = 0x10000
	wsVscroll        = 0x200000
	wmCommand        = 0x111
	wmSize           = 5
	wmDestroy        = 2
	wmCtlColorEdit   = 0x133
	wmCtlColorStatic = 0x138
	wmSetFont        = 0x30
)

func child(class, text string, style, ex, id uintptr) uintptr {
	h := call(u, "CreateWindowExW", ex, w(class), w(text), wsChild|wsVisible|style, 0, 0, 0, 0, mainH, id, instance, 0)
	send(h, wmSetFont, font, 1)
	return h
}
func move(h uintptr, x, y, ww, hh int32) {
	if ww < 1 {
		ww = 1
	}
	if hh < 1 {
		hh = 1
	}
	call(u, "MoveWindow", h, uintptr(x), uintptr(y), uintptr(ww), uintptr(hh), 1)
}
func layout() {
	var r rect
	call(u, "GetClientRect", mainH, uintptr(unsafe.Pointer(&r)))
	ww, hh := r.r, r.b
	move(inputH, 8, 8, ww-16, 37)
	move(resultH, 8, 45, ww-16, 45)
	move(helpH, 9, 96, ww-18, 24)
	move(labelH, 9, 127, ww-18, 22)
	move(traceH, 8, 150, ww-16, hh-197)
	y := hh - 39
	move(modeH, 9, y, 80, 29)
	move(calcH, 91, y, 64, 29)
	move(copyH, 160, y, 82, 29)
	move(copyTraceH, 247, y, 90, 29)
	move(clearH, ww-159, y, 74, 29)
	move(exitH, ww-79, y, 70, 29)
}
func calculate() {
	s := strings.TrimSpace(get(inputH))
	if s == "" {
		return
	}
	deg := send(modeH, 0xf0, 0, 0) == 1
	v, steps, err := evaluate(s, deg, last)
	if err != nil {
		lastOK = false
		set(resultH, "오류: "+err.Error())
		steps = append(steps, "", "오류: "+err.Error())
	} else {
		last = v
		lastOK = true
		set(resultH, "= "+num(v))
	}
	set(traceH, strings.ReplaceAll(strings.Join(steps, "\n"), "\n", "\r\n"))
	send(traceH, 0xb1, 0, 0)
	send(traceH, 0xb7, 0, 0)
	call(u, "SetFocus", inputH)
	send(inputH, 0xb1, 0, ^uintptr(0))
}
func clipboard(s string) {
	if s == "" {
		return
	}
	if call(u, "OpenClipboard", mainH) == 0 {
		return
	}
	defer call(u, "CloseClipboard")
	call(u, "EmptyClipboard")
	b, _ := syscall.UTF16FromString(s)
	mem := call(k, "GlobalAlloc", 2, uintptr(len(b)*2))
	if mem == 0 {
		return
	}
	ptr := call(k, "GlobalLock", mem)
	if ptr == 0 {
		call(k, "GlobalFree", mem)
		return
	}
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(ptr)), len(b)), b)
	call(k, "GlobalUnlock", mem)
	if call(u, "SetClipboardData", 13, mem) == 0 {
		call(k, "GlobalFree", mem)
	}
}
func wnd(h uintptr, m uint32, a, b uintptr) uintptr {
	switch m {
	case wmSize:
		if inputH != 0 {
			layout()
		}
		return 0
	case 0x24:
		if b != 0 {
			p := (*[5]point)(unsafe.Pointer(b))
			p[3] = point{520, 320}
		}
		return 0
	case wmCommand:
		switch a & 0xffff {
		case 101:
			calculate()
		case 102:
			if lastOK {
				clipboard(num(last))
				set(helpH, "계산 결과가 복사되었습니다.")
			}
		case 103:
			clipboard(get(traceH))
			set(helpH, "계산 과정이 복사되었습니다.")
		case 104:
			set(inputH, "")
			set(resultH, "")
			set(traceH, "")
			lastOK = false
			call(u, "SetFocus", inputH)
		case 105:
			call(u, "DestroyWindow", h)
		case 106:
			if strings.TrimSpace(get(inputH)) != "" {
				calculate()
			}
		}
		return 0
	case wmCtlColorEdit, wmCtlColorStatic:
		if b == inputH || b == resultH {
			call(g, "SetBkColor", a, 0x00cdbd9b)
			call(g, "SetTextColor", a, 0x003b2b20)
			return brush
		}
	case wmDestroy:
		call(u, "PostQuitMessage", 0)
		return 0
	}
	return call(u, "DefWindowProcW", h, uintptr(m), a, b)
}
func makeFont(size int32, weight uintptr) uintptr {
	return call(g, "CreateFontW", uintptr(-size), 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 5, 0, w("맑은 고딕"))
}
func main() {
	runtime.LockOSThread()
	instance = call(k, "GetModuleHandleW", 0)
	class := "Calculator231Window"
	icon := call(u, "LoadIconW", 0, 32512)
	c := wc{style: 3, proc: syscall.NewCallback(wnd), instance: instance, icon: icon, smallIcon: icon, cursor: call(u, "LoadCursorW", 0, 32512), brush: 16, class: w(class)}
	c.size = uint32(unsafe.Sizeof(c))
	if call(u, "RegisterClassExW", uintptr(unsafe.Pointer(&c))) == 0 {
		return
	}
	font = makeFont(16, 400)
	large = makeFont(23, 600)
	brush = call(g, "CreateSolidBrush", 0x00cdbd9b)
	mainH = call(u, "CreateWindowExW", 0, w(class), w("231 계산기  |  Made by Lee Sang IL"), 0x00cf0000, 0x80000000, 0x80000000, 680, 430, 0, 0, instance, 0)
	if mainH == 0 {
		return
	}
	inputH = child("EDIT", "", wsTab|0x80, 0, 201)
	send(inputH, wmSetFont, large, 1)
	send(inputH, 0xc5, 1600, 0)
	resultH = child("STATIC", "", 0, 0, 202)
	send(resultH, wmSetFont, large, 1)
	helpH = child("STATIC", "수식을 입력하고 Enter...   예) 12 + 3.4 * 5 / 6 + (7+8) + sin(10) + Pi", 0, 0, 203)
	labelH = child("STATIC", "단계별 계산 과정 (현재 수식)", 0, 0, 204)
	traceH = child("EDIT", "", wsTab|wsVscroll|0x4|0x40|0x800|0x1000, 0x200, 205)
	send(traceH, 0xc5, 0x7ffffffe, 0)
	modeH = child("BUTTON", "DEG", wsTab|3, 0, 106)
	calcH = child("BUTTON", "계산", wsTab, 0, 101)
	copyH = child("BUTTON", "결과 복사", wsTab, 0, 102)
	copyTraceH = child("BUTTON", "과정 복사", wsTab, 0, 103)
	clearH = child("BUTTON", "초기화", wsTab, 0, 104)
	exitH = child("BUTTON", "종료", wsTab, 0, 105)
	layout()
	call(u, "ShowWindow", mainH, 5)
	call(u, "UpdateWindow", mainH)
	call(u, "SetFocus", inputH)
	var m msg
	for {
		r := int32(call(u, "GetMessageW", uintptr(unsafe.Pointer(&m)), 0, 0, 0))
		if r <= 0 {
			break
		}
		if m.message == 0x100 && m.wparam == 13 && (m.hwnd == inputH || m.hwnd == mainH) {
			calculate()
			continue
		}
		if m.message == 0x100 && m.wparam == 65 && (m.hwnd == inputH || m.hwnd == traceH) && call(u, "GetKeyState", 17)&0x8000 != 0 {
			send(m.hwnd, 0xb1, 0, ^uintptr(0))
			continue
		}
		if m.message == 0x100 && m.wparam == 27 {
			set(inputH, "")
			set(resultH, "")
			set(traceH, "")
			lastOK = false
			call(u, "SetFocus", inputH)
			continue
		}
		call(u, "TranslateMessage", uintptr(unsafe.Pointer(&m)))
		call(u, "DispatchMessageW", uintptr(unsafe.Pointer(&m)))
	}
	call(g, "DeleteObject", font)
	call(g, "DeleteObject", large)
	call(g, "DeleteObject", brush)
	_ = fmt.Sprint("")
}
