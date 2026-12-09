package main

import (
	"fmt"
	"godog/crx2rnx"
	"godog/datetime"
	"godog/log"
	"godog/network"
	"godog/unzip"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

type job struct {
	Type    string
	Time    datetime.Time
	Name    string
	Path    string
	IfForce bool
	Index   int
}

func getPathURL(t datetime.Time, name, template string) string {
	re := regexp.MustCompile(`{([+-]?)(\d*)\.?(\d*)([Rr])}`)

	for _, matched := range re.FindAllStringSubmatch(template, -1) {
		hasSpecifiers := false

		if matched[1] != "" {
			flag := matched[1][0]
			hasSpecifiers = true

			switch flag {
			case '+':
				name = strings.ToUpper(name)
			case '-':
				name = strings.ToLower(name)
			}
		}

		width := 0

		if matched[2] != "" {
			width, _ = strconv.Atoi(matched[2])
			hasSpecifiers = true
		}

		precision := width

		if matched[3] != "" {
			precision, _ = strconv.Atoi(matched[3])
			hasSpecifiers = true
		}

		fmtStr := "%s"

		if hasSpecifiers {
			fmtStr = fmt.Sprintf("%%%d.%ds", width, precision)
		}

		resStr := fmt.Sprintf(fmtStr, name)
		template = strings.ReplaceAll(template, matched[0], resStr)
	}

	template, _ = t.Format(template)
	return template
}

func accountOf(rawURL string) (account, error) {
	u, err := url.Parse(rawURL)

	if err != nil {
		return account{}, err
	}

	acc, ok := cfg.Accounts[u.Hostname()]

	// use anonymous if no account, except for https://cddis.nasa.gov
	if !ok {
		if network.IsCDDISHTTPS(rawURL) {
			return acc, fmt.Errorf("no account for `%s`", u.String())
		}

		acc = account{Username: "anonymous", Password: "anonymous"}
	}

	return acc, nil
}

func doJob(v *job) (err error) {
	if _, err = os.Stat(v.Path); err == nil && !v.IfForce {
		return io.EOF
	}

	dir := filepath.Dir(v.Path)
	os.MkdirAll(dir, 0775)

	for i, url := range rsMap[v.Type].URLs {
		v.Index = i
		var acc account
		acc, err = accountOf(url)

		if err != nil {
			continue
		}

		// download
		url = getPathURL(v.Time, v.Name, url)
		task := network.Task{URL: url, Path: filepath.Join(dir, filepath.Base(url)), Continue: true}

		if network.IsFTP(task.URL) {
			err = network.FTPDownload(&task, acc.Username, acc.Password)
		} else if network.IsFTPS(task.URL) {
			err = network.FTPSDownload(&task, acc.Username, acc.Password)
		} else if network.IsHTTP(task.URL) {
			err = network.HTTPDownload(&task)
		} else if network.IsCDDISHTTPS(task.URL) {
			err = network.CDDISHTTPSDownLoad(&task, acc.Username, acc.Password)
		} else {
			err = fmt.Errorf("unsupported type of URL `%s`", task.URL)
		}

		if err != nil {
			os.Remove(task.Path)
			continue
		}

		// uncompress
		srcFile := task.Path
		dstFile := srcFile
		ext := filepath.Ext(srcFile)
		ifZip := false

		if strings.EqualFold(ext, ".gz") {
			ifZip = true
			dstFile = srcFile[:len(srcFile)-3]
			err = unzip.UnzipGZ(srcFile, dstFile)
		} else if strings.EqualFold(ext, ".Z") {
			ifZip = true
			dstFile = srcFile[:len(srcFile)-2]
			err = unzip.UnzipZ(srcFile, dstFile)
		}

		if err != nil {
			os.Remove(srcFile)
			os.Remove(dstFile)
			continue
		} else if ifZip {
			os.Remove(srcFile)
		}

		// convert from crx to rnx
		srcFile = dstFile
		ext = filepath.Ext(srcFile)
		ext0, _ := v.Time.Format(".{02Y}d")

		if strings.EqualFold(ext, ".crx") ||
			strings.EqualFold(ext, ext0) {
			if dstFile, err = crx2rnx.RNXName(srcFile); err == nil {
				err = crx2rnx.CRX2RNX(srcFile, dstFile)
			}

			if err != nil {
				os.Remove(srcFile)
				os.Remove(dstFile)
				continue
			} else {
				os.Remove(srcFile)
			}
		}

		// rename
		srcFile = dstFile
		dstFile = v.Path
		err = os.Rename(srcFile, dstFile)

		if err != nil {
			os.Remove(srcFile)
			os.Remove(dstFile)
			continue
		}

		break
	}

	return
}

func download() error {
	var (
		goJobNum = min(jobNum, cfg.GoNum)
		chJobQue = make(chan job, goJobNum)
	)

	// distribute jobs
	go func() {
		for _, task := range cfg.Tasks {
			rs := rsMap[task.Type]
			ts := cfg.StTime.Sub(datetime.Seconds2Time(float64(task.Backward)))
			te := cfg.EdTime.Add(datetime.Seconds2Time(float64(task.Forward)))
			ts.Convert(rs.TimeSys)
			te.Convert(rs.TimeSys)
			dt := datetime.Seconds2Time(float64(rs.Interval))

			var v job
			v.Type = task.Type
			v.IfForce = task.IfForce
			v.Index = 0

			for v.Time = ts; v.Time.Le(te); v.Time.AddEq(dt) {
				if len(task.Targets) != 0 {
					for _, target := range task.Targets {
						v.Name = target
						v.Path = getPathURL(v.Time, v.Name, task.Path)
						chJobQue <- v
					}
				} else {
					v.Name = ""
					v.Path = getPathURL(v.Time, v.Name, task.Path)
					chJobQue <- v
				}
			}
		}

		close(chJobQue)
	}()

	// do jobs
	var wg sync.WaitGroup

	for i := 0; i < goJobNum; i++ {
		wg.Add(1)

		go func() {
			for v := range chJobQue {
				count := 0

				for ; count <= cfg.RetryNum; count++ {
					if err := doJob(&v); err == nil {
						log.Infof("finished to download `%s` (source %d, attempt %d)", v.Path, v.Index+1, count+1)
						break
					} else if err == io.EOF {
						log.Infof("`%s` already exists", v.Path)
						break
					}
				}

				if count > cfg.RetryNum {
					log.Warnf("failed to download `%s` (attempt %d)", v.Path, count)
				}
			}

			wg.Done()
		}()
	}

	// wait for all jobs to complete
	wg.Wait()

	return nil
}
