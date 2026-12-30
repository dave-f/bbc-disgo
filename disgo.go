package main

import (
	"bufio"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const (
	IMP = iota
	IMPA
	MARK2
	BRA
	IMM
	ZP
	ZPX
	ZPY
	INDX
	INDY
	IND
	MARK3
	ABS
	ABSX
	ABSY
	IND16
	IND1X
)

const (
	I_ADC = iota
	I_AND
	I_ASL
	I_BCC
	I_BCS
	I_BEQ
	I_BIT
	I_BMI
	I_BNE
	I_BPL
	I_BRA
	I_BRK
	I_BVC
	I_BVS
	I_CLC
	I_CLD
	I_CLI
	I_CLV
	I_CMP
	I_CPX
	I_CPY
	I_DEC
	I_DEX
	I_DEY
	I_EOR
	I_INC
	I_INX
	I_INY
	I_JMP
	I_JSR
	I_LDA
	I_LDX
	I_LDY
	I_LSR
	I_NOP
	I_ORA
	I_PHA
	I_PHP
	I_PHX
	I_PHY
	I_PLA
	I_PLP
	I_PLX
	I_PLY
	I_ROL
	I_ROR
	I_RTI
	I_RTS
	I_SBC
	I_SEC
	I_SED
	I_SEI
	I_STA
	I_STP
	I_STX
	I_STY
	I_STZ
	I_TAX
	I_TAY
	I_TRB
	I_TSB
	I_TSX
	I_TXA
	I_TXS
	I_TYA
	I_WAI
	I_XXX
)

var opstring = [...]string{
	"ADC",
	"AND",
	"ASL",
	"BCC",
	"BCS",
	"BEQ",
	"BIT",
	"BMI",
	"BNE",
	"BPL",
	"BRA",
	"BRK",
	"BVC",
	"BVS",
	"CLC",
	"CLD",
	"CLI",
	"CLV",
	"CMP",
	"CPX",
	"CPY",
	"DEC",
	"DEX",
	"DEY",
	"EOR",
	"INC",
	"INX",
	"INY",
	"JMP",
	"JSR",
	"LDA",
	"LDX",
	"LDY",
	"LSR",
	"NOP",
	"ORA",
	"PHA",
	"PHP",
	"PHX",
	"PHY",
	"PLA",
	"PLP",
	"PLX",
	"PLY",
	"ROL",
	"ROR",
	"RTI",
	"RTS",
	"SBC",
	"SEC",
	"SED",
	"SEI",
	"STA",
	"STP",
	"STX",
	"STY",
	"STZ",
	"TAX",
	"TAY",
	"TRB",
	"TSB",
	"TSX",
	"TXA",
	"TXS",
	"TYA",
	"WAI",
	"???"}

var opname = [...]int{
	I_BRK, I_ORA, I_XXX, I_XXX, I_TSB, I_ORA, I_ASL, I_XXX, I_PHP, I_ORA, I_ASL, I_XXX, I_TSB, I_ORA, I_ASL, I_XXX, // 00
	I_BPL, I_ORA, I_ORA, I_XXX, I_TRB, I_ORA, I_ASL, I_XXX, I_CLC, I_ORA, I_INC, I_XXX, I_TRB, I_ORA, I_ASL, I_XXX, // 10
	I_JSR, I_AND, I_XXX, I_XXX, I_BIT, I_AND, I_ROL, I_XXX, I_PLP, I_AND, I_ROL, I_XXX, I_BIT, I_AND, I_ROL, I_XXX, // 20
	I_BMI, I_AND, I_AND, I_XXX, I_BIT, I_AND, I_ROL, I_XXX, I_SEC, I_AND, I_DEC, I_XXX, I_BIT, I_AND, I_ROL, I_XXX, // 30
	I_RTI, I_EOR, I_XXX, I_XXX, I_XXX, I_EOR, I_LSR, I_XXX, I_PHA, I_EOR, I_LSR, I_XXX, I_JMP, I_EOR, I_LSR, I_XXX, // 40
	I_BVC, I_EOR, I_EOR, I_XXX, I_XXX, I_EOR, I_LSR, I_XXX, I_CLI, I_EOR, I_PHY, I_XXX, I_XXX, I_EOR, I_LSR, I_XXX, // 50
	I_RTS, I_ADC, I_XXX, I_XXX, I_STZ, I_ADC, I_ROR, I_XXX, I_PLA, I_ADC, I_ROR, I_XXX, I_JMP, I_ADC, I_ROR, I_XXX, // 60
	I_BVS, I_ADC, I_ADC, I_XXX, I_STZ, I_ADC, I_ROR, I_XXX, I_SEI, I_ADC, I_PLY, I_XXX, I_JMP, I_ADC, I_ROR, I_XXX, // 70
	I_BRA, I_STA, I_XXX, I_XXX, I_STY, I_STA, I_STX, I_XXX, I_DEY, I_BIT, I_TXA, I_XXX, I_STY, I_STA, I_STX, I_XXX, // 80
	I_BCC, I_STA, I_STA, I_XXX, I_STY, I_STA, I_STX, I_XXX, I_TYA, I_STA, I_TXS, I_XXX, I_STZ, I_STA, I_STZ, I_XXX, // 90
	I_LDY, I_LDA, I_LDX, I_XXX, I_LDY, I_LDA, I_LDX, I_XXX, I_TAY, I_LDA, I_TAX, I_XXX, I_LDY, I_LDA, I_LDX, I_XXX, // A0
	I_BCS, I_LDA, I_LDA, I_XXX, I_LDY, I_LDA, I_LDX, I_XXX, I_CLV, I_LDA, I_TSX, I_XXX, I_LDY, I_LDA, I_LDX, I_XXX, // B0
	I_CPY, I_CMP, I_XXX, I_XXX, I_CPY, I_CMP, I_DEC, I_XXX, I_INY, I_CMP, I_DEX, I_WAI, I_CPY, I_CMP, I_DEC, I_XXX, // C0
	I_BNE, I_CMP, I_CMP, I_XXX, I_XXX, I_CMP, I_DEC, I_XXX, I_CLD, I_CMP, I_PHX, I_STP, I_XXX, I_CMP, I_DEC, I_XXX, // D0
	I_CPX, I_SBC, I_XXX, I_XXX, I_CPX, I_SBC, I_INC, I_XXX, I_INX, I_SBC, I_NOP, I_XXX, I_CPX, I_SBC, I_INC, I_XXX, // E0
	I_BEQ, I_SBC, I_SBC, I_XXX, I_XXX, I_SBC, I_INC, I_XXX, I_SED, I_SBC, I_PLX, I_XXX, I_XXX, I_SBC, I_INC, I_XXX} // F0

var opmode = [...]int{
	IMP, INDX, IMP, IMP, ZP, ZP, ZP, IMP, IMP, IMM, IMPA, IMP, ABS, ABS, ABS, IMP, // 00
	BRA, INDY, IND, IMP, ZP, ZPX, ZPX, IMP, IMP, ABSY, IMPA, IMP, ABS, ABSX, ABSX, IMP, // 10
	ABS, INDX, IMP, IMP, ZP, ZP, ZP, IMP, IMP, IMM, IMPA, IMP, ABS, ABS, ABS, IMP, // 20
	BRA, INDY, IND, IMP, ZPX, ZPX, ZPX, IMP, IMP, ABSY, IMPA, IMP, ABSX, ABSX, ABSX, IMP, // 30
	IMP, INDX, IMP, IMP, ZP, ZP, ZP, IMP, IMP, IMM, IMPA, IMP, ABS, ABS, ABS, IMP, // 40
	BRA, INDY, IND, IMP, ZP, ZPX, ZPX, IMP, IMP, ABSY, IMP, IMP, ABS, ABSX, ABSX, IMP, // 50
	IMP, INDX, IMP, IMP, ZP, ZP, ZP, IMP, IMP, IMM, IMPA, IMP, IND16, ABS, ABS, IMP, // 60
	BRA, INDY, IND, IMP, ZPX, ZPX, ZPX, IMP, IMP, ABSY, IMP, IMP, IND1X, ABSX, ABSX, IMP, // 70
	BRA, INDX, IMP, IMP, ZP, ZP, ZP, IMP, IMP, IMM, IMP, IMP, ABS, ABS, ABS, IMP, // 80
	BRA, INDY, IND, IMP, ZPX, ZPX, ZPY, IMP, IMP, ABSY, IMP, IMP, ABS, ABSX, ABSX, IMP, // 90
	IMM, INDX, IMM, IMP, ZP, ZP, ZP, IMP, IMP, IMM, IMP, IMP, ABS, ABS, ABS, IMP, // A0
	BRA, INDY, IND, IMP, ZPX, ZPX, ZPY, IMP, IMP, ABSY, IMP, IMP, ABSX, ABSX, ABSY, IMP, // B0
	IMM, INDX, IMP, IMP, ZP, ZP, ZP, IMP, IMP, IMM, IMP, IMP, ABS, ABS, ABS, IMP, // C0
	BRA, INDY, IND, IMP, ZP, ZPX, ZPX, IMP, IMP, ABSY, IMP, IMP, ABS, ABSX, ABSX, IMP, // D0
	IMM, INDX, IMP, IMP, ZP, ZP, ZP, IMP, IMP, IMM, IMP, IMP, ABS, ABS, ABS, IMP, // E0
	BRA, INDY, IND, IMP, ZP, ZPX, ZPX, IMP, IMP, ABSY, IMP, IMP, ABS, ABSX, ABSX, IMP} // F0

// Look up an opcode, giving its index into opstring and its addressing mode.  With nmos set,
// the instructions and modes added by the 65C02 are undefined
func decode(opcode byte, nmos bool) (name int, mode int) {
	name, mode = opname[opcode], opmode[opcode]
	if nmos {
		switch name {
		case I_BRA, I_PHX, I_PHY, I_PLX, I_PLY, I_STP, I_STZ, I_TRB, I_TSB, I_WAI:
			name = I_XXX
		}
		switch opcode {
		case 0x1A, 0x3A, 0x34, 0x3C, 0x89: // INC A, DEC A and the extra BIT modes
			name = I_XXX
		}
		if mode == IND || mode == IND1X {
			name = I_XXX
		}
	}
	if name == I_XXX {
		mode = IMP
	}
	return
}

// The number of operand bytes used by an addressing mode
func operandBytes(mode int) int {
	switch {
	case mode > MARK3:
		return 2
	case mode > MARK2:
		return 1
	}
	return 0
}

const (
	DATA = iota
	CODE
)

type CodePoint struct {
	offset   int // actual offset in file
	address  int // address
	bytetype int // CODE or DATA
}

// A block of code or data which is moved to another address before it's used
type Reloc struct {
	address int // where it's loaded
	length  int
	runtime int // where it's moved to
}

// A table of addresses, each one stride bytes after the last
type WordTable struct {
	address int
	count   int
	stride  int
}

// An address which is loaded in two halves by separate instructions
type Split struct {
	low    int // address of the instruction with the low byte
	high   int // address of the instruction with the high byte
	before int // how far the value is before the address it's for
}

type ControlFile struct {
	loadFile string
	saveFile string
	base     int
	exec     int  // -1 if not given
	nmos     bool // treat the 65C02's extra opcodes as undefined
	blocks   [][]CodePoint
	relocs   []Reloc
	words    []WordTable
	splits   []Split
	labels   map[int]string // keyed on runtime address
	entries  []int          // runtime addresses to find the code from
	segments []segment
	notes    []string // anything to tell the user about finding the code
}

// Parse a comma separated list of between min and max numbers
func parseNumbers(command string, arg string, min int, max int) ([]int, error) {
	fields := strings.Split(arg, ",")
	if len(fields) < min || len(fields) > max {
		return nil, fmt.Errorf("bad %s command", command)
	}
	numbers := make([]int, 0, max)
	for _, v := range fields {
		n, err := strconv.ParseInt(strings.TrimSpace(v), 0, 0)
		if err != nil {
			return nil, err
		}
		numbers = append(numbers, int(n))
	}
	return numbers, nil
}

func validLabel(name string) bool {
	for i, c := range name {
		letter := c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		if !letter && (i == 0 || c < '0' || c > '9') {
			return false
		}
	}
	return name != ""
}

// Parse the control file.  The commands are described in README.md
func parseControlFile(controlfilename string) (*ControlFile, error) {

	c := &ControlFile{base: -1, exec: -1, labels: make(map[int]string)}

	f, err := os.Open(controlfilename)

	if err != nil {
		return nil, err
	}

	defer f.Close()

	type DataBlock struct {
		address int
		length  int
	}

	dataBlocks := make([]DataBlock, 0, 5)
	var entryTables []WordTable
	s := bufio.NewScanner(f)

	for lineNum := 1; s.Scan(); lineNum++ {
		l := strings.TrimSpace(s.Text())
		if l == "" || l[0] == '#' || l[0] == ';' {
			continue
		}

		// Split into the command and its argument
		command, arg := l, ""
		if i := strings.IndexAny(l, " \t"); i != -1 {
			command, arg = l[:i], strings.TrimSpace(l[i:])
		}

		switch command {
		case "load":
			c.loadFile = arg
		case "base":
			base, err := strconv.ParseInt(arg, 0, 0)
			if err != nil {
				return nil, err
			}
			c.base = int(base)
		case "data":
			n, err := parseNumbers(command, arg, 2, 2)
			if err != nil {
				return nil, err
			}
			dataBlocks = append(dataBlocks, DataBlock{n[0], n[1]})
		case "entry":
			n, err := parseNumbers(command, arg, 1, 1)
			if err != nil {
				return nil, err
			}
			c.entries = append(c.entries, n[0])
		case "words", "entries":
			n, err := parseNumbers(command, arg, 2, 3)
			if err != nil {
				return nil, err
			}
			if len(n) == 2 {
				n = append(n, 2)
			}
			if n[1] < 1 || n[2] < 2 {
				return nil, fmt.Errorf("bad %s command", command)
			}
			if command == "entries" {
				entryTables = append(entryTables, WordTable{n[0], n[1], n[2]})
			}
			c.words = append(c.words, WordTable{n[0], n[1], n[2]})
			for i := 0; i < n[1]; i++ {
				dataBlocks = append(dataBlocks, DataBlock{n[0] + i*n[2], 2})
			}
		case "split":
			n, err := parseNumbers(command, arg, 2, 3)
			if err != nil {
				return nil, err
			}
			if len(n) == 2 {
				n = append(n, 0)
			}
			c.splits = append(c.splits, Split{n[0], n[1], n[2]})
		case "reloc":
			n, err := parseNumbers(command, arg, 3, 3)
			if err != nil {
				return nil, err
			}
			c.relocs = append(c.relocs, Reloc{n[0], n[1], n[2]})
		case "label":
			fields := strings.Fields(arg)
			if len(fields) != 2 || !validLabel(fields[1]) {
				return nil, fmt.Errorf("bad label command on line %d of control file", lineNum)
			}
			address, err := strconv.ParseInt(fields[0], 0, 0)
			if err != nil {
				return nil, err
			}
			for a, name := range c.labels {
				if name == fields[1] || a == int(address) {
					return nil, fmt.Errorf("duplicate label on line %d of control file", lineNum)
				}
			}
			c.labels[int(address)] = fields[1]
		case "cpu":
			switch strings.ToLower(arg) {
			case "6502":
				c.nmos = true
			case "65c02":
				c.nmos = false
			default:
				return nil, fmt.Errorf("unknown cpu %q", arg)
			}
		case "save":
			c.saveFile = arg
		case "exec":
			exec, err := strconv.ParseInt(arg, 0, 0)
			if err != nil {
				return nil, err
			}
			c.exec = int(exec)
		default:
			return nil, fmt.Errorf("unknown command %q on line %d of control file", command, lineNum)
		}
	}

	if err := s.Err(); err != nil {
		return nil, err
	}

	if c.base == -1 {
		return nil, errors.New("missing base address")
	}

	fi, err := os.Stat(c.loadFile)

	if err != nil {
		return nil, errors.New("error reading input file")
	}

	filesize := int(fi.Size())
	d := make([]CodePoint, filesize)
	r := make([][]CodePoint, 0, 5)

	// Assume all bytes are code to begin with
	for i := 0; i < filesize; i++ {
		d[i].offset = i
		d[i].address = c.base + i
		d[i].bytetype = CODE
	}

	// Now go through data segments above and set up the byte types
	for _, v := range dataBlocks {
		//fmt.Printf("Data block at 0x%x, length %d\n", v.address, v.length)
		fileOffs := v.address - c.base // file offset
		if fileOffs < 0 {
			return nil, fmt.Errorf("block at 0x%x is below base address 0x%x", v.address, c.base)
		}
		if fileOffs+v.length > filesize {
			return nil, fmt.Errorf("block at 0x%x exceeds filesize", v.address)
		}
		for i, j := fileOffs, 0; j < v.length; i, j = i+1, j+1 {
			d[i].bytetype = DATA
		}
	}

	sort.Slice(c.relocs, func(i, j int) bool { return c.relocs[i].address < c.relocs[j].address })
	end := c.base
	for _, v := range c.relocs {
		if v.length < 1 || v.address < end || v.address+v.length > c.base+filesize {
			return nil, fmt.Errorf("reloc at 0x%x is out of range or overlaps another", v.address)
		}
		end = v.address + v.length
	}

	c.segments = makeSegments(c.base, filesize, c.relocs)

	// If there are any entry points, the code is only what can be reached from them
	if len(c.entries) > 0 || len(entryTables) > 0 {
		data, err := os.ReadFile(c.loadFile)
		if err != nil {
			return nil, err
		}
		for _, address := range c.entries {
			if _, ok := c.offset(address); !ok {
				return nil, fmt.Errorf("entry 0x%x is outside the file", address)
			}
		}
		for _, table := range entryTables {
			for i := 0; i < table.count; i++ {
				offset := table.address - c.base + i*table.stride
				c.entries = append(c.entries, int(data[offset])|int(data[offset+1])<<8)
			}
		}
		isData := make([]bool, filesize)
		for i := range d {
			isData[i] = d[i].bytetype == DATA
		}
		var isCode []bool
		isCode, c.notes = trace(c, data, isData)
		for i := range d {
			if !isCode[i] {
				d[i].bytetype = DATA
			}
		}
	}

	// Finally, split into runs of the same byte type
	start := 0

	for i := 1; i <= len(d); i++ {
		if i == len(d) || d[i].bytetype != d[start].bytetype {
			r = append(r, d[start:i])
			start = i
		}
	}

	c.blocks = r
	return c, nil
}

type Comment struct {
	address int
	comment string
	applied bool
}

// Go through the target file, saving all comments and their address.  Also returns
// a description of each line which has a comment we can't re-apply, either because it
// isn't at the comment column or because the line doesn't start with an address.
func saveComments(targetFilename string, commentCol int) ([]Comment, []string, error) {
	f, err := os.Open(targetFilename)

	if err != nil {
		return nil, nil, err
	}

	defer f.Close()

	comments := make([]Comment, 0, 10)
	var skipped []string
	s := bufio.NewScanner(f)

	for lineNum := 1; s.Scan(); lineNum++ {
		l := s.Text()
		// The disassembly itself never contains a semicolon, so any we find is a comment
		firstCol := strings.Index(l, ";")
		if firstCol == -1 {
			continue
		}
		if len(l) <= commentCol || l[commentCol] != ';' {
			skipped = append(skipped, fmt.Sprintf("line %d: comment at column %d, expected %d: %s", lineNum, firstCol, commentCol, l))
			continue
		}
		a, err := strconv.ParseInt(strings.SplitN(l, " ", 2)[0], 16, 0)
		if err != nil {
			skipped = append(skipped, fmt.Sprintf("line %d: no address for comment: %s", lineNum, l))
			continue
		}
		comments = append(comments, Comment{address: int(a), comment: l[firstCol+1:]})
	}

	if err := s.Err(); err != nil {
		return nil, nil, err
	}

	return comments, skipped, nil
}

// Write the output via a temporary file, so a failure part way through can't damage an
// existing target.  If backup is set, the existing target is first copied to <target>.bak
func writeOutput(targetFilename string, output []byte, backup bool) error {
	// If the target is a symlink, replace the file it points to rather than the link
	if resolved, err := filepath.EvalSymlinks(targetFilename); err == nil {
		targetFilename = resolved
	}

	var perm os.FileMode = 0666
	if fi, err := os.Stat(targetFilename); err == nil {
		perm = fi.Mode().Perm()
	}

	if backup {
		old, err := os.ReadFile(targetFilename)
		if err != nil {
			return err
		}
		if err := os.WriteFile(targetFilename+".bak", old, perm); err != nil {
			return err
		}
	}

	tempFilename := targetFilename + ".tmp"
	if err := os.WriteFile(tempFilename, output, perm); err != nil {
		os.Remove(tempFilename)
		return err
	}
	if err := os.Rename(tempFilename, targetFilename); err != nil {
		os.Remove(tempFilename)
		return err
	}
	return nil
}

func getCommentForAddress(address int, comments []Comment) *Comment {
	for i := range comments {
		if comments[i].address == address {
			return &comments[i]
		}
	}
	return nil
}

func dis(data []byte, baseAddress int, asmType int, writer io.Writer, comments []Comment, commentColumn int, nmos bool) error {
	var currentOffset = 0
	var totalBytes = len(data)
	last := false

	for currentOffset < totalBytes {
		var thisByte byte = data[currentOffset]
		name, mode := decode(thisByte, nmos)
		var bytesRequired = operandBytes(mode)

		if asmType == DATA {
			bytesRequired = 0
			mode = IMP
			name = I_XXX
		}

		var outputStr = fmt.Sprintf("%02X ", baseAddress+currentOffset)
		outputComment := getCommentForAddress(baseAddress+currentOffset, comments)

		// If we do not have enough bytes in this slice to disassemble this instruction, drop out here
		if (currentOffset + bytesRequired) >= totalBytes {
			bytesRequired = totalBytes - currentOffset
			last = true
		}

		for i := 0; i < 3; i++ {
			if i <= bytesRequired && currentOffset+i < len(data) {
				outputStr += fmt.Sprintf("%02X ", data[currentOffset+i])
			} else {
				outputStr += "   "
			}
		}

		if last {
			outputStr += "???"
		} else {
			if asmType == CODE {
				outputStr += opstring[name]
			} else {
				outputStr += fmt.Sprintf("EQUB %02d", data[currentOffset])
			}

			currentOffset++

			switch mode {
			//case IMP:
			case IMPA:
				outputStr += " A"
			case BRA:
				branchRange := int(int8(data[currentOffset])) + 1
				branchTarget := (currentOffset + branchRange) + baseAddress
				outputStr += fmt.Sprintf(" &%04X", branchTarget)
				currentOffset++
			case IMM:
				outputStr += fmt.Sprintf(" #&%02X", data[currentOffset])
				currentOffset++
			case ZP:
				outputStr += fmt.Sprintf(" &%02X", data[currentOffset])
				currentOffset++
			case ZPX:
				outputStr += fmt.Sprintf(" &%02X,X", data[currentOffset])
				currentOffset++
			case ZPY:
				outputStr += fmt.Sprintf(" &%02X,Y", data[currentOffset])
				currentOffset++
			case IND:
				outputStr += fmt.Sprintf(" (&%02X)", data[currentOffset])
				currentOffset++
			case INDX:
				outputStr += fmt.Sprintf(" (&%02X,X)", data[currentOffset])
				currentOffset++
			case INDY:
				outputStr += fmt.Sprintf(" (&%02X),Y", data[currentOffset])
				currentOffset++
			case ABS:
				outputStr += fmt.Sprintf(" &%02X%02X", data[currentOffset+1], data[currentOffset+0])
				currentOffset += 2
			case ABSX:
				outputStr += fmt.Sprintf(" &%02X%02X,X", data[currentOffset+1], data[currentOffset+0])
				currentOffset += 2
			case ABSY:
				outputStr += fmt.Sprintf(" &%02X%02X,Y", data[currentOffset+1], data[currentOffset+0])
				currentOffset += 2
			case IND16:
				outputStr += fmt.Sprintf(" (&%02X%02X)", data[currentOffset+1], data[currentOffset+0])
				currentOffset += 2
			case IND1X:
				outputStr += fmt.Sprintf(" (&%02X%02X,X)", data[currentOffset+1], data[currentOffset+0])
				currentOffset += 2
			}
		}

		if outputComment != nil {
			formatStr := fmt.Sprintf("%%-%ds", commentColumn)
			outputStr = fmt.Sprintf(formatStr, outputStr)
			outputStr += ";"
			outputStr += outputComment.comment
			outputComment.applied = true
		}

		_, err := io.WriteString(writer, outputStr+"\n")

		if err != nil {
			return err
		}

		if last {
			break
		}
	}

	return nil
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// Run the program, returning the exit code: 0 for success, 1 for an error or 2 for bad
// usage.  Only a dry run's disassembly goes to stdout; all messages go to stderr.
func run(args []string, stdout io.Writer, stderr io.Writer) int {
	flags := flag.NewFlagSet("bbc-disgo", flag.ContinueOnError)
	flags.SetOutput(stderr)

	wipeComments := flags.Bool("wipe", false, "Erase all comments")
	commentColumn := flags.Int("column", 28, "Column number for comments")
	useConsole := flags.Bool("dry", false, "Dry run (output to stdout rather than the specifed file)")
	sourceOutput := flags.String("source", "", "Also write source which can be reassembled to this `file`")
	assembler := flags.String("asm", BARON, "The `assembler` to write source for (baron or beebasm)")

	usageFunc := func() {
		fmt.Fprintln(stderr, "Usage: bbc-disgo [options] <control file>")
		fmt.Fprintf(stderr, "Options:\n")
		flags.PrintDefaults()
	}

	flags.Usage = usageFunc

	if err := flags.Parse(args); errors.Is(err, flag.ErrHelp) {
		return 0
	} else if err != nil {
		return 2
	}

	if flags.NArg() != 1 {
		usageFunc()
		return 2
	}

	if *assembler != BARON && *assembler != BEEBASM {
		fmt.Fprintf(stderr, "Unknown assembler %q (use baron or beebasm)\n", *assembler)
		return 2
	}

	control, err := parseControlFile(flags.Arg(0))

	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	sourceFilename, targetFilename := control.loadFile, control.saveFile
	fmt.Fprintln(stderr, "Looking at", sourceFilename)

	data, err := os.ReadFile(sourceFilename)

	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	if len(control.entries) > 0 {
		found := 0
		for _, block := range control.blocks {
			if block[0].bytetype == CODE {
				found += len(block)
			}
		}
		fmt.Fprintf(stderr, "Found %d bytes of code from %d entry points\n", found, len(control.entries))
		for _, v := range control.notes {
			fmt.Fprintln(stderr, "Check", v)
		}
	}

	var comments []Comment
	var skipped []string

	if *commentColumn < 28 {
		fmt.Fprintln(stderr, "Comment column too low; defaulting to 28")
		*commentColumn = 28
	}

	if !*wipeComments {
		comments, skipped, err = saveComments(targetFilename, *commentColumn)
		if errors.Is(err, os.ErrNotExist) {
			fmt.Fprintln(stderr, "No existing comments (new output file)")
		} else if err != nil {
			// Don't carry on, as we'd overwrite comments we couldn't read
			fmt.Fprintln(stderr, "Cannot read comments:", err)
			return 1
		} else {
			fmt.Fprintln(stderr, "Found", len(comments), "comments in", targetFilename)
		}
	}

	var of io.Writer
	var output bytes.Buffer

	if !*useConsole {
		if len(targetFilename) == 0 {
			fmt.Fprintln(stderr, "No output file specified (use -dry to output to console)")
			return 1
		}
		of = &output
	} else {
		of = stdout
	}

	for _, v := range control.blocks {
		thisSlice := data[v[0].offset : 1+v[len(v)-1].offset]
		var thisSliceType string
		if v[0].bytetype == 0 {
			thisSliceType = "data"
		} else if v[0].bytetype == 1 {
			thisSliceType = "code"
		} else {
			thisSliceType = "undefined"
		}
		fmt.Fprintf(stderr, "Disassembling slice length %d address 0x%x type %s\n", len(thisSlice), v[0].address, thisSliceType)
		if err := dis(thisSlice, v[0].address, v[0].bytetype, of, comments, *commentColumn, control.nmos); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	}

	// Print out comments which haven't been re-applied
	commentsApplied := 0
	for _, v := range comments {
		if !v.applied {
			fmt.Fprintf(stderr, "Comment (originally at 0x%x) not applied: %s\n", v.address, v.comment)
		} else {
			commentsApplied++
		}
	}
	for _, v := range skipped {
		fmt.Fprintln(stderr, "Comment not applied,", v)
	}

	if !*useConsole {
		// Only back up when comments would be lost, so that a later clean run doesn't
		// replace the backup which still has them
		backup := len(skipped) > 0 || commentsApplied < len(comments)
		if err := writeOutput(targetFilename, output.Bytes(), backup); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if backup {
			fmt.Fprintln(stderr, "Previous output, including comments not applied, saved to", targetFilename+".bak")
		}
		if !*wipeComments {
			fmt.Fprintln(stderr, "Applied", commentsApplied, "comments to", targetFilename)
		}
	}

	if *sourceOutput != "" {
		var source bytes.Buffer
		if err := writeSource(&source, *assembler, control, data, comments); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if err := writeOutput(*sourceOutput, source.Bytes(), false); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintln(stderr, "Wrote", *assembler, "source to", *sourceOutput)
	}

	fmt.Fprintln(stderr, "OK")
	return 0
}
