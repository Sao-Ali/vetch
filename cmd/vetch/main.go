/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package vetch

import (
	"os"

	"github.com/Sao-Ali/vetch/internal/cli"
)

func main() {
	if err := cli.RootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}
