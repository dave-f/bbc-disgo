package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, name string, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func checkFile(t *testing.T, path string, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("%s: got %q, want %q", path, got, want)
	}
}

func TestBranchTargets(t *testing.T) {
	tests := []struct {
		offset byte
		want   string
	}{
		{0x00, "BPL &2002"},
		{0x7E, "BPL &2080"},
		{0x7F, "BPL &2081"},
		{0x80, "BPL &1F82"},
		{0xFE, "BPL &2000"},
		{0xFF, "BPL &2001"},
	}
	for _, tt := range tests {
		var out bytes.Buffer
		dis([]byte{0x10, tt.offset}, 0x2000, CODE, &out, nil, 28, false)
		if got := strings.TrimSpace(out.String()); !strings.HasSuffix(got, tt.want) {
			t.Errorf("offset %02X: got %q, want %q", tt.offset, got, tt.want)
		}
	}
}

func TestDataBlockRange(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		wantErr string
	}{
		{"whole file", "0x2000,4", ""},
		{"below base", "0x1000,2", "below base"},
		{"straddles base", "0x1FFF,2", "below base"},
		{"past end", "0x2003,2", "exceeds filesize"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bin := writeFile(t, "in.bin", "\xEA\xEA\xEA\xEA")
			ctl := writeFile(t, "in.ctl", fmt.Sprintf("load %s\nbase 0x2000\ndata %s\n", bin, tt.data))
			_, err := parseControlFile(ctl)
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("got error %v, want one containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestSaveComments(t *testing.T) {
	aligned := fmt.Sprintf("%-28s; aligned; twice", "2000 A9 02    LDA #&02")
	misaligned := fmt.Sprintf("%-30s; misaligned", "2002 A9 02    LDA #&02")
	short := "2004 60       RTS ; short"
	noAddress := fmt.Sprintf("%-28s; no address", "")
	path := writeFile(t, "out.dis", strings.Join([]string{aligned, misaligned, short, noAddress, "2005 60       RTS"}, "\n"))

	comments, skipped, err := saveComments(path, 28)
	if err != nil {
		t.Fatal(err)
	}
	if len(comments) != 1 || comments[0].address != 0x2000 || comments[0].comment != " aligned; twice" {
		t.Errorf("unexpected comments: %+v", comments)
	}
	if len(skipped) != 3 {
		t.Fatalf("got %d skipped lines, want 3: %q", len(skipped), skipped)
	}
	for i, want := range []string{"misaligned", "short", "no address"} {
		if !strings.Contains(skipped[i], want) {
			t.Errorf("skipped[%d] = %q, want it to contain %q", i, skipped[i], want)
		}
	}
}

func TestCommentRoundTrip(t *testing.T) {
	code := []byte{0xA9, 0x02, 0x60}
	var first bytes.Buffer
	dis(code, 0x2000, CODE, &first, []Comment{{address: 0x2002, comment: " done"}}, 28, false)

	comments, skipped, err := saveComments(writeFile(t, "out.dis", first.String()), 28)
	if err != nil || len(skipped) != 0 {
		t.Fatalf("err %v, skipped %q", err, skipped)
	}
	var second bytes.Buffer
	dis(code, 0x2000, CODE, &second, comments, 28, false)
	if !strings.Contains(first.String(), "; done") || first.String() != second.String() {
		t.Errorf("comments changed: %q then %q", first.String(), second.String())
	}
}

func TestWriteOutput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.dis")

	if err := writeOutput(path, []byte("one"), false); err != nil {
		t.Fatal(err)
	}
	checkFile(t, path, "one")

	if err := writeOutput(path, []byte("two"), true); err != nil {
		t.Fatal(err)
	}
	checkFile(t, path, "two")
	checkFile(t, path+".bak", "one")

	// Without the backup flag, an existing backup must survive
	if err := writeOutput(path, []byte("three"), false); err != nil {
		t.Fatal(err)
	}
	checkFile(t, path, "three")
	checkFile(t, path+".bak", "one")

	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Errorf("temporary file left behind: %v", err)
	}
}

