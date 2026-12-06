package main

import (
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var u = syscall.NewLazyDLL("user32.dll")
var g = syscall.NewLazyDLL("gdi32.dll")
var k = syscall.NewLazyDLL("kernel32.dll")

//go:uintptrescapes
func call(d *syscall.LazyDLL, n string, a ...uintptr) uintptr {
	r, _, _ := d.NewProc(n).Call(a...)
	return r
}
func wide(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

//go:uintptrescapes
func send(h uintptr, m uint32, a, b uintptr) uintptr {
	return call(u, "SendMessageW", h, uintptr(m), a, b)
}
func set(h uintptr, s string) { p := wide(s); call(u, "SetWindowTextW", h, uintptr(unsafe.Pointer(p))) }
func get(h uintptr) string {
	n := call(u, "GetWindowTextLengthW", h)
	b := make([]uint16, n+1)
	call(u, "GetWindowTextW", h, uintptr(unsafe.Pointer(&b[0])), n+1)
	return syscall.UTF16ToString(b)
}
func alert(s string) {
	p, t := wide(s), wide("231 계산기 V1.2")
	call(u, "MessageBoxW", 0, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(t)), 0x10)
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
	size, style                         uint32
	proc                                uintptr
	clsExtra, wndExtra                  int32
	instance, icon, cursor, brush, menu uintptr
	class                               *uint16
	smallIcon                           uintptr
}
type charformat struct {
	size, mask, effects uint32
	height, offset      int32
	color               uint32
	charset, pitch      byte
	face                [32]uint16
}

var mainH, inputH, resultH, helpH, labelH, traceH, modeH, calcH, copyH, copyTraceH, clearH, exitH uintptr
var font, small, large, brush, instance uintptr
var richInput, richTrace bool
var last float64
var lastOK bool
var cachedTrace string
var editing bool

const (
	childStyle = 0x50000000
	tab        = 0x10000
	wmFont     = 0x30
	wmRedraw   = 0x0B
	emSetSel   = 0xB1
	emFormat   = 0x444
	emBg       = 0x443
	emLimit    = 0x435
)

func rgb(r, g, b uint32) uint32 { return r | (g << 8) | (b << 16) }

var palette = []uint32{0xB85A0D, 0x0E43A8, 0x397300, 0xA02D72, 0x3434B6, 0x827000, 0x77542E, 0x303080}
var neutral = rgb(30, 48, 64)
var bg = rgb(193, 219, 233)

func stepColor(i int) uint32 { return palette[(i-1)%len(palette)] }
func create(ex uintptr, class, text string, style, x, y, ww, hh, parent, id uintptr) uintptr {
	c, t := wide(class), wide(text)
	return call(u, "CreateWindowExW", ex, uintptr(unsafe.Pointer(c)), uintptr(unsafe.Pointer(t)), style, x, y, ww, hh, parent, id, instance, 0)
}
func child(class, text string, style, ex, id, ft uintptr) uintptr {
	h := create(ex, class, text, childStyle|style, 0, 0, 0, 0, mainH, id)
	if h != 0 {
		send(h, wmFont, ft, 1)
	}
	return h
}
func move(h uintptr, x, y, ww, hh int32) {
	if h == 0 {
		return
	}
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
	w, h := r.r, r.b
	move(inputH, 8, 8, w-16, 38)
	move(resultH, 8, 46, w-16, 36)
	move(helpH, 10, 86, w-20, 20)
	move(labelH, 10, 111, w-20, 20)
	move(traceH, 8, 132, w-16, h-178)
	y := h - 38
	move(modeH, 8, y, 66, 29)
	move(calcH, 78, y, 66, 29)
	move(copyH, 148, y, 88, 29)
	move(copyTraceH, 240, y, 88, 29)
	move(clearH, w-160, y, 74, 29)
	move(exitH, w-82, y, 74, 29)
}
func units(s string) int              { return len(utf16.Encode([]rune(s))) }
func selectRange(h uintptr, a, b int) { send(h, emSetSel, uintptr(a), uintptr(b)) }
func format(h uintptr, a, b int, color uint32, pt int, bold bool) {
	if a == b {
		return
	}
	selectRange(h, a, b)
	f := charformat{size: uint32(unsafe.Sizeof(charformat{})), mask: 0xC0000001, height: int32(pt * 20), color: color}
	if bold {
		f.effects = 1
	}
	send(h, emFormat, 1, uintptr(unsafe.Pointer(&f)))
}
func refresh(h uintptr) { send(h, wmRedraw, 1, 0); call(u, "InvalidateRect", h, 0, 1) }
func showInput(d EvalDetail) {
	if !richInput {
		return
	}
	editing = true
	defer func() { editing = false }()
	send(inputH, wmRedraw, 0, 0)
	set(inputH, d.Source)
	format(inputH, 0, units(d.Source), neutral, 14, false)
	r := []rune(d.Source)
	colors := sourceColors(d)
	for i := 0; i < len(r); {
		j := i + 1
		for j < len(r) && colors[j] == colors[i] {
			j++
		}
		if colors[i] > 0 {
			format(inputH, units(string(r[:i])), units(string(r[:j])), stepColor(colors[i]), 14, true)
		}
		i = j
	}
	selectRange(inputH, units(d.Source), units(d.Source))
	refresh(inputH)
}

type line struct {
	text  string
	color uint32
	bold  bool
}

func showTrace(lines []line) {
	var texts []string
	for _, l := range lines {
		texts = append(texts, l.text)
	}
	cachedTrace = strings.Join(texts, "\r\n")
	send(traceH, wmRedraw, 0, 0)
	if richTrace {
		set(traceH, strings.Join(texts, "\r\n"))
		pos := 0
		pt := 10
		if len(lines) > 13 {
			pt = 9
		}
		for _, l := range lines {
			end := pos + units(l.text)
			format(traceH, pos, end, l.color, pt, l.bold)
			pos = end + 1
		}
		selectRange(traceH, 0, 0)
		send(traceH, 0xB7, 0, 0)
	} else {
		set(traceH, cachedTrace)
		selectRange(traceH, 0, 0)
	}
	refresh(traceH)
}
func calculate() {
	s := strings.TrimSpace(get(inputH))
	if s == "" {
		return
	}
	d, e := evaluateDetailed(s, send(modeH, 0xF0, 0, 0) == 1, last)
	if e != nil {
		lastOK = false
		set(resultH, "오류: "+e.Error())
		showTrace([]line{{e.Error(), rgb(170, 0, 0), true}})
		return
	}
	last = d.Result
	lastOK = true
	set(resultH, "= "+num(last))
	showInput(d)
	lines := []line{}
	for _, st := range d.Steps {
		lines = append(lines, line{fmt.Sprintf("%02d. %s : %s = %s", st.Index, st.Kind, st.TargetExpr, num(st.Result)), stepColor(st.Index), false})
	}
	lines = append(lines, line{"최종 결과 = " + num(d.Result), neutral, true})
	showTrace(lines)
	call(u, "SetFocus", inputH)
	selectRange(inputH, units(get(inputH)), units(get(inputH)))
}
func clipboard(s string) bool {
	if s == "" || call(u, "OpenClipboard", mainH) == 0 {
		return false
	}
	defer call(u, "CloseClipboard")
	b, _ := syscall.UTF16FromString(s)
	mem := call(k, "GlobalAlloc", 2, uintptr(len(b)*2))
	if mem == 0 {
		return false
	}
	p := call(k, "GlobalLock", mem)
	if p == 0 {
		call(k, "GlobalFree", mem)
		return false
	}
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(p)), len(b)), b)
	call(k, "GlobalUnlock", mem)
	call(u, "EmptyClipboard")
	if call(u, "SetClipboardData", 13, mem) == 0 {
		call(k, "GlobalFree", mem)
		return false
	}
	return true
}
func clearAll() {
	editing = true
	set(inputH, "")
	set(resultH, "")
	set(traceH, "")
	editing = false
	cachedTrace = ""
	lastOK = false
	call(u, "SetFocus", inputH)
}
func wnd(h uintptr, m uint32, a, b uintptr) uintptr {
	switch m {
	case 5:
		if inputH != 0 {
			layout()
		}
		return 0
	case 0x24:
		if b != 0 {
			p := (*[5]point)(unsafe.Pointer(b))
			p[3] = point{560, 300}
		}
		return 0
	case 0x111:
		switch a & 0xFFFF {
		case 101:
			calculate()
		case 102:
			if lastOK && clipboard(num(last)) {
				set(helpH, "계산 결과가 복사되었습니다.")
			}
		case 103:
			if clipboard(cachedTrace) {
				set(helpH, "계산 과정이 복사되었습니다.")
			}
		case 104:
			clearAll()
		case 105:
			call(u, "DestroyWindow", h)
		case 106:
			if strings.TrimSpace(get(inputH)) != "" {
				calculate()
			}
		case 201:
			if !editing && a>>16 == 0x300 {
				lastOK = false
				cachedTrace = ""
				set(resultH, "")
				set(traceH, "")
			}
		}
		return 0
	case 0x133, 0x138:
		if b == resultH || (b == inputH && !richInput) {
			call(g, "SetBkColor", a, uintptr(bg))
			call(g, "SetTextColor", a, uintptr(neutral))
			return brush
		}
	case 2:
		call(u, "PostQuitMessage", 0)
		return 0
	}
	return call(u, "DefWindowProcW", h, uintptr(m), a, b)
}
func makeFont(size int32, weight uintptr) uintptr {
	p := wide("맑은 고딕")
	return call(g, "CreateFontW", uintptr(-size), 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(p)))
}
func main() {
	runtime.LockOSThread()
	defer func() {
		if e := recover(); e != nil {
			alert(fmt.Sprintf("프로그램 시작/실행 오류: %v", e))
		}
	}()
	instance = call(k, "GetModuleHandleW", 0)
	dll := wide("Msftedit.dll")
	rich := call(k, "LoadLibraryW", uintptr(unsafe.Pointer(dll))) != 0
	class := wide("Calculator231WindowV12")
	ico := call(u, "LoadIconW", instance, 1)
	if ico == 0 {
		ico = call(u, "LoadIconW", 0, 32512)
	}
	c := wc{style: 3, proc: syscall.NewCallback(wnd), instance: instance, icon: ico, smallIcon: ico, cursor: call(u, "LoadCursorW", 0, 32512), brush: 16, class: class}
	c.size = uint32(unsafe.Sizeof(c))
	if call(u, "RegisterClassExW", uintptr(unsafe.Pointer(&c))) == 0 {
		alert("윈도우 클래스 등록에 실패했습니다.")
		return
	}
	font = makeFont(15, 400)
	small = makeFont(13, 400)
	large = makeFont(20, 600)
	brush = call(g, "CreateSolidBrush", uintptr(bg))
	mainH = create(0, "Calculator231WindowV12", "231 계산기 V1.2  |  Made by Lee Sang IL", 0x00CF0000, 0x80000000, 0x80000000, 720, 470, 0, 0)
	if mainH == 0 {
		alert("계산기 창 생성에 실패했습니다.")
		return
	}
	if rich {
		inputH = child("RICHEDIT50W", "", tab|0x80, 0, 201, large)
		richInput = inputH != 0
	}
	if inputH == 0 {
		inputH = child("EDIT", "", tab|0x80, 0, 201, large)
	}
	if richInput {
		send(inputH, emBg, 0, uintptr(bg))
		send(inputH, emLimit, 0, 1600)
		send(inputH, 0x445, 0, 0x1)
	} else {
		send(inputH, 0xC5, 1600, 0)
	}
	resultH = child("STATIC", "", 0, 0, 202, large)
	helpH = child("STATIC", "수식을 입력하고 Enter  ·  계산 순서에 따라 원식과 풀이에 같은 색 표시", 0, 0, 203, small)
	labelH = child("STATIC", "단계별 계산 과정 (현재 수식)", 0, 0, 204, font)
	if rich {
		traceH = child("RICHEDIT50W", "", tab|0x200000|0x4|0x40|0x800, 0x200, 205, small)
		richTrace = traceH != 0
	}
	if traceH == 0 {
		traceH = child("EDIT", "", tab|0x200000|0x4|0x40|0x800, 0x200, 205, small)
	}
	if richTrace {
		send(traceH, emBg, 0, 0xFFFFFF)
		send(traceH, emLimit, 0, 0x7FFFFFFE)
	} else {
		send(traceH, 0xC5, 0x7FFFFFFE, 0)
	}
	modeH = child("BUTTON", "DEG", tab|3, 0, 106, font)
	calcH = child("BUTTON", "계산", tab, 0, 101, font)
	copyH = child("BUTTON", "결과 복사", tab, 0, 102, font)
	copyTraceH = child("BUTTON", "과정 복사", tab, 0, 103, font)
	clearH = child("BUTTON", "초기화", tab, 0, 104, font)
	exitH = child("BUTTON", "종료", tab, 0, 105, font)
	for _, h := range []uintptr{inputH, resultH, helpH, labelH, traceH, modeH, calcH, copyH, copyTraceH, clearH, exitH} {
		if h == 0 {
			alert("일부 화면 구성 요소를 생성하지 못했습니다.")
			return
		}
	}
	if !richInput || !richTrace {
		set(helpH, "색상 컨트롤을 사용할 수 없어 일반 텍스트 모드로 실행합니다.")
	}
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
		if m.message == 0x100 && m.wparam == 27 {
			clearAll()
			continue
		}
		if m.message == 0x100 && m.wparam == 65 && (m.hwnd == inputH || m.hwnd == traceH) && call(u, "GetKeyState", 17)&0x8000 != 0 {
			selectRange(m.hwnd, 0, -1)
			continue
		}
		call(u, "TranslateMessage", uintptr(unsafe.Pointer(&m)))
		call(u, "DispatchMessageW", uintptr(unsafe.Pointer(&m)))
	}
	for _, h := range []uintptr{font, small, large, brush} {
		call(g, "DeleteObject", h)
	}
}
