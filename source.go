package main

import (
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"
)

// How many bytes to put on an EQUB line
const bytesPerLine = 8

// A run of the file which is assembled at one address
type segment struct {
	start, end int // offsets in the file
	runtime    int // address the first byte runs at
	moved      bool
}

// source holds what's needed to write a file out as assembler source
type source struct {
	control  *ControlFile
	data     []byte
	segments []segment
	isCode   []bool
	start    []int          // offset of the start of the instruction or word each byte is in
	word     []bool         // set at the first byte of an address in a table
	labels   map[int]string // keyed on file offset
	halves   map[int]half   // keyed on the offset of the instruction
}

// An immediate value which is half of an address
type half struct {
	function string
	address  int
	before   int
}

func (s *source) segmentAt(offset int) segment {
	i := sort.Search(len(s.segments), func(i int) bool { return s.segments[i].end > offset })
	return s.segments[i]
}

func (s *source) runtime(offset int) int {
	seg := s.segmentAt(offset)
	return seg.runtime + offset - seg.start
}

// Find which byte of the file is at an address when the program runs
func (s *source) offset(address int) (int, bool) {
	for _, seg := range s.segments {
		if address >= seg.runtime && address < seg.runtime+seg.end-seg.start {
			return seg.start + address - seg.runtime, true
		}
	}
	return 0, false
}

// Give the operand for an address, as a label if there is one
func (s *source) operand(address int) string {
	if offset, ok := s.offset(address); ok {
		start := s.start[offset]
		if name, ok := s.labels[start]; ok {
			if offset != start {
				name += fmt.Sprintf("+%d", offset-start)
			}
			return name
		}
	} else if name, ok := s.control.labels[address]; ok {
		return name
	}
	if address < 0x100 {
		return fmt.Sprintf("&%02X", address)
	}
	return fmt.Sprintf("&%04X", address)
}

// Make a label for an address, unless it's outside the file or already has one
func (s *source) addLabel(address int, prefix string) {
	offset, ok := s.offset(address)
	if !ok {
		return
	}
	offset = s.start[offset]
	if _, ok := s.labels[offset]; ok {
		return
	}
	if !s.isCode[offset] {
		prefix = "data"
	}
	s.labels[offset] = fmt.Sprintf("%s_%04x", prefix, s.runtime(offset))
}

func (s *source) wordAt(offset int) int {
	return int(s.data[offset]) | int(s.data[offset+1])<<8
}

// Give the address an instruction refers to, for the modes which take a 16 bit address or a branch
func (s *source) target(offset int, mode int) (int, bool) {
	switch {
	case mode == BRA:
		return s.runtime(offset) + 2 + int(int8(s.data[offset+1])), true
	case mode > MARK3:
		return s.wordAt(offset + 1), true
	}
	return 0, false
}

// An assembler picks the zero page form of an instruction when it can, so a 16 bit
// form with a zero page address has to be written out as bytes
func assemblesShorter(name int, mode int, address int) bool {
	short := map[int]int{ABS: ZP, ABSX: ZPX, ABSY: ZPY}
	want, ok := short[mode]
	if !ok || address >= 0x100 {
		return false
	}
	for i := range opname {
		if opname[i] == name && opmode[i] == want {
			return true
		}
	}
	return false
}

