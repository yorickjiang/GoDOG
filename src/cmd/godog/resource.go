package main

import (
	"encoding/json"
	"fmt"
	"godog/datetime"
	"godog/network"
	"os"
)

type resource struct {
	TimeSys  datetime.TimeSys `json:"time system"`
	Interval int              `json:"interval"`
	URLs     []string         `json:"URLs"`
}

type resourceMap map[string]*resource

func (rsMap *resourceMap) parseJson(rsFile string) error {
	fp, err := os.Open(rsFile)

	if err != nil {
		return err
	}

	defer fp.Close()
	decoder := json.NewDecoder(fp)

	for decoder.More() {
		err = decoder.Decode(rsMap)

		if err != nil {
			return err
		}
	}

	for kw, val := range *rsMap {
		if val.Interval <= 0 {
			return fmt.Errorf("invalid `interval` of resource `%s`", kw)
		}

		if len(val.URLs) == 0 {
			return fmt.Errorf("no `URLs` specified for resource `%s`", kw)
		}

		for i := range val.URLs {
			url := val.URLs[i]

			if !(network.IsFTP(url) || network.IsFTPS(url) || network.IsHTTP(url) || network.IsCDDISHTTPS(url)) {
				return fmt.Errorf("unsupported URL type in `sources` of resource `%s`", kw)
			}
		}
	}

	return nil
}
