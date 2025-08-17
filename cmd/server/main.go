package main

import (
	"flag"
	"github.com/LHyphen/realworld/pkg/log"
)

func main() {
	var flagconf string
	flag.StringVar(&flagconf, "f", "", "config path, eg: -f config.yaml")
	flag.Parse()

	app, cleanup, err := NewApp(flagconf, log.NewSlog())
	if err != nil {
		panic(err)
	}
	defer cleanup()

	if err = app.Run(); err != nil {
		panic(err)
	}
}
