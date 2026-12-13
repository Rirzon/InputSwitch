package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }
func scanJSON() {
	sc := discover()
	defer sc.close()
	out := []map[string]any{}
	for _, c := range sc.candidates {
		out = append(out, map[string]any{"device": c.device, "description": c.description, "primary": c.primary, "readable": c.readable, "input": c.current, "error": c.failure})
	}
	emit(map[string]any{"monitors": out, "notes": sc.notes})
}
func switchJSON(args []string) {
	a, e := codeOf(args[1])
	if e != nil {
		emit(map[string]any{"error": e.Error()})
		return
	}
	b, e := codeOf(args[2])
	if e != nil {
		emit(map[string]any{"error": e.Error()})
		return
	}
	s := settings{Display: args[0], A: a, B: b, Mode: args[3]}
	if e = s.validate(); e != nil {
		emit(map[string]any{"error": e.Error()})
		return
	}
	if s.Mode == "" {
		emit(map[string]any{"error": "Choose an action mode."})
		return
	}
	port, e := lockedPerform(s, s.Mode)
	if e != nil {
		emit(map[string]any{"error": e.Error()})
		return
	}
	emit(map[string]any{"port": port, "status": fmt.Sprintf("Input command accepted: 0x%02X", port)})
}
