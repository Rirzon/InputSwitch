package main

import (
	"fmt"
	"strings"
)

type settings struct {
	Display string `json:"display"`
	A       uint32 `json:"port_a"`
	B       uint32 `json:"port_b"`
	Mode    string `json:"mode,omitempty"`
}
type candidate struct {
	handle              uintptr
	device, description string
	primary, readable   bool
	current             uint32
	failure             string
}

func defaults() settings { return settings{Display: "primary", A: 0x0f, B: 0x11, Mode: "toggle"} }
func (s settings) validate() error {
	if s.Mode != "" && s.Mode != "toggle" && s.Mode != "a" && s.Mode != "b" {
		return fmt.Errorf("Invalid action mode.")
	}
	if s.Display == "" || s.A == 0 || s.B == 0 || s.A > 65535 || s.B > 65535 || s.A == s.B {
		return fmt.Errorf("Choose a display and two different valid input codes (1-65535).")
	}
	return nil
}
func choose(cs []candidate, s settings) (candidate, error) {
	var matches []candidate
	for _, c := range cs {
		if !c.readable {
			continue
		}
		if (s.Display == "primary" && c.primary) || (s.Display != "primary" && strings.EqualFold(s.Display, c.device)) {
			matches = append(matches, c)
		}
	}
	if len(matches) == 0 {
		return candidate{}, fmt.Errorf("No readable DDC/CI monitor on %s. Check the connection and DDC/CI.", s.Display)
	}
	if len(matches) > 1 {
		return candidate{}, fmt.Errorf("More than one readable physical monitor on %s. No change made. Choose an independent display in Settings.", s.Display)
	}
	return matches[0], nil
}
func nextInput(current uint32, s settings, mode string) (uint32, error) {
	switch mode {
	case "a":
		return s.A, nil
	case "b":
		return s.B, nil
	case "toggle":
		if current == s.A {
			return s.B, nil
		}
		if current == s.B {
			return s.A, nil
		}
		return 0, fmt.Errorf("Current input 0x%X is not one of the configured ports. Check Settings or select an input directly.", current)
	}
	return 0, fmt.Errorf("Unknown mode")
}
