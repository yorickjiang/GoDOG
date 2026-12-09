/*
A package used to recover a RINEX file from a Compact RINEX (CRINEX) file.
It is compatible with CRX2RNX 4.2.0, and deals with CRINEX 1.0, 3.0 and 3.1.

Reference:
 1. Hatanaka, Y. (2008), A Compression Format and Tools for GNSS Observation Data,
    Bulletin of the Geospatial Information Authority of Japan, 55, 21-30.
    (available at https://www.gsi.go.jp/ENGLISH/Bulletin55.html)
*/
package crx2rnx

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The default name of the RINEX file recovered from the CRINEX file, i.e.,
// [.??d] -> [.??o], [.??D] -> [.??O], [.crx] -> [.rnx] and [.CRX] -> [.RNX].
func RNXName(src string) (string, error) {
	ext := filepath.Ext(src)
	base := src[:len(src)-len(ext)]

	switch {
	case ext == ".CRX":
		return base + ".RNX", nil
	case strings.EqualFold(ext, ".crx"):
		return base + ".rnx", nil
	case len(ext) == 4 && ext[3] == 'd':
		return base + ext[:3] + "o", nil
	case len(ext) == 4 && ext[3] == 'D':
		return base + ext[:3] + "O", nil
	}

	return "", fmt.Errorf("invalid extension of `%s`, which should be [.??d], [.??D], [.crx] or [.CRX]", src)
}

// Recover the RINEX file from the CRINEX file. `dst` is removed if an error occurs.
func CRX2RNX(src, dst string) (err error) {
	fi, err := os.Open(src)

	if err != nil {
		return err
	}

	defer fi.Close()

	fo, err := os.Create(dst)

	if err != nil {
		return err
	}

	defer fo.Close()

	d := &decoder{
		scanner: bufio.NewScanner(fi),
		writer:  bufio.NewWriterSize(fo, 64*1024),
	}

	defer d.writer.Flush()

	if err := d.header(); err != nil {
		return fmt.Errorf("failed to recover the header at line %d `%s`. %w", d.nl, d.line, err)
	}

	if err := d.body(); err != nil {
		return fmt.Errorf("failed to recover the body at line %d `%s`. %w", d.nl, d.line, err)
	}

	return nil
}