func TestRunDry(t *testing.T) {
	bin := writeFile(t, "in.bin", "\x60")
	ctl := writeFile(t, "in.ctl", fmt.Sprintf("load %s\nbase 0x2000\n", bin))
	var stdout, stderr bytes.Buffer

	if code := run([]string{"--dry", ctl}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code %d: %s", code, stderr.String())
	}
	if got, want := stdout.String(), "2000 60       RTS\n"; got != want {
		t.Errorf("stdout: got %q, want %q", got, want)
	}
	if !strings.Contains(stderr.String(), "Looking at") {
		t.Errorf("messages missing from stderr: %q", stderr.String())
	}
}

func TestRunExitCodes(t *testing.T) {
	bin := writeFile(t, "in.bin", "\x60")
	control := fmt.Sprintf("load %s\nbase 0x2000\n", bin)
	noSave := writeFile(t, "nosave.ctl", control)
	badSave := writeFile(t, "badsave.ctl", control+"save "+filepath.Join(t.TempDir(), "missing", "out.dis")+"\n")
	good := writeFile(t, "good.ctl", control+"save "+filepath.Join(t.TempDir(), "out.dis")+"\n")

	tests := []struct {
		name string
		args []string
		want int
	}{
		{"success", []string{good}, 0},
		{"help", []string{"-h"}, 0},
		{"no arguments", nil, 2},
		{"unknown flag", []string{"--nope", good}, 2},
		{"unknown assembler", []string{"--asm", "nope", good}, 2},
		{"missing control file", []string{good + ".missing"}, 1},
		{"no output file", []string{noSave}, 1},
		{"unwritable output", []string{badSave}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if got := run(tt.args, &stdout, &stderr); got != tt.want {
				t.Errorf("got exit code %d, want %d: %s", got, tt.want, stderr.String())
			}
			if stdout.Len() != 0 {
				t.Errorf("unexpected stdout: %q", stdout.String())
			}
		})
	}
}

func TestControlFileCommands(t *testing.T) {
	bin := writeFile(t, "in.bin", "\xEA\xEA\xEA\xEA\xEA\xEA")
	valid := fmt.Sprintf("# a comment\n; another\n\n  load %s\nbase\t0x2000\nexec 0x2001\nsave my file.dis\n", bin)

	c, err := parseControlFile(writeFile(t, "ok.ctl", valid+"data 0x2001, 2\ndata 0x2005,1\n"))
	if err != nil {
		t.Fatal(err)
	}
	if c.loadFile != bin || c.saveFile != "my file.dis" || c.exec != 0x2001 {
		t.Errorf("got load %q, save %q, exec 0x%x", c.loadFile, c.saveFile, c.exec)
	}
	var got []string
	for _, b := range c.blocks {
		got = append(got, fmt.Sprintf("%x+%d:%d", b[0].address, len(b), b[0].bytetype))
	}
	want := fmt.Sprintf("2000+1:%[1]d 2001+2:%[2]d 2003+2:%[1]d 2005+1:%[2]d", CODE, DATA)
	if strings.Join(got, " ") != want {
		t.Errorf("got blocks %q, want %q", got, want)
	}

	for _, bad := range []string{"dtaa 0x2000,1", "database 0x2000,1", "data0x2000,1"} {
		_, err := parseControlFile(writeFile(t, "bad.ctl", valid+bad+"\n"))
		if err == nil || !strings.Contains(err.Error(), "unknown command") || !strings.Contains(err.Error(), "line 8") {
			t.Errorf("%q: got error %v, want unknown command on line 8", bad, err)
		}
	}

	// Longer than the scanner can handle, so this checks read errors aren't ignored
	if _, err := parseControlFile(writeFile(t, "long.ctl", valid+"#"+strings.Repeat("x", 100000))); err == nil {
		t.Error("expected an error for an overlong line")
	}
}
