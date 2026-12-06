package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
)

type node struct {
	op, raw    string
	a, b       *node
	args       []*node
	value      float64
	done       bool
	start, end int
}

type CalcStep struct {
	Index      int
	Kind       string
	TargetExpr string
	BeforeExpr string
	AfterExpr  string
	Result     float64
	Start, End int
}

type EvalDetail struct {
	Normalized string
	Source     string
	Steps      []CalcStep
	Result     float64
}

func num(v float64) string {
	if v == 0 {
		return "0"
	}
	return strconv.FormatFloat(v, 'g', 15, 64)
}
func (n *node) show() string {
	if n.done {
		if n.value < 0 {
			return "(" + num(n.value) + ")"
		}
		return num(n.value)
	}
	switch n.op {
	case "lit", "const":
		return n.raw
	case "group":
		return "(" + n.a.show() + ")"
	case "neg":
		return "-" + n.a.show()
	case "pos":
		return "+" + n.a.show()
	case "%", "!":
		return n.a.show() + n.op
	case "fn":
		var s []string
		for _, a := range n.args {
			s = append(s, a.show())
		}
		return n.raw + "(" + strings.Join(s, ", ") + ")"
	default:
		return n.a.show() + " " + n.op + " " + n.b.show()
	}
}

type parser struct {
	s     []rune
	i     int
	depth int
	count int
}

func normalizeInput(input string) string {
	return strings.NewReplacer("×", "*", "÷", "/", "−", "-", "π", "pi", "√", "sqrt", "**", "^").Replace(strings.TrimSpace(input))
}

func (p *parser) ws() {
	for p.i < len(p.s) && unicode.IsSpace(p.s[p.i]) {
		p.i++
	}
}
func (p *parser) peek() rune {
	p.ws()
	if p.i == len(p.s) {
		return 0
	}
	return p.s[p.i]
}
func (p *parser) take(c rune) bool {
	if p.peek() == c && c != 0 {
		p.i++
		return true
	}
	return false
}
func (p *parser) fail(s string) { panic(fmt.Errorf("%s (위치 %d)", s, p.i+1)) }
func (p *parser) expr(min int) *node {
	p.depth++
	defer func() { p.depth-- }()
	p.count++
	if p.depth > 120 || p.count > 600 {
		p.fail("수식이 너무 복잡합니다")
	}
	var a *node
	c := p.peek()
	start := p.i
	if c == '+' || c == '-' {
		p.i++
		op := "pos"
		if c == '-' {
			op = "neg"
		}
		child := p.expr(30)
		a = &node{op: op, a: child, start: start, end: child.end}
	} else {
		a = p.atom()
	}
	for {
		c = p.peek()
		if c == '%' || c == '!' {
			if 50 < min {
				break
			}
			p.i++
			a = &node{op: string(c), a: a, start: a.start, end: p.i}
			continue
		}
		prec := 0
		switch c {
		case '+', '-':
			prec = 10
		case '*', '/':
			prec = 20
		case '^':
			prec = 40
		}
		if prec == 0 || prec < min {
			break
		}
		p.i++
		next := prec + 1
		if c == '^' {
			next = prec
		}
		b := p.expr(next)
		a = &node{op: string(c), a: a, b: b, start: a.start, end: b.end}
	}
	return a
}
func (p *parser) atom() *node {
	c := p.peek()
	start := p.i
	if p.take('(') {
		a := p.expr(0)
		if !p.take(')') {
			p.fail("닫는 괄호가 필요합니다")
		}
		return &node{op: "group", a: a, start: start, end: p.i}
	}
	if unicode.IsLetter(c) {
		start := p.i
		for p.i < len(p.s) && (unicode.IsLetter(p.s[p.i]) || unicode.IsDigit(p.s[p.i])) {
			p.i++
		}
		raw := string(p.s[start:p.i])
		if p.take('(') {
			var args []*node
			if !p.take(')') {
				for {
					args = append(args, p.expr(0))
					if p.take(')') {
						break
					}
					if !p.take(',') {
						p.fail("쉼표 또는 닫는 괄호가 필요합니다")
					}
				}
			}
			return &node{op: "fn", raw: raw, args: args, start: start, end: p.i}
		}
		return &node{op: "const", raw: raw, start: start, end: start + len([]rune(raw))}
	}
	if unicode.IsDigit(c) || c == '.' {
		start := p.i
		for p.i < len(p.s) && (p.s[p.i] >= '0' && p.s[p.i] <= '9' || p.s[p.i] == '.') {
			p.i++
		}
		if p.i < len(p.s) && (p.s[p.i] == 'e' || p.s[p.i] == 'E') {
			p.i++
			if p.i < len(p.s) && (p.s[p.i] == '+' || p.s[p.i] == '-') {
				p.i++
			}
			for p.i < len(p.s) && p.s[p.i] >= '0' && p.s[p.i] <= '9' {
				p.i++
			}
		}
		raw := string(p.s[start:p.i])
		v, e := strconv.ParseFloat(raw, 64)
		if e != nil {
			p.fail("잘못된 숫자")
		}
		return &node{op: "lit", raw: raw, value: v, start: start, end: p.i}
	}
	p.fail("숫자, 함수 또는 괄호가 필요합니다")
	return nil
}

