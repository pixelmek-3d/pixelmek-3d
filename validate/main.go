package main

import (
	"os"

	"github.com/pixelmek-3d/pixelmek-3d/cmd/validate"
	log "github.com/sirupsen/logrus"
)

func main() {
	// setup logging
	log.SetLevel(log.InfoLevel)
	log.SetOutput(os.Stdout)
	if err := validate.Execute(); err != nil {
		log.Fatal(err)
	}
}
