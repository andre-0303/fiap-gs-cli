package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

const Version = "v0.1.0"

var rootCmd = &cobra.Command{
	Use:     "fiap-gs",
	Short:   "FIAP GS Helper — Global Solution CLI",
	Long:    "Ferramenta CLI para gerenciar projetos do Global Solution da FIAP.",
	Version: Version,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
