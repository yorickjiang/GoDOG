/*
A package used to decompress files in .gz or .Z format.

Reference:
 1. GNU Gzip 1.13
*/
package unzip

import (
	"compress/gzip"
	"godog/unzip/lzw"
	"io"
	"os"
)

func UnzipGZ(src, dst string) error {
	srcFile, err := os.Open(src)

	if err != nil {
		return err
	}

	defer srcFile.Close()

	reader, err := gzip.NewReader(srcFile)

	if err != nil {
		return err
	}

	defer reader.Close()

	dstFile, err := os.Create(dst)

	if err != nil {
		return err
	}

	defer dstFile.Close()

	_, err = io.Copy(dstFile, reader)

	if err != nil && err != io.EOF {
		return err
	}

	return nil
}

func UnzipZ(src, dst string) error {
	srcFile, err := os.Open(src)

	if err != nil {
		return err
	}

	defer srcFile.Close()

	reader, err := lzw.NewReader(srcFile)

	if err != nil {
		return err
	}

	dstFile, err := os.Create(dst)

	if err != nil {
		return err
	}

	defer dstFile.Close()

	_, err = io.Copy(dstFile, reader)

	if err != nil && err != io.EOF {
		return err
	}

	return nil
}
