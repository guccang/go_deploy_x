package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var cfgFile string
var verbose bool

func NewRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "go-deploy-x",
		Short: "Go application deployment tool",
		Long: `go-deploy-x is a comprehensive tool for building, packaging, 
and deploying Go applications with support for cross-compilation 
and remote deployment via SSH.`,
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	cmd.PersistentFlags().StringVar(&cfgFile, "config", ".go-deploy-x.yaml", "config file")
	cmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")

	cmd.AddCommand(newInitCmd())
	cmd.AddCommand(newBuildCmd())
	cmd.AddCommand(newPackageCmd())
	cmd.AddCommand(newDeployCmd())
	cmd.AddCommand(newVersionCmd())
	cmd.AddCommand(newConfigCmd())

	return cmd
}

func initConfig() {
	fmt.Println("Config initialization will be implemented")
}

func checkConfig() error {
	if _, err := os.Stat(cfgFile); os.IsNotExist(err) {
		return fmt.Errorf("config file %s not found, run 'go-deploy-x init' first", cfgFile)
	}
	return nil
}
