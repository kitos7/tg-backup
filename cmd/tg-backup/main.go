package main

import (
	"github.com/kitos7/tg-backup/cmd/tg-backup/commands"
)

var (
	Version   = "dev"
	BuildDate = "unknown"
)

func main() {
	commands.Execute()
}
