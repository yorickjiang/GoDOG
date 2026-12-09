package network

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	cddisArchiveURL = "https://cddis.nasa.gov/archive"
	ursHost         = "urs.earthdata.nasa.gov"
)

var (
	cddisMu  sync.Mutex
	cddisJar http.CookieJar
)

// cddisClient follows CDDIS redirects. Earthdata's OAuth state uses http://cddis.nasa.gov,
// so those hops are upgraded to https. Basic credentials are sent only to Earthdata Login.
// A download client stops when the next hop is Earthdata, leaving the 302 visible.
func cddisClient(jar http.CookieJar, username, password string, followURS bool) *http.Client {
	client := &http.Client{Jar: jar}

	if followURS {
		client.Timeout = time.Second * 30
	}

	client.CheckRedirect = func(request *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("stopped after 5 redirects")
		}

		if strings.Contains(cddisArchiveURL, request.URL.Hostname()) {
			request.URL.Scheme = "https"
		}

		if request.URL.Hostname() == ursHost {
			if !followURS {
				return http.ErrUseLastResponse
			}

			request.SetBasicAuth(username, password)
		}

		return nil
	}

	return client
}

func cddisSession(username, password string) (http.CookieJar, error) {
	cddisMu.Lock()
	defer cddisMu.Unlock()

	if cddisJar != nil {
		return cddisJar, nil
	}

	jar, _ := cookiejar.New(nil)
	client := cddisClient(jar, username, password, true)
	request, err := http.NewRequest(http.MethodGet, cddisArchiveURL, nil)

	if err != nil {
		return nil, fmt.Errorf("failed to create request. %w", err)
	}

	request.Header.Set("User-Agent", HTTPUserAgent)
	response, err := client.Do(request)

	if err != nil {
		return nil, fmt.Errorf("failed to send request. %w", err)
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK ||
		response.Request == nil || response.Request.URL == nil ||
		!strings.Contains(cddisArchiveURL, response.Request.URL.Hostname()) {
		return nil, errors.New("Earthdata login failed")
	}

	if cddisURL, _ := url.Parse(cddisArchiveURL); len(jar.Cookies(cddisURL)) == 0 {
		return nil, errors.New("Earthdata login did not set a CDDIS cookie")
	}

	cddisJar = jar
	return jar, nil
}

func ursRedirect(response *http.Response) bool {
	if response.StatusCode < 300 || response.StatusCode >= 400 {
		return false
	}

	location, err := response.Location()
	return err == nil && strings.EqualFold(location.Hostname(), ursHost)
}

func CDDISHTTPSDownLoad(f *Task, username, password string) error {
	offset := int64(0)
	flag := os.O_WRONLY | os.O_CREATE | os.O_TRUNC

	if f.Continue {
		if info, err := os.Stat(f.Path); err == nil {
			offset = info.Size()
			flag = os.O_WRONLY | os.O_CREATE | os.O_APPEND
		}
	}

	jar, err := cddisSession(username, password)

	if err != nil {
		return fmt.Errorf("failed to get CDDIS session. %w", err)
	}

	ctx, cancel := context.WithCancel(context.TODO())
	defer cancel()
	timer := time.AfterFunc(time.Second*30, func() { cancel() })
	defer timer.Stop()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, f.URL, nil)

	if err != nil {
		return fmt.Errorf("failed to create request. %w", err)
	}

	request.Header.Set("User-Agent", HTTPUserAgent)
	request.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	client := cddisClient(jar, username, password, false)
	response, err := client.Do(request)

	if err != nil {
		return fmt.Errorf("failed to send request. %w", err)
	}

	defer response.Body.Close()

	if ursRedirect(response) {
		cddisMu.Lock()
		cddisJar = nil
		cddisMu.Unlock()
		return errors.New("CDDIS redirected to Earthdata login")
	}

	if response.StatusCode == http.StatusRequestedRangeNotSatisfiable {
		total, ok := contentRangeTotal(response.Header.Get("Content-Range"))

		if ok && offset == total {
			return nil
		}

		return fmt.Errorf("unexpected response status `%d`", response.StatusCode)
	} else if response.StatusCode == http.StatusOK {
		// The server ignored Range and sent the whole file.
		flag = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	} else if response.StatusCode != http.StatusPartialContent {
		return fmt.Errorf("unexpected response status `%d`", response.StatusCode)
	}

	fp, err := os.OpenFile(f.Path, flag, 0664)

	if err != nil {
		return fmt.Errorf("failed to open file %s. %w", f.Path, err)
	}

	defer fp.Close()

	for {
		timer.Reset(time.Second * 30)
		_, err = io.CopyN(fp, response.Body, 1024*30)

		if err == io.EOF {
			return nil
		} else if err != nil {
			return fmt.Errorf("failed to copy data. %w", err)
		}
	}
}
