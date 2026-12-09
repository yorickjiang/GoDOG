package crx2rnx

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"slices"
)

const maxDiffOrder = 5 // maximum order of difference to be dealt with

type prn [3]byte

// value holds a value split into upper digits and lower digits for each difference order.
type value struct {
	upper [maxDiffOrder + 1]int64
	lower [maxDiffOrder + 1]int64 // lower 8 digits for clock offsets, lower 5 digits for observations
}

// dataField holds an observation.
type dataField struct {
	value
	order    int
	arcOrder int // < 0 means that the field is blank
}

type satInfo struct {
	obsTypeNum int // number of observation types
	oldIdx     int // index in the satellite list of the previous epoch, -1 for a new satellite
}

type decoder struct {
	scanner *bufio.Scanner
	writer  *bufio.Writer
	nl      int64  // number of lines read
	line    []byte // current line without trailing blanks
	reread  bool   // whether next returns the current line again

	crxVer     int      // 1 or 3
	crxVerFull int      // 10, 30 or 31
	rnxVer     int      // 2, 3 or 4
	obsTypeNum [256]int // number of observation types for each GNSS system, [0] for RINEX 2

	crxEpochSym  byte // symbol indicating the beginning of an epoch in the CRINEX file
	rnxEpochSym  byte // symbol indicating the beginning of an epoch in the RINEX file
	yearMonIdx   int  // index of the space between "year" and "month" in the epoch line
	eventFlagIdx int  // index of the event flag in the epoch line
	satNumIdx    int  // index of the number of satellites in the epoch line
	satListIdx   int  // index of the satellite list in the epoch line
	clkShift     int  // number of decimal digits of the clock offset in the upper digits

	mustInit    bool      // whether the next epoch must be initialized, i.e., after an event
	epochLine   []byte    // recovered epoch line including the satellite list
	sats, sats0 []prn     // satellite lists of the current and the previous epochs
	infos       []satInfo // [i], i for satellite
	clk, clk0   value     // clock offsets of the current and the previous epochs
	clkArcOrder int
	clkOrder    int           // < 0 means that there is no clock offset
	picoSec     []byte        // recovered pico-second part of the epoch (CRINEX 3.1)
	data, data0 [][]dataField // [i][j], i for satellite, j for observation type
	flags       [][]byte      // [i][2*j:2*j+2], LLI and signal strength
	flags0      [][]byte
	out         []byte // output of an epoch
}

// Read the next line into d.line, and report whether there is one.
func (d *decoder) next() bool {
	if d.reread {
		d.reread = false
		return true
	}

	if !d.scanner.Scan() {
		return false
	}

	d.nl++
	d.line = bytes.TrimRight(d.scanner.Bytes(), " \t")
	return true
}

// Read the next line into d.line, and regard the end of the file as an error.
func (d *decoder) mustNext() error {
	if d.next() {
		return nil
	}

	if err := d.scanner.Err(); err != nil {
		return err
	}

	return errors.New("the file seems to be truncated in the middle")
}

func (d *decoder) writeLine(line []byte) {
	d.writer.Write(line)
	d.writer.WriteByte('\n')
}

// Read the CRINEX header, and write the RINEX header.
func (d *decoder) header() error {
	// CRINEX VERS / TYPE
	if err := d.mustNext(); err != nil {
		return err
	}

	if !hasLabel(d.line, "CRINEX VERS   / TYPE") {
		return errors.New("not a CRINEX file")
	}

	switch string(d.line[:3]) {
	case "1.0", "3.0", "3.1":
		d.crxVer = int(d.line[0] - '0')
		d.crxVerFull = 10*d.crxVer + int(d.line[2]-'0')
	default:
		return errors.New("unsupported CRINEX version, supported versions are `1.0`, `3.0` and `3.1`")
	}

	// CRINEX PROG / DATE
	if err := d.mustNext(); err != nil {
		return err
	}

	// RINEX VERSION / TYPE
	if err := d.mustNext(); err != nil {
		return err
	}

	if !hasLabel(d.line, "RINEX VERSION / TYPE") {
		return errors.New("missing `RINEX VERSION / TYPE`")
	}

	d.rnxVer = int(d.line[5] - '0')

	if d.rnxVer != 2 && d.rnxVer != 3 && d.rnxVer != 4 {
		return errors.New("unsupported RINEX version, supported versions are `2.x`, `3.x` and `4.x`")
	}

	if (d.crxVer == 1) != (d.rnxVer == 2) {
		return errors.New("CRINEX version does not match RINEX version")
	}

	d.writeLine(d.line)

	for !hasLabel(d.line, "END OF HEADER") {
		if err := d.mustNext(); err != nil {
			return err
		}

		if err := d.parseObsTypes(d.line); err != nil {
			return err
		}

		d.writeLine(d.line)
	}

	if d.rnxVer == 2 && d.obsTypeNum[0] == 0 {
		return errors.New("missing `# / TYPES OF OBSERV`")
	}

	if d.rnxVer >= 3 && !slices.ContainsFunc(d.obsTypeNum[1:], func(n int) bool { return n > 0 }) {
		return errors.New("missing `SYS / # / OBS TYPES`")
	}

	return nil
}

// Check whether the RINEX header line has the label.
func hasLabel(line []byte, label string) bool {
	return len(line) > 60 && bytes.HasPrefix(line[60:], []byte(label))
}

// Set the number of observation types if line is the first line of
// "# / TYPES OF OBSERV" (RINEX 2) or "SYS / # / OBS TYPES" (RINEX 3 and 4).
func (d *decoder) parseObsTypes(line []byte) error {
	var sys byte // 0 for RINEX 2
	var field []byte

	if hasLabel(line, "# / TYPES OF OBSERV") && line[5] != ' ' {
		field = line[:6]
	} else if hasLabel(line, "SYS / # / OBS TYPES") && line[0] != ' ' {
		sys, field = line[0], line[3:6]
	} else {
		return nil
	}

	n, ok := parseInt(bytes.TrimSpace(field))

	if !ok || n <= 0 {
		return fmt.Errorf("invalid number of observation types `%s`", field)
	}

	d.obsTypeNum[sys] = int(n)
	return nil
}

func isDigit(c byte) bool {
	return '0' <= c && c <= '9'
}

// Parse a string of at most 18 decimal digits, where empty string gives 0.
func parseDigits(b []byte) (int64, bool) {
	if len(b) > 18 {
		return 0, false
	}

	v := int64(0)

	for _, c := range b {
		if !isDigit(c) {
			return 0, false
		}

		v = v*10 + int64(c-'0')
	}

	return v, true
}

// Parse a decimal integer with an optional leading '+' or '-', where empty string gives 0.
func parseInt(b []byte) (int64, bool) {
	neg := len(b) > 0 && b[0] == '-'

	if len(b) > 0 && (b[0] == '-' || b[0] == '+') {
		b = b[1:]
	}

	v, ok := parseDigits(b)

	if neg {
		v = -v
	}

	return v, ok
}

// Parse the integer in the fixed-width field line[start:start+n], which may be cut off.
func parseField(line []byte, start, n int) (int64, bool) {
	if start >= len(line) {
		return 0, false
	}

	v, ok := parseInt(bytes.TrimSpace(line[start:min(len(line), start+n)]))
	return v, ok
}
