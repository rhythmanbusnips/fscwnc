// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"portexa/internal/appcli"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := appcli.Run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
