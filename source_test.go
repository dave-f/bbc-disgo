package main

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// Write out the source for a program, returning its lines without indents or blank lines
func sourceLines(t *testing.T, assembler string, program string, control string, comments []Comment) []string {
	t.Helper()
	bin := writeFile(t, "in.bin", program)
	c, err := parseControlFile(writeFile(t, "in.ctl", fmt.Sprintf("load %s\nbase 0x2000\ncpu 6502\n%s", bin, control)))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := writeSource(&out, assembler, c, []byte(program), comments); err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, l := range strings.Split(out.String(), "\n")[1:] {
		if l = strings.TrimSpace(l); l != "" {
			lines = append(lines, l)
		}
	}
	return lines
}

func TestWriteSource(t *testing.T) {
	tests := []struct {
		name    string
		program string
		control string
		want    []string
	}{
		{"labels", "\x20\x06\x20\xD0\xFB\x60\xA5\x70\x4C\xEE\xFF", "label 0xFFEE oswrch\nlabel 0x70 count\n", []string{
			"count = &70", "oswrch = &FFEE", "ORG &2000",
			".loc_2000", "JSR sub_2006", "BNE loc_2000", "RTS",
			".sub_2006", "LDA count", "JMP oswrch",
			`SAVE "in.bin", &2000, &200B, &2000`}},
		{"self modifying", "\x8D\x04\x20\xAD\xFF\xFF\x60", "", []string{
			"ORG &2000", "STA loc_2003+1", ".loc_2003", "LDA &FFFF", "RTS",
			`SAVE "in.bin", &2000, &2007, &2000`}},
		{"zero page address in 16 bits", "\xAD\x70\x00\xB9\x70\x00\x4C\x70\x00", "", []string{
			"ORG &2000", "EQUB &AD, &70, &00", "LDA &70,Y", "JMP &70",
			`SAVE "in.bin", &2000, &2009, &2000`}},
		{"reloc", "\x4C\x00\x09\x4C\x00\x09\x60", "reloc 0x2003,3,0x900\nexec 0x2006\n", []string{
			"ORG &2000", "JMP loc_0900",
			"ORG &0900", "; Loaded at &2003", ".loc_0900", "JMP loc_0900", "COPYBLOCK &0900, &0903, &2003",
			"ORG &2006", "RTS",
			`SAVE "in.bin", &2000, &2007, &2006`}},
		{"words with stride", "\x06\x20\x01\x07\x20\x02\x60\x60", "words 0x2000,2,3\ndata 0x2002,1\ndata 0x2005,1\n", []string{
			"ORG &2000", "EQUW loc_2006", "EQUB &01", "EQUW loc_2007", "EQUB &02",
			".loc_2006", "RTS", ".loc_2007", "RTS",
			`SAVE "in.bin", &2000, &2008, &2000`}},
		{"split", "\xA2\x09\xA0\x20\xA9\x08\xA9\x20\x60\x01", "data 0x2009,1\nsplit 0x2000,0x2002\nsplit 0x2004,0x2006,1\n", []string{
			"ORG &2000", "LDX #LO(data_2009)", "LDY #HI(data_2009)", "LDA #LO(data_2009-1)", "LDA #HI(data_2009-1)", "RTS",
			".data_2009", "EQUB &01",
			`SAVE "in.bin", &2000, &200A, &2000`}},
		{"not known to the assemblers", "\xDB\xCB\xDA", "cpu 65c02\n", []string{
			"CPU 1", "ORG &2000", "EQUB &DB", "EQUB &CB", "PHX",
			`SAVE "in.bin", &2000, &2003, &2000`}},
		{"undefined and incomplete", "\x80\x1A\x4C\x00", "", []string{
			"ORG &2000", "EQUB &80, &1A, &4C", "BRK",
			`SAVE "in.bin", &2000, &2004, &2000`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := strings.Join(sourceLines(t, BEEBASM, tt.program, tt.control, nil), "\n")
			if want := strings.Join(tt.want, "\n"); got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestWriteSourceBaron(t *testing.T) {
	got := sourceLines(t, BARON, "\x4C\x00\x09\x4C\x00\x09\x60", "reloc 0x2003,3,0x900\nexec 0x2006\n", nil)
	want := []string{
		`SECTION Main, org = &2000, exec = &2006, filename = "in.bin"`, "JMP loc_0900",
		"SECTION Moved_0900, org = &0900", "; Loaded at &2003", ".loc_0900", "JMP loc_0900", "ENDSECTION",
		"RTS", "ENDSECTION"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestSourceComments(t *testing.T) {
	lines := sourceLines(t, BEEBASM, "\xA9\x02\x60\x01\x02", "data 0x2003,2\n", []Comment{
		{address: 0x2000, comment: " start"}, {address: 0x2001, comment: " operand"}, {address: 0x2004, comment: " two"}})
	want := []string{"; start / operand", "RTS", "EQUB &01", "; two"}
	for i, w := range want {
		if !strings.HasSuffix(lines[i+1], w) {
			t.Errorf("line %d: got %q, want it to end %q", i, lines[i+1], w)
		}
	}
}

func TestBadSourceCommands(t *testing.T) {
	bin := writeFile(t, "in.bin", "\x4C\x00\x20\x60")
	for _, bad := range []string{"cpu z80", "label 0x2000 2bad", "label 0x2000 a\nlabel 0x2001 a", "words 0x2003,1",
		"words 0x2000,1,1", "reloc 0x2000,5,0x900", "reloc 0x2000,3,0x900\nreloc 0x2002,1,0xA00"} {
		if _, err := parseControlFile(writeFile(t, "bad.ctl", fmt.Sprintf("load %s\nbase 0x2000\n%s\n", bin, bad))); err == nil {
			t.Errorf("%q: expected an error", bad)
		}
	}
}

func TestBadSplits(t *testing.T) {
	program := []byte("\xA2\x00\xA0\x20\x60\xA2\x00\xA0\x90")
	bin := writeFile(t, "in.bin", string(program))
	for _, bad := range []string{"split 0x2001,0x2002", "split 0x2000,0x2004", "split 0x2000,0x3000",
		"split 0x2000,0x2002\nsplit 0x2000,0x2002", "split 0x2005,0x2007"} {
		c, err := parseControlFile(writeFile(t, "bad.ctl", fmt.Sprintf("load %s\nbase 0x2000\n%s\n", bin, bad)))
		if err != nil {
			t.Fatal(err)
		}
		if err := writeSource(&bytes.Buffer{}, BARON, c, program, nil); err == nil {
			t.Errorf("%q: expected an error", bad)
		}
	}
}
