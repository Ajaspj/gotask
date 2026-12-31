package main

import (
	"os"

	"github.com/gotask/gotask/cmd"
)

func main() {
	os.Exit(cmd.Execute(os.Args[1:]))
}
