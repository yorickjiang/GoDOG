package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"godog/datetime"
	"godog/log"
	"os"
	"slices"
	"strings"
)

const (
	minGoroutineNum = 1
	maxGoroutineNum = 999
	minRetryNum     = 1
	maxRetryNum     = 99
)

type targetInfo struct {
	Name string `json:"name"`
}

type targetInfoArray struct {
	Array []targetInfo `json:"data"`
}

func (a targetInfoArray) contains(name string) bool {
	name = strings.ToUpper(name)

	caller := func(e targetInfo) bool {
		return strings.Contains(e.Name, name)
	}

	return slices.ContainsFunc(a.Array, caller)
}

func (a targetInfoArray) index(name string) int {
	name = strings.ToUpper(name)

	caller := func(e targetInfo) bool {
		return strings.Contains(e.Name, name)
	}

	return slices.IndexFunc(a.Array, caller)
}

func (a *targetInfoArray) parseJson(f string) error {
	fp, err := os.Open(f)

	if err != nil {
		return fmt.Errorf("error occurs while parsing the json file. %w", err)
	}

	defer fp.Close()

	dcr := json.NewDecoder(fp)

	for dcr.More() {
		err = dcr.Decode(a)

		if err != nil {
			return fmt.Errorf("error occurs while parsing the json file. %w", err)
		}
	}

	if len(a.Array) == 0 {
		return errors.New("empty file")
	}

	return nil
}

type account struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type task struct {
	Type     string   `json:"type"`
	Path     string   `json:"path"`
	Backward int      `json:"backward"`
	Forward  int      `json:"forward"`
	IfForce  bool     `json:"force"`
	InfoFile string   `json:"information"`
	Targets  []string `json:"targets"`
}

type config struct {
	StTime   *datetime.Time     `json:"start time"`
	EdTime   *datetime.Time     `json:"end time"`
	GoNum    int                `json:"goroutine num"`
	RetryNum int                `json:"retry num"`
	Accounts map[string]account `json:"accounts"`
	Tasks    []task             `json:"tasks"`
}

func (cfg *config) parseJson(cfgFile string) error {
	fp, err := os.Open(cfgFile)

	if err != nil {
		return err
	}

	defer fp.Close()

	decoder := json.NewDecoder(fp)

	for decoder.More() {
		err = decoder.Decode(cfg)

		if err != nil {
			return err
		}
	}

	// check if keywords are specified
	if cfg.StTime == nil {
		return errors.New("no `start time`")
	} else if cfg.EdTime == nil {
		return errors.New("no `end time`")
	} else if cfg.GoNum == 0 {
		return errors.New("no `goroutine num`")
	} else if cfg.RetryNum == 0 {
		return errors.New("no `retry num`")
	} else if len(cfg.Tasks) == 0 {
		return errors.New("no `tasks`")
	}

	// check the arc
	if cfg.EdTime.Lt(*cfg.StTime) {
		return errors.New("invalid arc")
	}

	// check the goroutine num
	if cfg.GoNum < minGoroutineNum || cfg.GoNum > maxGoroutineNum {
		return fmt.Errorf("value of `goroutine num` must be in %d-%d", minGoroutineNum, maxGoroutineNum)
	}

	// check the retry num
	if cfg.RetryNum < minRetryNum || cfg.RetryNum > maxRetryNum {
		return fmt.Errorf("value of `retry num` must be in %d-%d", minRetryNum, maxRetryNum)
	}

	// check tasks, and get the total number of jobs
	numTaskMap := make(map[string]int)

	for i := range cfg.Tasks {
		task := &cfg.Tasks[i]
		rs, ok := rsMap[task.Type]

		if !ok {
			return fmt.Errorf("unsupported `type` of the %d-th task specified in `tasks`", i+1)
		}

		if task.Backward < 0 {
			return fmt.Errorf("invalid `backward` of the %d-th task specified in `tasks`", i+1)
		}

		if task.Forward < 0 {
			return fmt.Errorf("invalid `forward` of the %d-th task specified in `tasks`", i+1)
		}

		if task.InfoFile != "" {
			var info targetInfoArray

			if info.parseJson(task.InfoFile) != nil {
				return fmt.Errorf("failed to parse the information file (json) specified in `information` for the %d-th task", i+1)
			}

			if len(task.Targets) == 0 {
				for _, target := range info.Array {
					task.Targets = append(task.Targets, target.Name)
				}
			} else {
				targets := make([]string, 0, len(task.Targets))

				for j, target := range task.Targets {
					if k := info.index(target); k >= 0 {
						targets = append(targets, info.Array[k].Name)
					} else {
						log.Warnf("the %d-th target `%s` for the %d-th task is not found in its information file, which would be ignored", j+1, target, i+1)
						continue
					}
				}

				task.Targets = targets
			}
		}

		numTaskMap[task.Type] += 1

		if numTaskMap[task.Type] > 1 {
			return fmt.Errorf("duplicated `type` of the %d-th task specified in `tasks`", i+1)
		}

		ts := cfg.StTime.Sub(datetime.Seconds2Time(float64(task.Backward)))
		te := cfg.EdTime.Add(datetime.Seconds2Time(float64(task.Forward)))
		ts.Convert(rs.TimeSys)
		te.Convert(rs.TimeSys)
		dt := datetime.Seconds2Time(float64(rs.Interval))

		for t := ts; t.Le(te); t.AddEq(dt) {
			if len(task.Targets) != 0 {
				jobNum += len(task.Targets)
			} else {
				jobNum += 1
			}
		}
	}

	return nil
}