func newSource(control *ControlFile, data []byte) (*source, error) {
	s := &source{
		control: control,
		data:    data,
		isCode:  make([]bool, len(data)),
		start:   make([]int, len(data)),
		word:    make([]bool, len(data)),
		labels:  make(map[int]string),
		halves:  make(map[int]half),
	}

	// Split the file up by where each part runs
	pos := 0
	for _, r := range control.relocs {
		start := r.address - control.base
		if start > pos {
			s.segments = append(s.segments, segment{pos, start, control.base + pos, false})
		}
		pos = start + r.length
		s.segments = append(s.segments, segment{start, pos, r.runtime, true})
	}
	if pos < len(data) {
		s.segments = append(s.segments, segment{pos, len(data), control.base + pos, false})
	}

	for i := range s.start {
		s.start[i] = i
	}
	for _, w := range control.words {
		for i := 0; i < w.count; i++ {
			offset := w.address - control.base + i*w.stride
			if s.segmentAt(offset).end < offset+2 {
				return nil, fmt.Errorf("address at 0x%x is split by a reloc", w.address+i*w.stride)
			}
			if s.start[offset] != offset || s.start[offset+1] != offset+1 || s.word[offset+1] {
				return nil, fmt.Errorf("words at 0x%x overlap", w.address+i*w.stride)
			}
			s.word[offset] = true
			s.start[offset+1] = offset
		}
	}

	// Find the instructions.  Anything which isn't a whole one is left as data
	for _, block := range control.blocks {
		if block[0].bytetype != CODE {
			continue
		}
		end := block[len(block)-1].offset + 1
		for offset := block[0].offset; offset < end; {
			name, mode := decode(data[offset], control.nmos)
			length := 1 + operandBytes(mode)
			limit := end
			if segEnd := s.segmentAt(offset).end; segEnd < limit {
				limit = segEnd
			}
			if name == I_XXX || offset+length > limit {
				offset++
				continue
			}
			s.isCode[offset] = true
			for i := 1; i < length; i++ {
				s.isCode[offset+i] = true
				s.start[offset+i] = offset
			}
			offset += length
		}
	}

	// Labels from the control file come first, then make the rest from what's referred to
	for address, name := range control.labels {
		if offset, ok := s.offset(address); ok {
			if s.start[offset] != offset {
				return nil, fmt.Errorf("label %s at 0x%x is part way through an instruction or address", name, address)
			}
			s.labels[offset] = name
		}
	}
	for offset := range data {
		if s.isCode[offset] && s.start[offset] == offset {
			name, mode := decode(data[offset], control.nmos)
			if address, ok := s.target(offset, mode); ok {
				prefix := "loc"
				if name == I_JSR {
					prefix = "sub"
				}
				s.addLabel(address, prefix)
			}
		} else if s.word[offset] {
			s.addLabel(s.wordAt(offset), "loc")
		}
	}

	for _, split := range control.splits {
		var value [2]int
		for i, address := range []int{split.low, split.high} {
			offset := address - control.base
			if offset < 0 || offset >= len(data) || !s.isCode[offset] || s.start[offset] != offset {
				return nil, fmt.Errorf("no instruction at 0x%x for split", address)
			}
			if _, mode := decode(data[offset], control.nmos); mode != IMM {
				return nil, fmt.Errorf("instruction at 0x%x for split isn't immediate", address)
			}
			if _, ok := s.halves[offset]; ok {
				return nil, fmt.Errorf("instruction at 0x%x is in more than one split", address)
			}
			value[i] = int(data[offset+1])
			s.halves[offset] = half{}
		}
		address := (value[0] | value[1]<<8) + split.before
		if _, ok := s.offset(address); !ok && control.labels[address] == "" {
			return nil, fmt.Errorf("split at 0x%x is for 0x%x, which is outside the file and has no label", split.low, address)
		}
		s.addLabel(address, "loc")
		s.halves[split.low-control.base] = half{"LO", address, split.before}
		s.halves[split.high-control.base] = half{"HI", address, split.before}
	}

	names := make(map[string]bool)
	for _, name := range s.labels {
		if names[name] {
			return nil, fmt.Errorf("label %s is also the name of a generated label", name)
		}
		names[name] = true
	}
	return s, nil
}

// Give the source for one instruction
func (s *source) instruction(offset int) string {
	name, mode := decode(s.data[offset], s.control.nmos)
	text := opstring[name]
	if name == I_STP || name == I_WAI {
		// The assemblers don't have these
		return fmt.Sprintf("EQUB &%02X", s.data[offset])
	}
	address, ok := s.target(offset, mode)
	if ok && assemblesShorter(name, mode, address) {
		return fmt.Sprintf("EQUB &%02X, &%02X, &%02X", s.data[offset], s.data[offset+1], s.data[offset+2])
	}
	if !ok && mode != IMP && mode != IMPA {
		address = int(s.data[offset+1])
	}

	formats := map[int]string{
		BRA: "%s", ZP: "%s", ZPX: "%s,X", ZPY: "%s,Y", INDX: "(%s,X)", INDY: "(%s),Y", IND: "(%s)",
		ABS: "%s", ABSX: "%s,X", ABSY: "%s,Y", IND16: "(%s)", IND1X: "(%s,X)",
	}
	switch mode {
	case IMP:
		return text
	case IMPA:
		return text + " A"
	case IMM:
		if h, ok := s.halves[offset]; ok {
			target := s.operand(h.address)
			if h.before != 0 {
				target += fmt.Sprintf("%+d", -h.before)
			}
			return fmt.Sprintf("%s #%s(%s)", text, h.function, target)
		}
		return fmt.Sprintf("%s #&%02X", text, address)
	}
	return text + " " + fmt.Sprintf(formats[mode], s.operand(address))
}

