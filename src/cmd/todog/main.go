/*
  ToDOG (TOols for Downloader Of Gnss)
  Copyright (c) 2024-present, Trail of Bits, Inc.
  All rights reserved.

  This source code is licensed in accordance with the terms specified in
  the LICENSE file found in the root directory of this source tree.
*/

package main

import (
	"flag"
	"godog/log"
)

type Config struct {
	SiteFileIGS string
}

func main() {
	// parse config options
	var cfg Config

	flag.StringVar(&cfg.SiteFileIGS, "igs-site-info", "SiteInfoIGS.json", "path of the json file to store the information of IGS sites")
	flag.Parse()

	if cfg.SiteFileIGS == "" {
		log.Fatal("value of `igs-site-info` is empty")
	}

	if err := GetSiteInfoJson(cfg.SiteFileIGS); err != nil {
		log.Fatal("failed to get the json file of IGS site information.", err)
	}

	log.Info("finished to get the json file of IGS sites information")
}
