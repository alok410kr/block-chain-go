package main

import (
	"os"

	"github.com/github.com/alok410kr/block-chain-go/cli"
)

func main() {
	defer os.Exit(0)
	cli := cli.CommandLine{}
	cli.Run()

}
