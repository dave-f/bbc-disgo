package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Write a program out as source, assemble that, and check we get the same program back
func roundTrip(t *testing.T, assembler string, program []byte, control string) {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "PROG")
	ctl := filepath.Join(dir, "ctl.txt")
	src := filepath.Join(dir, "src.6502")
	if err := os.WriteFile(bin, program, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ctl, []byte(fmt.Sprintf("load %s\nbase 0x2000\n%s", bin, control)), 0644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if code := run([]string{"--dry", "--source", src, "--asm", assembler, ctl}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code %d: %s", code, stderr.String())
	}

	// Assemble it somewhere else, so as not to overwrite the original
	out := filepath.Join(dir, "out")
	if err := os.Mkdir(out, 0755); err != nil {
		t.Fatal(err)
	}
	args := []string{"-p", ".", src}
	if assembler == BEEBASM {
		args = []string{"-i", src}
	}
	cmd := exec.Command(assembler, args...)
	cmd.Dir = out
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v\n%s", assembler, err, output)
	}
	got, err := os.ReadFile(filepath.Join(out, "PROG"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(program) {
		t.Fatalf("assembled to %d bytes, want %d", len(got), len(program))
	}
	for i := range got {
		if got[i] != program[i] {
			t.Fatalf("byte at 0x%x is %02X, want %02X", 0x2000+i, got[i], program[i])
		}
	}
}

func TestRoundTrip(t *testing.T) {
	// Every opcode, with operands in zero page, elsewhere, and within the program
	var opcodes []byte
	for _, operand := range [][]byte{{0x70, 0x00}, {0x34, 0x12}, {0x10, 0x20}} {
		for i := 0; i < 256; i++ {
			opcodes = append(opcodes, byte(i), operand[0], operand[1], 0xEA, 0xEA)
		}
	}

	// LDX #&09:LDY #&20:JSR &2009:RTS:BRK, then a loop with a table of its own address
	split := []byte{0xA2, 0x09, 0xA0, 0x20, 0x20, 0x09, 0x20, 0x60, 0x00, 0xCA, 0xD0, 0xFD, 0x60, 0x09, 0x20}

	for _, assembler := range []string{BARON, BEEBASM} {
		t.Run(assembler, func(t *testing.T) {
			if _, err := exec.LookPath(assembler); err != nil {
				t.Skipf("%s isn't installed", assembler)
			}
			for _, cpu := range []string{"6502", "65c02"} {
				t.Run("opcodes "+cpu, func(t *testing.T) {
					roundTrip(t, assembler, opcodes, "cpu "+cpu+"\n")
				})

				// Mostly random bytes, with more of the ones which are likely to cause trouble
				for seed := int64(0); seed < 10; seed++ {
					t.Run(fmt.Sprintf("random %s %d", cpu, seed), func(t *testing.T) {
						r := rand.New(rand.NewSource(seed))
						program := make([]byte, 1500)
						for i := range program {
							program[i] = []byte{byte(r.Intn(256)), 0x00, 0x20, 0xAD}[r.Intn(4)]
						}
						control := "cpu " + cpu + "\nwords 0x2100,10,3\nreloc 0x2200,0x200,0x900\nlabel 0x70 count\nlabel 0xFFEE oswrch\n"
						if seed%2 == 1 {
							control += "entry 0x2000\nentry 0x0900\nentries 0x2180,20\n"
						}
						roundTrip(t, assembler, program, control)
					})
				}
			}
			t.Run("split", func(t *testing.T) {
				roundTrip(t, assembler, split, "entry 0x2000\nsplit 0x2000,0x2002\nwords 0x200D,1\nlabel 0x2009 delay\n")
			})
		})
	}
}
