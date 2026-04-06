package main

import (
	"log"

	"github.com/zhanggavin/pilot/internal/cli"
)

func main() {
	if err := cli.NewRootCmd().Execute(); err != nil {
		log.Fatal(err)
	}
}
