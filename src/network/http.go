package network

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

func HTTPDownload(f *Task) error {
	offset := int64(0)
	flag := os.O_WRONLY | os.O_CREATE | os.O_TRUNC

	if f.Continue {
		if info, err := os.Stat(f.Path); err == nil {
			offset = info.Size()
			flag = os.O_WRONLY | os.O_CREATE | os.O_APPEND
		}
	}

	ctx, cancel := context.WithCancel(context.TODO())
	defer cancel()
	timer := time.AfterFunc(time.Second*30, func() { cancel() })
	defer timer.Stop()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, f.URL, nil)

	if err != nil {
		return fmt.Errorf("failed to create request. %w", err)
	}

	request.Header.Add("User-Agent", HTTPUserAgent)
	request.Header.Add("Range", fmt.Sprintf("bytes=%d-", offset))
	request = request.WithContext(ctx)
	client := http.Client{}
	response, err := client.Do(request)

	if err != nil {
		return fmt.Errorf("failed to send request. %w", err)
	}

	defer response.Body.Close()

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
		return fmt.Errorf("failed to open file. %w", err)
	}

	defer fp.Close()

	for {
		timer.Reset(30 * time.Second)
		_, err = io.CopyN(fp, response.Body, 1024*30)

		if err == io.EOF {
			return nil
		} else if err != nil {
			return fmt.Errorf("failed to copy data. %w", err)
		}
	}
}
