package crx2rnx

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
)

// Recover values of orders 1 to order from the difference of the highest order,
// which is stored at index 0, and the values v0 of the previous epoch.
// shift is 0 if the order has just been increased, and 1 otherwise.
func (v *value) integrate(v0 *value, order, shift int, unit int64) {
	for i := 0; i < order; i++ {
		v.upper[i+1] = v.upper[i] + v0.upper[i+shift]
		v.lower[i+1] = v.lower[i] + v0.lower[i+shift]
		v.upper[i+1] += v.lower[i+1] / unit // to avoid overflow
		v.lower[i+1] %= unit
	}
}

// Read the clock line and recover the clock offset (including the pico-second part).
func (d *decoder) readClock() error {
	clk, picoSec := d.line, []byte(nil)

	// "[clock] [picosec]" since CRINEX 3.1
	if d.crxVerFull >= 31 {
		clk, picoSec, _ = bytes.Cut(clk, []byte{' '})
	}

	if len(clk) == 0 {
		d.clkOrder = -1
	} else {
		if len(clk) >= 2 && clk[1] == '&' { // arc initialization
			if !isDigit(clk[0]) || int(clk[0]-'0') > maxDiffOrder {
				return fmt.Errorf("invalid difference order, which should be no more than %d", maxDiffOrder)
			}

			d.clkArcOrder = int(clk[0] - '0')
			d.clkOrder = -1
			clk = clk[2:]
		}

		if !splitInt(clk, 8, &d.clk.upper[0], &d.clk.lower[0]) {
			return fmt.Errorf("invalid clock offset `%s`", clk)
		}

		shift := 1

		if d.clkOrder < d.clkArcOrder {
			d.clkOrder++
			shift = 0
		}

		d.clk.integrate(&d.clk0, d.clkOrder, shift, 1e8)
	}

	// the pico-second part is kept unchanged
	if len(picoSec) > 0 {
		if len(picoSec) > 5 {
			return fmt.Errorf("pico-second part `%s` out of range", picoSec)
		}

		d.picoSec = repair(d.picoSec, picoSec)
	}

	return nil
}

// Make the signs of upper and lower the same (or zero), where the value is upper*unit+lower.
func sameSign(upper, lower, unit int64) (int64, int64) {
	if upper < 0 && lower > 0 {
		return upper + 1, lower - unit
	} else if upper > 0 && lower < 0 {
		return upper - 1, lower + unit
	}

	return upper, lower
}

// Append the clock offset given by upper digits and lower 8 digits.
// `shift` is the number of decimal digits in the upper digits, i.e., 1 for RINEX 2 and 4 for RINEX 3.
func appendClock(out []byte, upper, lower int64, shift int) ([]byte, error) {
	upper, lower = sameSign(upper, lower, 1e8)

	// add one more digit to handle '-0'(RINEX2) or '-0000'(RINEX3)
	// AT LEAST fractional parts are filled with 0
	extra := int64(1)

	if lower < 0 {
		extra, lower = -1, -lower
	}

	var buf [24]byte
	digits := appendZeroPadded(buf[:0], upper*10+extra, shift+1)
	n := len(digits) - 1 // number of characters excluding the additional digit
	start := len(out)

	out = append(out, ' ', ' ', '.')
	out = append(out, digits[n-shift:n]...)

	if n > shift {
		out[start+1] = digits[n-shift-1]

		if n > shift+1 {
			out[start] = digits[n-shift-2]

			if n > shift+2 {
				return out, errors.New("clock offset out of range")
			}
		}
	}

	return appendZeroPadded(out, lower, 8), nil
}

// Append `v` with at least `n` digits, like `%.*d`.
func appendZeroPadded(out []byte, v int64, n int) []byte {
	if v < 0 {
		out = append(out, '-')
		v = -v
	}

	var buf [20]byte
	digits := strconv.AppendInt(buf[:0], v, 10)

	for i := len(digits); i < n; i++ {
		out = append(out, '0')
	}

	return append(out, digits...)
}

// Append `v` right-justified in a field of width `n`, like `%*d`.
func appendSpacePadded(out []byte, v int64, n int) []byte {
	var buf [20]byte
	return appendRight(out, strconv.AppendInt(buf[:0], v, 10), n)
}

// Parse the decimal integer `b`, and split it into the upper digits and the lower `n` digits,
// both of which have the sign of `b`.
func splitInt(b []byte, n int, upper, lower *int64) bool {
	neg := len(b) > 0 && b[0] == '-'

	if neg {
		b = b[1:]
	}

	cut := max(len(b)-n, 0)
	u, ok1 := parseDigits(b[:cut])
	l, ok2 := parseDigits(b[cut:])

	if !ok1 || !ok2 || len(b) == 0 {
		return false
	}

	if neg {
		u, l = -u, -l
	}

	*upper, *lower = u, l
	return true
}
