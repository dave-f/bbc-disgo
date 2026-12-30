# bbc-disgo
A simple 6502 disassembler written in Go

# Use
The program is intended to be a cheap and cheerful 6502 disassembler for getting output in a format I wanted, and also as an exercise in writing some Go.

Invoke the program by passing the filename of the control file:

````
./bbc-disgo <filename>
````

The program uses a "control file" which specifies which file to process as well as a base address and which parts of the file are data.  It also specifies the output file and by default the program will look at the output file first to parse comments out in order to re-apply them.

# Command line arguments

The tool has one required argument, the filename of the control file (see below).

However there are a few options too:

````
--wipe     Don't parse comments out of the target file, ie. wipe all comments (default off)
--column n Look for comment indicator (currently ';') at specified column (default 28)
--source f Also write source which can be reassembled to the file f (see below)
--asm x    The assembler to write source for: baron or beebasm (default baron)
--dry      Write disassembly to stdout rather than the target file (default off)
````

If any existing comments can't be re-applied (for example, the `;` isn't at the expected column) they are listed, and the previous output is kept as `<output file>.bak`.  No backup is made with `--wipe`.

Messages are written to stderr, so the output of `--dry` can be piped or redirected.  The exit code is 0 for success, 1 for an error or 2 for incorrect usage.

# Control file commands

The control file supports these commands:

````
load <string>           Specifies the input file (ie. a 6502 binary)
base <address>          Set the base address
exec <address>          Set the execution address (only used for --source)
data <address>,<length> Mark the range at address,length as data
save <string>           Set the output file
cpu <6502|65c02>        Set the processor (default 65c02).  With 6502, the 65C02's extra
                        instructions are undefined
words <address>,<count>[,<stride>]
                        Mark a table of 16 bit addresses as data.  Each is stride bytes
                        after the last (default 2)
entry <address>         Find the code by following it from this address (see below)
entries <address>,<count>[,<stride>]
                        The same as words, for a table of addresses of code.  Each one is
                        also an entry
split <low>,<high>[,<before>]
                        The immediate instructions at low and high load the two halves of
                        an address.  If given, before is how far that value is before the
                        address it's really for, eg. 1 for a loop which counts down to 1
reloc <address>,<length>,<runtime>
                        The range at address,length is moved to runtime before it's used
label <address> <name>  Name an address
````

Any other command is an error.  Blank lines and lines starting with `#` or `;` are ignored.

Numbers (ie `address` and `length`) can be decimal or hex (prefixed with `0x`).  See `example-control-file` for an example of a control file.

# Finding the code

Normally everything is code unless it's marked with `data` or `words`.  If there are any `entry` or `entries` commands, it's the other way round: only code which can be reached from those addresses is treated as code, and the rest is data.  Anything marked as data stays that way.

For example, `entry 0x1900` follows the program from `0x1900`, including both sides of each branch and every subroutine.  Places which need checking are listed:

- Jumps through an address in memory, eg. `JMP (&70)`.  Add an `entry` for each place it can go, or `entries` if there's a table of them.
- Code which leads into data, an undefined instruction or the middle of another instruction.  This can happen when a subroutine never returns or is followed by its parameters, or a branch is always taken.  Marking what follows as `data` stops it there.

Code which is only used as an interrupt or event handler, through a MOS vector or when Break is pressed (`*FX 247`) also needs an `entry`.  Code which is never used is left as data.

As with `label`, the address for `entry` is the one used when the program runs, ie. after any `reloc`.

# Reassembling

With `--source`, the program is also written out as source for [baron](https://github.com/waitingforvsync/baron), or [beebasm](https://github.com/stardot/beebasm) with `--asm beebasm`, which should assemble to an identical file.  Labels are made for every address that's referred to, and comments are copied from the target file.  The file is overwritten each time, and is written even with `--dry`.

The `split`, `reloc` and `label` commands only affect this source.  The addresses for `label` are the ones used when the program runs, ie. after any `reloc`; all the others are where the file loads.

Addresses which are loaded in two halves (eg. `LDA #&46` and `LDA #&28`) can't be spotted automatically, so are left as numbers unless there's a `split` command for them.  These need finding before moving any code.

# Example output

The example control file sets the base to `0x2000` and the first 9 bytes as data.  This will output 9 `EQUB` statements at the start of the file, and treat the rest as code, for example:

````
2000 00       EQUB 00
2001 01       EQUB 01
2002 13       EQUB 19
2003 F2       EQUB 242
2004 BB       EQUB 187
2005 CD       EQUB 205
2006 CB       EQUB 203
2007 7F       EQUB 127
2008 31       EQUB 49
2009 A9 16    LDA #&16
200B 20 EE FF JSR &FFEE
200E A9 02    LDA #&02
2010 20 EE FF JSR &FFEE
...
````

# Credits
I pulled out the 6502 definitions from https://github.com/hoglet67/AtomBusMon

6502 reference from https://www.masswerk.at/6502/6502_instruction_set.html
