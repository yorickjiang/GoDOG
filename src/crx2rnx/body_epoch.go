package crx2rnx

import (
	"fmt"
	"slices"
)

// Check the recovered epoch line, and return the number of satellites.
func (d *decoder) checkEpoch() (int, bool) {
	if len(d.epochLine) <= d.yearMonIdx+25 ||
		d.epochLine[0] != d.rnxEpochSym ||
		d.epochLine[d.yearMonIdx+23] != ' ' ||
		d.epochLine[d.yearMonIdx+24] != ' ' ||
		!isDigit(d.epochLine[d.yearMonIdx+25]) {
		return 0, false
	}

	n, ok := parseField(d.epochLine, d.satNumIdx, 3)
	satNum := int(n)

	if !ok || satNum < 0 || satNum > 0 && len(d.epochLine) < d.satListIdx+3*satNum {
		return 0, false
	}

	return satNum, true
}

// Set the satellite list of the current epoch, and the information of each satellite.
func (d *decoder) setSatInfo(satNum int) error {
	d.sats = resizeSlice(d.sats, satNum)
	d.infos = resizeSlice(d.infos, satNum)
	list := d.epochLine[d.satListIdx:]

	for i := range d.sats {
		sat := prn(list[3*i : 3*i+3])
		n := d.obsTypeNum[0]

		if d.rnxVer >= 3 {
			n = d.obsTypeNum[sat[0]]
		}

		if n <= 0 {
			return fmt.Errorf("GNSS system of `%s` is not defined in the header", sat[:])
		}

		d.sats[i] = sat
		d.infos[i] = satInfo{obsTypeNum: n, oldIdx: slices.Index(d.sats0, sat)}
	}

	return nil
}