func evaluateDetailed(input string, deg bool, ans float64) (detail EvalDetail, err error) {
	defer func() {
		if x := recover(); x != nil {
			err = fmt.Errorf("%v", x)
		}
	}()
	input = normalizeInput(input)
	if len([]rune(input)) > 1600 {
		return EvalDetail{}, fmt.Errorf("수식이 너무 깁니다")
	}
	p := parser{s: []rune(input)}
	root := p.expr(0)
	if p.peek() != 0 {
		p.fail("지원하지 않는 문자 또는 연산자")
	}
	detail.Normalized = root.show()
	detail.Source = input
	var walk func(*node) float64
	step := func(n *node, v float64, before string, kind string) float64 {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			panic(fmt.Errorf("계산할 수 없는 값: %s", before))
		}
		beforeExpr := root.show()
		n.value = v
		n.done = true
		afterExpr := root.show()
		detail.Steps = append(detail.Steps, CalcStep{
			Index:      len(detail.Steps) + 1,
			Kind:       kind,
			TargetExpr: before,
			BeforeExpr: beforeExpr,
			AfterExpr:  afterExpr,
			Result:     v,
			Start:      n.start, End: n.end,
		})
		return v
	}
	var candidates func(*node, int, *[]candidate)
	candidates = func(n *node, bonus int, out *[]candidate) {
		if n == nil || n.done || n.op == "lit" {
			return
		}
		inc := 0
		if n.op == "group" || n.op == "fn" {
			inc = 100
		}
		ok := true
		children := append([]*node{n.a, n.b}, n.args...)
		for _, ch := range children {
			if ch != nil && !ch.done && ch.op != "lit" {
				ok = false
				candidates(ch, bonus+inc, out)
			}
		}
		if ok {
			pr := 0
			switch n.op {
			case "const":
				pr = 90
			case "group", "fn":
				pr = 80
			case "%", "!":
				pr = 60
			case "^":
				pr = 50
			case "neg", "pos":
				pr = 40
			case "*", "/":
				pr = 30
			default:
				pr = 20
			}
			*out = append(*out, candidate{n, bonus + pr})
		}
	}
	walk = func(n *node) float64 {
		if n == nil {
			return 0
		}
		if n.done || n.op == "lit" {
			return n.value
		}
		panic("internal error")
	}
	for !root.done && root.op != "lit" {
		var cs []candidate
		candidates(root, 0, &cs)
		if len(cs) == 0 {
			panic("계산 순서를 결정할 수 없습니다")
		}
		best := cs[0]
		for _, c := range cs[1:] {
			if c.priority > best.priority {
				best = c
			}
		}
		n := best.n
		before := n.show()
		a, b := walk(n.a), walk(n.b)
		var v float64
		kind := "계산"
		switch n.op {
		case "const":
			kind = "상수"
			switch strings.ToLower(n.raw) {
			case "pi":
				v = math.Pi
			case "e":
				v = math.E
			case "ans":
				v = ans
			default:
				panic(fmt.Errorf("알 수 없는 상수: %s", n.raw))
			}
		case "group":
			v = a
			kind = "괄호 정리"
		case "neg":
			v = -a
			kind = "부호"
		case "pos":
			v = a
			kind = "부호"
		case "%":
			v = a / 100
			kind = "백분율"
		case "!":
			if a < 0 || a > 170 || a != math.Trunc(a) {
				panic("팩토리얼은 0~170의 정수만 가능합니다")
			}
			v = 1
			for j := 2.; j <= a; j++ {
				v *= j
			}
			kind = "팩토리얼"
		case "+":
			v = a + b
			kind = "덧셈"
		case "-":
			v = a - b
			kind = "뺄셈"
		case "*":
			v = a * b
			kind = "곱셈"
		case "/":
			if b == 0 {
				panic("0으로 나눌 수 없습니다")
			}
			v = a / b
			kind = "나눗셈"
		case "^":
			v = math.Pow(a, b)
			kind = "거듭제곱"
		case "fn":
			kind = "함수"
			args := []float64{}
			for _, x := range n.args {
				args = append(args, walk(x))
			}
			v = fn(n.raw, args, deg)
		}
		step(n, v, before, kind)
	}
	detail.Result = root.value
	return detail, nil
}

