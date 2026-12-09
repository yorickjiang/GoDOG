/*
GoDOG (Golang Downloader Of Gnss)

Copyright (c) 2024-present JIANG Tingwei.
All rights reserved.

This source code is licensed in accordance with the terms specified in
the LICENSE file found in the root directory of this source tree.
*/
package main

import (
	"flag"
	"godog/log"
)

var (
	rsMap  resourceMap
	cfg    config
	jobNum int
)

func main() {
	log.Info("starting GoDOG...")

	// 1. parse command-line options
	var rsFile, cfgFile string
	flag.StringVar(&rsFile, "rs", "resource.json", "path of the resource file (json)")
	flag.StringVar(&cfgFile, "cfg", "config.json", "path of the config file (json)")
	flag.Parse()

	// 2. parse the resource file
	log.Info("parsing the resource file (json)...")

	if err := rsMap.parseJson(rsFile); err != nil {
		log.Fatal("failed to parse the resource file (json).", err)
	}

	log.Info("finished parsing the resource file (json)")

	// 3. parse the config file
	log.Info("parsing the config file (json)...")

	if err := cfg.parseJson(cfgFile); err != nil {
		log.Fatal("failed to parse the config file (json).", err)
	}

	log.Info("finished parsing the config file (json)")
	log.Info("job num:", jobNum)

	// 4. download
	if err := download(); err != nil {
		log.Fatal("failed to download.", err)
	}

	log.Info("finished")
}
