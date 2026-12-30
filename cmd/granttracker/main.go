// Command granttracker is a small grant budget tracker for NGO finance staff.
package main

import (
	"os"
	"time"

	"github.com/Asm-Rumman/go-grant-tracker/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr, time.Now))
}