// The assemblers we can write source for
const (
	BARON   = "baron"
	BEEBASM = "beebasm"
)

// writeSource writes the program as source which should assemble to an identical file.  The
// assemblers share nearly all of their syntax, but differ in how they lay out the file.
func writeSource(w io.Writer, assembler string, control *ControlFile, data []byte, comments []Comment) error {
	s, err := newSource(control, data)
	if err != nil {
		return err
	}

	commentAt := make(map[int]string)
	for _, c := range comments {
		commentAt[c.address-control.base] = strings.TrimSpace(c.comment)
	}

	var out strings.Builder
	line := func(text string, offset int, length int) {
		// Gather up comments from the whole line, as some may be part way through
		var found []string
		for i := offset; i < offset+length; i++ {
			if c, ok := commentAt[i]; ok {
				found = append(found, c)
			}
		}
		text = "    " + text
		if len(found) > 0 {
			text = fmt.Sprintf("%-40s; %s", text, strings.Join(found, " / "))
		}
		out.WriteString(text + "\n")
	}

	fmt.Fprintf(&out, "; Generated by bbc-disgo from %s\n\n", filepath.Base(control.loadFile))
	if assembler == BEEBASM && !control.nmos {
		out.WriteString("CPU 1\n\n")
	}

	// Labels which aren't in the file
	var external []int
	for address := range control.labels {
		if _, ok := s.offset(address); !ok {
			external = append(external, address)
		}
	}
	sort.Ints(external)
	for _, address := range external {
		fmt.Fprintf(&out, "%s = &%02X\n", control.labels[address], address)
	}

	exec := control.exec
	if exec == -1 {
		exec = control.base
	}
	filename := filepath.Base(control.loadFile)
	cmos := ""
	if !control.nmos {
		cmos = ", cmos = TRUE"
	}

	if assembler == BARON {
		fmt.Fprintf(&out, "\nSECTION Main, org = &%04X, exec = &%04X, filename = \"%s\"%s\n", control.base, exec, filename, cmos)
	}
	for _, seg := range s.segments {
		if assembler == BEEBASM {
			fmt.Fprintf(&out, "\nORG &%04X\n", seg.runtime)
		} else if seg.moved {
			// A section inside another is assembled at its own address, but its bytes go in the outer one
			fmt.Fprintf(&out, "\nSECTION Moved_%04x, org = &%04X%s\n", seg.runtime, seg.runtime, cmos)
		}
		if seg.moved {
			fmt.Fprintf(&out, "; Loaded at &%04X\n", control.base+seg.start)
		}
		for offset := seg.start; offset < seg.end; {
			if name, ok := s.labels[offset]; ok {
				fmt.Fprintf(&out, "\n.%s\n", name)
			}
			length := 1
			switch {
			case s.isCode[offset]:
				_, mode := decode(data[offset], control.nmos)
				length += operandBytes(mode)
				line(s.instruction(offset), offset, length)
			case s.word[offset]:
				length = 2
				line("EQUW "+s.operand(s.wordAt(offset)), offset, length)
			default:
				values := []string{fmt.Sprintf("&%02X", data[offset])}
				for ; length < bytesPerLine; length++ {
					next := offset + length
					if next == seg.end || s.isCode[next] || s.word[next] || s.labels[next] != "" || commentAt[next] != "" {
						break
					}
					values = append(values, fmt.Sprintf("&%02X", data[next]))
				}
				line("EQUB "+strings.Join(values, ", "), offset, length)
			}
			offset += length
		}
		if seg.moved && assembler == BARON {
			out.WriteString("\nENDSECTION\n")
		} else if seg.moved {
			fmt.Fprintf(&out, "\nCOPYBLOCK &%04X, &%04X, &%04X\n", seg.runtime, seg.runtime+seg.end-seg.start, control.base+seg.start)
		}
	}

	if assembler == BARON {
		out.WriteString("\nENDSECTION\n")
	} else {
		fmt.Fprintf(&out, "\nSAVE \"%s\", &%04X, &%04X, &%04X\n", filename, control.base, control.base+len(data), exec)
	}
	_, err = io.WriteString(w, out.String())
	return err
}
