package crx2rnx

import (
	"bytes"
	"errors"
	"fmt"
)

// Check whether `line` is an initialized epoch line in the CRINEX file.
func (d *decoder) isInitEpoch(line []byte) bool {
	if len(line) <= d.yearMonIdx+25 || line[0] != d.crxEpochSym || !isDigit(line[d.yearMonIdx+25]) {
		return false
	}

	for _, j := range [...]int{0, 3, 6, 9, 12, 23, 24} {
		if line[d.yearMonIdx+j] != ' ' {
			return false
		}
	}

	return true
}

// Skip lines until an initialized epoch is found, and write a comment about it.
func (d *decoder) skip() error {
	for d.next() {
		if d.isInitEpoch(d.line) {
			d.reread = true
			break
		}
	}

	if err := d.scanner.Err(); err != nil {
		return err
	}

	text := "  *** Some epochs are skipped by CRX2RNX ***"

	if d.rnxVer == 2 {
		fmt.Fprintf(d.writer, "%29d%3d\n%-60sCOMMENT\n", 4, 1, text)
	} else {
		fmt.Fprintf(d.writer, ">%31d%3d\n%-60sCOMMENT\n", 4, 1, text)
	}

	return nil
}

// Write the epoch line with an event flag > 1, and the special records following it.
func (d *decoder) event() error {
	d.writeLine(d.line)

	if len(d.line) > d.satNumIdx {
		n, ok := parseField(d.line, d.satNumIdx, 3)

		if !ok {
			return errors.New("invalid number of special records")
		}

		for i := int64(0); i < n; i++ {
			if err := d.mustNext(); err != nil {
				return err
			}

			if err := d.parseObsTypes(d.line); err != nil {
				return err
			}

			d.writeLine(d.line)
		}
	}

	d.mustInit = true
	return nil
}

// Write the recovered records of one epoch.
func (d *decoder) writeOneEpoch() (err error) {
	out, e := d.out[:0], d.epochLine

	if d.rnxVer == 2 {
		if d.clkOrder >= 0 {
			out = appendLeft(out, e, 68)

			if out, err = appendClock(out, d.clk.upper[d.clkOrder], d.clk.lower[d.clkOrder], d.clkShift); err != nil {
				return err
			}
		} else {
			out = append(out, e[:min(len(e), 68)]...)
		}

		out = append(out, '\n')

		// continuation lines of the satellite list
		for i, n := 68, len(d.sats)-12; n > 0; i, n = i+36, n-12 {
			out = append(out, "                                "...)
			out = append(out, e[i:min(len(e), i+36)]...)
			out = append(out, '\n')
		}
	} else {
		hasPicoSec := d.crxVerFull >= 31 && len(d.picoSec) > 0

		if d.clkOrder >= 0 || hasPicoSec {
			out = appendLeft(out, e, 41)

			if d.clkOrder < 0 {
				out = append(out, "               "...)
			} else if out, err = appendClock(out, d.clk.upper[d.clkOrder], d.clk.lower[d.clkOrder], d.clkShift); err != nil {
				return err
			}

			if hasPicoSec {
				out = append(out, ' ')
				out = appendRight(out, d.picoSec, 5)
			}
		} else {
			out = bytes.TrimRight(append(out, e[:min(len(e), 41)]...), " ")
		}

		out = append(out, '\n')
	}

	for i := range d.sats {
		if out, err = d.appendSat(out, i); err != nil {
			return err
		}
	}

	d.out = out
	_, err = d.writer.Write(out)

	return err
}

// Recover records of one epoch, including the epoch line, satellite list, clock offset, and observation data.
func (d *decoder) decodeOneEpoch() error {
	if len(d.line) > 0 && d.line[0] == d.crxEpochSym {
		d.line[0] = d.rnxEpochSym

		if len(d.line) > d.eventFlagIdx && d.line[d.eventFlagIdx] != '0' && d.line[d.eventFlagIdx] != '1' {
			return d.event()
		}

		d.mustInit = false
		d.epochLine = d.epochLine[:0] // initialize the epoch
		d.sats0 = d.sats0[:0]         // initialize all the satellite arcs
	} else if d.mustInit {
		return errors.New("uninitialized epoch after an event")
	}

	d.epochLine = bytes.TrimRight(repair(d.epochLine, d.line), " ")
	satNum, ok := d.checkEpoch()

	if !ok {
		return d.skip()
	}

	if err := d.setSatInfo(satNum); err != nil {
		return err
	}

	// clock line
	if err := d.mustNext(); err != nil {
		return err
	}

	if err := d.readClock(); err != nil {
		return err
	}

	// data lines
	d.data = resizeSlice(d.data, satNum)
	d.flags = resizeSlice(d.flags, satNum)

	for i, info := range d.infos {
		if err := d.mustNext(); err != nil {
			return err
		}

		d.data[i] = resizeSlice(d.data[i], info.obsTypeNum)
		dflags, err := readData(d.line, info, d.data0, d.data[i])

		if err != nil {
			return err
		}

		d.repairFlags(i, dflags)
		repairData(info, d.data0, d.data[i])
	}

	if err := d.writeOneEpoch(); err != nil {
		return err
	}

	// the current epoch becomes the previous one
	d.sats0, d.sats = d.sats, d.sats0
	d.data0, d.data = d.data, d.data0
	d.flags0, d.flags = d.flags, d.flags0
	d.clk0 = d.clk

	return nil
}

// Read the CRINEX body, and write the RINEX body.
func (d *decoder) body() error {
	if d.rnxVer == 2 {
		d.crxEpochSym, d.rnxEpochSym = '&', ' '
		d.yearMonIdx, d.eventFlagIdx, d.satNumIdx, d.satListIdx = 3, 28, 29, 32
		d.clkShift = 1
	} else {
		d.crxEpochSym, d.rnxEpochSym = '>', '>'
		d.yearMonIdx, d.eventFlagIdx, d.satNumIdx, d.satListIdx = 6, 31, 32, 41
		d.clkShift = 4
	}

	for d.next() {
		// skip escape lines of CRINEX 3
		if d.crxVer == 3 && len(d.line) > 0 && d.line[0] == '&' {
			continue
		}

		if err := d.decodeOneEpoch(); err != nil {
			return err
		}
	}

	return d.scanner.Err()
}

// Apply the differential text `diff` to the text `old`, and return the updated text.
// A space in `diff` keeps the character in `old`, and `&` turns it into a space.
func repair(old, diff []byte) []byte {
	if len(old) < len(diff) {
		old = append(old, diff[len(old):]...)
	}

	for i, c := range diff {
		if c == '&' {
			old[i] = ' '
		} else if c != ' ' {
			old[i] = c
		}
	}

	return old
}

// Append `s` left-justified in a field of width `n`, like `%-*.*s`.
func appendLeft(out, s []byte, n int) []byte {
	out = append(out, s[:min(len(s), n)]...)

	for i := len(s); i < n; i++ {
		out = append(out, ' ')
	}

	return out
}

// Append `s` right-justified in a field of width `n`, like `%*.*s`.
func appendRight(out, s []byte, n int) []byte {
	for i := len(s); i < n; i++ {
		out = append(out, ' ')
	}

	return append(out, s[:min(len(s), n)]...)
}

// Return s with length n, reusing its underlying array and elements if possible.
func resizeSlice[T any](s []T, n int) []T {
	if cap(s) < n {
		return append(s[:cap(s)], make([]T, n-cap(s))...)
	}

	return s[:n]
}
