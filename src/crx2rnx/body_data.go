package crx2rnx

import (
	"bytes"
	"errors"
	"fmt"
)

// Read the differenced observations of a satellite from `line` into `data`,
// and return the remaining part of `line`, i.e., the differenced flags.
func readData(line []byte, info satInfo, data0 [][]dataField, data []dataField) ([]byte, error) {
	idx := 0

	for j := range data[:info.obsTypeNum] {
		f := &data[j]

		if idx >= len(line) || line[idx] == ' ' {
			f.order, f.arcOrder = -1, -1
			idx++
			continue
		}

		if idx+1 < len(line) && line[idx+1] == '&' { // arc initialization
			if !isDigit(line[idx]) || int(line[idx]-'0') > maxDiffOrder {
				return nil, fmt.Errorf("invalid order of difference, which should be no more than %d", maxDiffOrder)
			}

			f.order, f.arcOrder = -1, int(line[idx]-'0')
			idx += 2
		} else if info.oldIdx < 0 {
			return nil, errors.New("new satellite, but the data arc is not initialized")
		} else if old := data0[info.oldIdx]; j >= len(old) || old[j].arcOrder < 0 {
			return nil, errors.New("the data field in the previous epoch is blank, but the arc is not initialized")
		} else {
			f.order, f.arcOrder = old[j].order, old[j].arcOrder
		}

		end := bytes.IndexByte(line[idx:], ' ')

		if end < 0 {
			end = len(line)
		} else {
			end += idx
		}

		if !splitInt(line[idx:end], 5, &f.upper[0], &f.lower[0]) {
			return nil, fmt.Errorf("invalid observation `%s`", line[idx:end])
		}

		idx = end + 1
	}

	return line[min(idx, len(line)):], nil
}

// Recover the observations of a satellite from their differences.
func repairData(info satInfo, data0 [][]dataField, data []dataField) {
	for j := range data[:info.obsTypeNum] {
		f := &data[j]

		if f.arcOrder < 0 {
			continue
		}

		shift := 1

		if f.order < f.arcOrder {
			f.order++
			shift = 0
		}

		if f.order > 0 {
			f.integrate(&data0[info.oldIdx][j].value, f.order, shift, 1e5)
		}
	}
}

// Recover the flags of the i-th satellite from the differenced flags `dflags`.
func (d *decoder) repairFlags(i int, dflags []byte) {
	info, flags := d.infos[i], d.flags[i][:0]

	if info.oldIdx >= 0 {
		flags = append(flags, d.flags0[info.oldIdx]...)
	}

	flags = repair(flags, dflags)

	for len(flags) < 2*info.obsTypeNum {
		flags = append(flags, ' ')
	}

	d.flags[i] = flags[:2*info.obsTypeNum]
}

// Append the observation records of the i-th satellite.
func (d *decoder) appendSat(out []byte, i int) (_ []byte, err error) {
	info, flags := d.infos[i], d.flags[i]

	if d.rnxVer >= 3 {
		out = append(out, d.sats[i][:]...)
	}

	for j, f := range d.data[i][:info.obsTypeNum] {
		if f.arcOrder >= 0 {
			if out, err = appendObs(out, f.upper[f.order], f.lower[f.order], flags[2*j], flags[2*j+1]); err != nil {
				return out, err
			}
		} else if d.crxVer == 1 { // CRINEX 1 assumes that flags are always blank if data field is blank
			out = append(out, "                "...)
			flags[2*j], flags[2*j+1] = ' ', ' '
		} else { // CRINEX 3 evaluates flags independently
			out = append(out, "              "...)
			out = append(out, flags[2*j], flags[2*j+1])
		}

		if j+1 == info.obsTypeNum || d.rnxVer == 2 && (j+1)%5 == 0 {
			out = append(bytes.TrimRight(out, " "), '\n')
		}
	}

	return out, nil
}

// Append the observation given by upper digits and lower 5 digits in the format F14.3,
// followed by the flags.
func appendObs(out []byte, upper, lower int64, flag1, flag2 byte) ([]byte, error) {
	upper, lower = sameSign(upper, lower, 1e5)
	neg := lower < 0

	if neg {
		lower = -lower
	}

	if upper != 0 { // e.g., 123.456, -123.456
		out = appendSpacePadded(out, upper, 8)
		out = append(out, ' ')
		out = appendZeroPadded(out, lower, 5)
		out = append(out, flag1, flag2)
		n := len(out)
		out[n-8] = out[n-7]
		out[n-7] = out[n-6]
		out[n-6] = '.'

		if upper > 99999999 || upper < -9999999 {
			return out, errors.New("observation out of range")
		}

		return out, nil
	}

	out = append(out, "         "...)
	out = appendZeroPadded(out, lower, 5)
	out = append(out, flag1, flag2)
	n := len(out)

	if out[n-7] != '0' { // e.g., 12.345, -2.345
		out[n-8] = out[n-7]
		out[n-7] = out[n-6]

		if neg {
			out[n-9] = '-'
		}
	} else if out[n-6] != '0' { // e.g., 1.234, -1.234
		out[n-7] = out[n-6]

		if neg {
			out[n-8] = '-'
		}
	} else if neg { // e.g., .123, -.123
		out[n-7] = '-'
	} else {
		out[n-7] = ' '
	}

	out[n-6] = '.'
	return out, nil
}