func evaluate(input string, deg bool, ans float64) (result float64, steps []string, err error) {
	detail, err := evaluateDetailed(input, deg, ans)
	if err != nil {
		return 0, nil, err
	}
	steps = append(steps, "입력 : "+detail.Normalized)
	for _, st := range detail.Steps {
		steps = append(steps, fmt.Sprintf("%02d. %s : %s = %s\n    → %s", st.Index, st.Kind, st.TargetExpr, num(st.Result), st.AfterExpr))
	}
	steps = append(steps, "", "최종 결과 = "+num(detail.Result))
	return detail.Result, steps, nil
}

type candidate struct {
	n        *node
	priority int
}

func fn(name string, a []float64, deg bool) float64 {
	n := strings.ToLower(name)
	need := 1
	switch n {
	case "pow", "mod", "atan2", "min", "max":
		need = 2
	}
	if len(a) != need {
		panic(fmt.Errorf("%s 함수는 인수 %d개가 필요합니다", name, need))
	}
	x := a[0]
	rad := x
	if deg {
		rad = x * math.Pi / 180
	}
	out := func(v float64) float64 {
		if deg {
			return v * 180 / math.Pi
		}
		return v
	}
	switch n {
	case "sin":
		return math.Sin(rad)
	case "cos":
		return math.Cos(rad)
	case "tan":
		if math.Abs(math.Cos(rad)) < 1e-15 {
			panic("tan 함수의 정의역 오류")
		}
		return math.Tan(rad)
	case "asin", "arcsin":
		return out(math.Asin(x))
	case "acos", "arccos":
		return out(math.Acos(x))
	case "atan", "arctan":
		return out(math.Atan(x))
	case "sqrt":
		return math.Sqrt(x)
	case "abs":
		return math.Abs(x)
	case "ln":
		return math.Log(x)
	case "log", "log10":
		return math.Log10(x)
	case "log2":
		return math.Log2(x)
	case "exp":
		return math.Exp(x)
	case "floor":
		return math.Floor(x)
	case "ceil":
		return math.Ceil(x)
	case "round":
		return math.Round(x)
	case "pow":
		return math.Pow(x, a[1])
	case "mod":
		return math.Mod(x, a[1])
	case "min":
		return math.Min(x, a[1])
	case "max":
		return math.Max(x, a[1])
	case "atan2":
		return out(math.Atan2(x, a[1]))
	}
	panic(fmt.Errorf("지원하지 않는 함수: %s", name))
}

// sourceColors assigns each original rune to the earliest operation consuming it.
// Nested steps retain their color; later steps highlight the remaining operands/operators.
func sourceColors(d EvalDetail) []int {
	r := []rune(d.Source)
	colors := make([]int, len(r))
	for _, st := range d.Steps {
		for i := st.Start; i < st.End && i < len(r); i++ {
			if i >= 0 && colors[i] == 0 && !unicode.IsSpace(r[i]) {
				colors[i] = st.Index
			}
		}
	}
	return colors
}
