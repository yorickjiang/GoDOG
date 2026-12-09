/*
A package that implements data download method under various protocols,
such as HTTPS/HTTP/FTP/FTPS.
*/
package network

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	OneByte     = 1
	OneKilobyte = 1024 * OneByte
	OneMegabyte = 1024 * OneKilobyte
	OneGigabyte = 1024 * OneMegabyte
	OneTerabyte = 1024 * OneGigabyte
)

const (
	FTPCodePositive             = 2
	FTPCodeFileStatusOk         = 150 // about to open data connection
	FTPCodeCommandOk            = 200
	FTPCodeSystemStatus         = 211
	FTPCodeFileStatus           = 213
	FTPCodeServiceReady         = 220
	FTPCodeTransferComplete     = 226
	FTPCodePassiveMode          = 227
	FTPCodeLoggedIn             = 230
	FTPCodeAuthOk               = 234
	FTPCodeFileActionOk         = 250
	FTPCodeNeedPassword         = 331
	FTPCodeFileActionPending    = 350 // pending further information
	FTPCodeDataConnectionFailed = 425
	FTPCodeConnectionClosed     = 426

	HTTPUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_12_6) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/12.0.3 Safari/605.1.15"
)

type Task struct {
	URL      string // URL
	Path     string // path of the file to be saved
	Continue bool   // whether to resume getting a partially-downloaded file or not
}

// Display the szie of a file in human-friendly form, such as "xx B", "xx KB", ..., "xx TB".
func SizeRepr(size int64) string {
	sizeF := float64(size)
	idx := 1

	for ; idx < 6; idx++ {
		if sizeF < 1024 {
			break
		}

		sizeF /= 1024
	}

	var unit string

	switch idx {
	case 1:
		unit = "B"
	case 2:
		unit = "KB"
	case 3:
		unit = "MB"
	case 4:
		unit = "GB"
	default:
		unit = "TB"
	}

	if idx == 1 {
		return fmt.Sprintf("%d %s", size, unit)
	} else {
		return fmt.Sprintf("%.2f %s", sizeF, unit)
	}
}

// Read the complete length from a 416 Content-Range value, "bytes */length".
func contentRangeTotal(v string) (int64, bool) {
	before, after, ok := strings.Cut(v, "*/")

	if !ok || !strings.HasSuffix(strings.ToLower(before), "bytes ") {
		return 0, false
	}

	n, err := strconv.ParseInt(strings.TrimSpace(after), 10, 64)

	if err != nil || n < 0 {
		return 0, false
	}

	return n, true
}

func IsFTP(url string) bool {
	return strings.HasPrefix(url, "ftp://")
}

func IsFTPS(url string) bool {
	return strings.HasPrefix(url, "ftps://")
}

func IsHTTP(url string) bool {
	return strings.HasPrefix(url, "http://") ||
		(strings.HasPrefix(url, "https://") && !strings.HasPrefix(url, "https://cddis.nasa.gov"))
}

func IsCDDISHTTPS(url string) bool {
	return strings.HasPrefix(url, "https://cddis.nasa.gov")
}
