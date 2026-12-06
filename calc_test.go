package main

import (
	"math"
	"strings"
	"testing"
)

func TestCalc(t *testing.T) {
	cases := []struct {
		s   string
		v   float64
		deg bool
	}{{"12 + 3.4 * 5 / 6 + (7+8)", 29.833333333333, false}, {"(1200-240)/1200*100", 80, false}, {"sin(30)+cos(60)", 1, true}, {"2^3^2", 512, false}, {"-2^2", -4, false}, {"(-2)^2", 4, false}, {"100*25%", 25, false}, {"sqrt(16)+log(100)", 6, false}, {"5!", 120, false}, {"2+3*4", 14, false}, {"2+3+4*5", 25, false}, {"2.5e-3+1", 1.0025, false}, {"Pi", math.Pi, false}, {"Ans*2", 14, false}}
	for _, c := range cases {
		v, s, e := evaluate(c.s, c.deg, 7)
		if e != nil || math.Abs(v-c.v) > 1e-10 {
			t.Errorf("%s: %v %v %v", c.s, v, s, e)
		}
	}
	_, s, _ := evaluate("12+3.4*5/6+(7+8)", false, 0)
	if !strings.Contains(s[1], "7 + 8 = 15") {
		t.Error(s)
	}
	for _, c := range []string{"1/0", "sqrt(-1)", "2+", "foo(2)", "1e", "(1+2"} {
		if _, _, e := evaluate(c, false, 0); e == nil {
			t.Error(c)
		}
	}
}

func TestSourceColors(t *testing.T) {
	d, e := evaluateDetailed("12 + 3.4 * 5 / 6 + (7+8)", false, 0)
	if e != nil {
		t.Fatal(e)
	}
	r := []rune(d.Source)
	c := sourceColors(d)
	if len(r) != len(c) {
		t.Fatal(c)
	}
	for _, s := range d.Steps {
		if s.Start < 0 || s.End > len(r) || s.Start >= s.End {
			t.Fatalf("bad span %+v", s)
		}
	}
	if c[strings.Index(d.Source, "7+8")] != 1 || c[strings.Index(d.Source, "3.4")] != 3 {
		t.Fatalf("colors %v", c)
	}
	d, e = evaluateDetailed("2*3+2*3", false, 0)
	if e != nil {
		t.Fatal(e)
	}
	c = sourceColors(d)
	if c[0] != 1 || c[4] != 2 || c[3] != 3 {
		t.Fatalf("duplicate expression colors %v", c)
	}
	d, e = evaluateDetailed(" 2 × 3 + π ", false, 0)
	if e != nil || d.Source != "2 * 3 + pi" {
		t.Fatalf("normalization %+v %v", d, e)
	}
}
