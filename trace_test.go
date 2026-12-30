package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestTrace(t *testing.T) {
	tests := []struct {
		name    string
		program string
		control string
		want    string // c for each byte of code and d for data
		notes   []string
	}{
		{"both sides of a branch", "\xF0\x01\x60\x60\x60", "entry 0x2000", "ccccd", nil},
		{"subroutine and jump", "\x20\x07\x20\x4C\x08\x20\xFF\x60\x60\xFF", "entry 0x2000", "ccccccdccd", nil},
		{"loop", "\xCA\xD0\xFD\x60\xEA", "entry 0x2000", "ccccd", nil},
		{"outside the file", "\x20\xEE\xFF\x4C\x00\x90\xEA", "entry 0x2000", "ccccccd", nil},
		{"break", "\x00\x01Bad\x00", "entry 0x2000", "cddddd", nil},
		{"only what's reached", "\x60\x60\x60", "entry 0x2001", "dcd", nil},
		{"table", "\x04\x20\x05\x20\x60\x60\x60", "entries 0x2000,2", "ddddccd", nil},
		{"table with stride", "\x06\x20\x01\x07\x20\x02\x60\x60\x60", "entries 0x2000,2,3", "ddddddccd", nil},
		{"indirect", "\x6C\x70\x00\x60", "entry 0x2000", "cccd", []string{"0x2000: jumps through"}},
		{"into data", "\xEA\xEA\x60", "entry 0x2000\ndata 0x2001,1", "cdd", []string{"0x2001: marked as data, but is reached from 0x2000"}},
		{"undefined", "\xEA\x02\x60", "entry 0x2000", "cdd", []string{"0x2001: undefined instruction &02, reached from 0x2000"}},
		{"65C02 instruction", "\x80\x01\x60\x60", "entry 0x2000", "ccdc", nil},
		{"65C02 instruction on a 6502", "\x80\x01\x60\x60", "cpu 6502\nentry 0x2000", "dddd", []string{"0x2000: undefined instruction &80, reached from an entry point"}},
		{"middle of an instruction", "\xF0\x01\xA9\x60\x60", "entry 0x2000", "ccccc", []string{"0x2003: "}},
		{"off the end", "\x60\xEA", "entry 0x2001", "dc", []string{"0x2001: runs off the end"}},
		{"cut short", "\xEA\x20\x00", "entry 0x2000", "cdd", []string{"0x2001: instruction overlaps"}},
		{"moved", "\x4C\x00\x09\x20\x04\x09\x60\x60\x60", "entry 0x2000\nreloc 0x2003,6,0x900", "ccccccccd", nil},
		{"no entries", "\x60\x60", "data 0x2000,1", "dc", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bin := writeFile(t, "in.bin", tt.program)
			c, err := parseControlFile(writeFile(t, "in.ctl", fmt.Sprintf("load %s\nbase 0x2000\n%s\n", bin, tt.control)))
			if err != nil {
				t.Fatal(err)
			}
			got := ""
			for _, b := range c.blocks {
				got += strings.Repeat(map[int]string{CODE: "c", DATA: "d"}[b[0].bytetype], len(b))
			}
			if got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
			if len(c.notes) != len(tt.notes) {
				t.Fatalf("got notes %q, want %q", c.notes, tt.notes)
			}
			for i, want := range tt.notes {
				if !strings.HasPrefix(c.notes[i], want) {
					t.Errorf("got note %q, want %q", c.notes[i], want)
				}
			}
		})
	}
}

func TestBadEntries(t *testing.T) {
	bin := writeFile(t, "in.bin", "\x60\x60\x60")
	for _, bad := range []string{"entry", "entry 0x1000", "entry 0x2000,1", "entries 0x2000", "entries 0x2000,2", "entries 0x2000,1,1"} {
		if _, err := parseControlFile(writeFile(t, "bad.ctl", fmt.Sprintf("load %s\nbase 0x2000\n%s\n", bin, bad))); err == nil {
			t.Errorf("%q: expected an error", bad)
		}
	}
}
