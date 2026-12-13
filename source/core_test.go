package main

import "testing"

func TestChoose(t *testing.T) {
	s := defaults()
	cs := []candidate{{device: "DISPLAY1", description: "Capture", primary: true, readable: false}, {device: "DISPLAY1", description: "Any monitor", primary: true, readable: true, current: 15}, {device: "DISPLAY2", primary: false, readable: true, current: 17}}
	c, e := choose(cs, s)
	if e != nil || c.description != "Any monitor" {
		t.Fatal(c, e)
	}
	c, e = choose(cs[1:], s)
	if e != nil || c.description != "Any monitor" {
		t.Fatal(c, e)
	}
	s.Display = "DISPLAY2"
	c, e = choose(cs, s)
	if e != nil || c.device != "DISPLAY2" {
		t.Fatal(c, e)
	}
	s.Display = "primary"
	cs[0].readable = true
	if _, e = choose(cs, s); e == nil {
		t.Fatal("ambiguous selection accepted")
	}
	if _, e = choose(nil, s); e == nil {
		t.Fatal("missing target accepted")
	}
}
func TestToggle(t *testing.T) {
	s := defaults()
	for _, x := range []struct {
		current, want uint32
		mode          string
	}{{15, 17, "toggle"}, {17, 15, "toggle"}, {15, 15, "a"}, {17, 17, "b"}, {99, 15, "a"}} {
		v, e := nextInput(x.current, s, x.mode)
		if e != nil || v != x.want {
			t.Fatal(x, v, e)
		}
	}
	if _, e := nextInput(99, s, "toggle"); e == nil {
		t.Fatal("unknown input accepted")
	}
	s.A = 16
	s.B = 18
	v, e := nextInput(16, s, "toggle")
	if e != nil || v != 18 {
		t.Fatal(v, e)
	}
	s.B = s.A
	if s.validate() == nil {
		t.Fatal("same port accepted")
	}
}
