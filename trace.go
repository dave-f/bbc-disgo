package main

import (
	"fmt"
	"sort"
)

// A run of the file which runs at one address
type segment struct {
	start, end int // offsets in the file
	runtime    int // address the first byte runs at
	moved      bool
}

// Split a file up by where each part runs.  The relocs must be in order
func makeSegments(base int, size int, relocs []Reloc) []segment {
	var segments []segment
	pos := 0
	for _, r := range relocs {
		start := r.address - base
		if start > pos {
			segments = append(segments, segment{pos, start, base + pos, false})
		}
		pos = start + r.length
		segments = append(segments, segment{start, pos, r.runtime, true})
	}
	if pos < size {
		segments = append(segments, segment{pos, size, base + pos, false})
	}
	return segments
}

func (c *ControlFile) segmentAt(offset int) segment {
	i := sort.Search(len(c.segments), func(i int) bool { return c.segments[i].end > offset })
	return c.segments[i]
}

// Give the address a byte of the file is at when the program runs
func (c *ControlFile) runtime(offset int) int {
	seg := c.segmentAt(offset)
	return seg.runtime + offset - seg.start
}

// Find which byte of the file is at an address when the program runs
func (c *ControlFile) offset(address int) (int, bool) {
	for _, seg := range c.segments {
		if address >= seg.runtime && address < seg.runtime+seg.end-seg.start {
			return seg.start + address - seg.runtime, true
		}
	}
	return 0, false
}

// trace finds the code in a file by following it from the entry points.  Code can't go
// anywhere already marked as data.  It returns which bytes are code, and a note for each
// place where it couldn't tell what happens next.
func trace(control *ControlFile, data []byte, isData []bool) ([]bool, []string) {
	const unseen = -1
	start := make([]int, len(data)) // the start of the instruction each byte is in
	for i := range start {
		start[i] = unseen
	}

	notes := make(map[int]string)
	note := func(offset int, format string, args ...interface{}) {
		if _, ok := notes[offset]; !ok {
			notes[offset] = fmt.Sprintf("0x%x: ", control.base+offset) + fmt.Sprintf(format, args...)
		}
	}

	// from is the instruction which led to each offset, or -1 for an entry point
	type step struct{ offset, from int }
	var todo []step
	follow := func(address int, from int) {
		// Anything outside the file is the MOS or another program
		if offset, ok := control.offset(address & 0xFFFF); ok {
			todo = append(todo, step{offset, from})
		}
	}
	for _, address := range control.entries {
		follow(address, -1)
	}

	for len(todo) > 0 {
		next := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		offset, from := next.offset, next.from
		limit := control.segmentAt(offset).end

		for {
			source := "an entry point"
			if from >= 0 {
				source = fmt.Sprintf("0x%x", control.base+from)
			}
			if offset >= limit {
				note(from, "runs off the end")
				break
			}
			if start[offset] != unseen {
				if start[offset] != offset {
					note(offset, "part way through an instruction, but is reached from %s", source)
				}
				break
			}
			if isData[offset] {
				note(offset, "marked as data, but is reached from %s", source)
				break
			}

			name, mode := decode(data[offset], control.nmos)
			if name == I_XXX {
				note(offset, "undefined instruction &%02X, reached from %s", data[offset], source)
				break
			}
			length := 1 + operandBytes(mode)
			fits := offset+length <= limit
			for i := 1; fits && i < length; i++ {
				fits = !isData[offset+i] && start[offset+i] == unseen
			}
			if !fits {
				note(offset, "instruction overlaps something else, reached from %s", source)
				break
			}
			for i := 0; i < length; i++ {
				start[offset+i] = offset
			}

			switch {
			case mode == BRA:
				follow(control.runtime(offset)+2+int(int8(data[offset+1])), offset)
			case mode == IND16 || mode == IND1X:
				note(offset, "jumps through an address in memory, so what it goes to may need an entry")
			case name == I_JSR || name == I_JMP:
				follow(int(data[offset+1])|int(data[offset+2])<<8, offset)
			}
			// BRK is followed by an error message rather than code
			if name == I_JMP || name == I_RTS || name == I_RTI || name == I_BRK || name == I_BRA || name == I_STP {
				break
			}
			from = offset
			offset += length
		}
	}

	isCode := make([]bool, len(data))
	for i := range start {
		isCode[i] = start[i] != unseen
	}
	var offsets []int
	for offset := range notes {
		offsets = append(offsets, offset)
	}
	sort.Ints(offsets)
	var sorted []string
	for _, offset := range offsets {
		sorted = append(sorted, notes[offset])
	}
	return isCode, sorted
}
