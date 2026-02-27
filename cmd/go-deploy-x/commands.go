package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"go_deploy_x/internal/builder"
	"go_deploy_x/internal/config"
	"go_deploy_x/internal/deployer"
	"go_deploy_x/internal/packager"
	"go_deploy_x/internal/version"
)

func newInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Initialize a new go-deploy-x configuration file",
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, err := os.Stat(cfgFile); err == nil {
				return fmt.Errorf("config file %s already exists", cfgFile)
			}

			cfg := config.DefaultConfig()
			if err := config.Save(cfgFile, cfg); err != nil {
				return fmt.Errorf("failed to save config: %w", err)
			}

			fmt.Printf("Created configuration file: %s\n", cfgFile)
			fmt.Println("Please review and adjust the configuration before building.")
			return nil
		},
	}
}

func newBuildCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "build",
		Short: "Cross-compile Go application for multiple platforms",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cfgFile)
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			opts := builder.BuildOptions{
				Platforms: cfg.Build.Platforms,
				Ldflags:   cfg.Build.Ldflags,
				Tags:      cfg.Build.Tags,
				GCFlags:   cfg.Build.GCFlags,
				OutputDir: cfg.Project.Output,
				MainPath:  cfg.Project.Main,
				Verbose:   verbose,
			}

			results, err := builder.Build(opts)
			if err != nil {
				fmt.Printf("Build completed with errors:\n")
				for _, result := range results {
					if result.Error != nil {
						fmt.Printf("  %s: %v\n", result.Platform, result.Error)
					}
				}
				return fmt.Errorf("build failed: %w", err)
			}

			successCount := 0
			for _, result := range results {
				if result.Error == nil {
					successCount++
				}
			}

			fmt.Printf("\nBuild completed: %d/%d successful\n", successCount, len(results))
			for _, result := range results {
				if result.Error == nil {
					fmt.Printf("  ✓ %s -> %s\n", result.Platform, result.Output)
				}
			}

			return nil
		},
	}
}

func newPackageCmd() *cobra.Command {
	var skipBuild bool

	cmd := &cobra.Command{
		Use:   "package",
		Short: "Build and create distribution packages",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cfgFile)
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			if !skipBuild {
				if verbose {
					fmt.Println("Building binaries first...")
				}
				buildOpts := builder.BuildOptions{
					Platforms: cfg.Build.Platforms,
					Ldflags:   cfg.Build.Ldflags,
					Tags:      cfg.Build.Tags,
					GCFlags:   cfg.Build.GCFlags,
					OutputDir: cfg.Project.Output,
					MainPath:  cfg.Project.Main,
					Verbose:   verbose,
				}

				if _, err := builder.Build(buildOpts); err != nil {
					return fmt.Errorf("build failed: %w", err)
				}
			}

			packageOpts := packager.PackageOptions{
				Format:       cfg.Package.Format,
				IncludeFiles: cfg.Package.IncludeFiles,
				Compress:     cfg.Package.Compress,
				OutputDir:    cfg.Project.Output,
				BuildDir:     cfg.Project.Output,
				Version:      cfg.AppVersion.Current,
				Verbose:      verbose,
			}

			results, err := packager.Package(packageOpts)
			if err != nil {
				return fmt.Errorf("packaging failed: %w", err)
			}

			successCount := 0
			for _, result := range results {
				if result.Error == nil {
					successCount++
				}
			}

			fmt.Printf("\nPackaging completed: %d/%d successful\n", successCount, len(results))
			for _, result := range results {
				if result.Error == nil {
					fmt.Printf("  ✓ %s -> %s\n", result.Format, result.OutputPath)
					fmt.Printf("    SHA256: %s\n", result.Checksum)
				}
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&skipBuild, "skip-build", false, "Skip building and only package existing binaries")
	return cmd
}

func newDeployCmd() *cobra.Command {
	var skipBuild, skipPackage, dryRun bool
	var remoteOnly bool

	cmd := &cobra.Command{
		Use:   "deploy",
		Short: "Build, package and deploy application",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cfgFile)
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			outputDir := cfg.Project.Output

			if !skipBuild {
				if verbose {
					fmt.Println("Building binaries...")
				}
				buildOpts := builder.BuildOptions{
					Platforms: cfg.Build.Platforms,
					Ldflags:   cfg.Build.Ldflags,
					Tags:      cfg.Build.Tags,
					GCFlags:   cfg.Build.GCFlags,
					OutputDir: outputDir,
					MainPath:  cfg.Project.Main,
					Verbose:   verbose,
				}

				if _, err := builder.Build(buildOpts); err != nil {
					return fmt.Errorf("build failed: %w", err)
				}
			}

			var packages []string
			if !skipPackage {
				if verbose {
					fmt.Println("Packaging binaries...")
				}
				packageOpts := packager.PackageOptions{
					Format:       cfg.Package.Format,
					IncludeFiles: cfg.Package.IncludeFiles,
					Compress:     cfg.Package.Compress,
					OutputDir:    outputDir,
					BuildDir:     outputDir,
					Version:      cfg.AppVersion.Current,
					Verbose:      verbose,
				}

				results, err := packager.Package(packageOpts)
				if err != nil {
					return fmt.Errorf("packaging failed: %w", err)
				}

				for _, result := range results {
					if result.Error == nil {
						packages = append(packages, result.OutputPath)
					}
				}
			} else {
				pattern := filepath.Join(outputDir, "*."+cfg.Package.Format)
				matches, err := filepath.Glob(pattern)
				if err != nil {
					return fmt.Errorf("failed to find package files: %w", err)
				}
				packages = matches
			}

			if len(packages) == 0 {
				return fmt.Errorf("no package files found for deployment")
			}

			if verbose {
				fmt.Printf("Deploying %d package(s):\n", len(packages))
				for _, pkg := range packages {
					fmt.Printf("  %s\n", filepath.Base(pkg))
				}
			}

			var remoteTargets []deployer.RemoteTarget
			for _, remote := range cfg.Deploy.Remote {
				remoteTargets = append(remoteTargets, deployer.RemoteTarget{
					Host:   remote.Host,
					User:   remote.User,
					Path:   remote.Path,
					SSHKey: remote.SSHKey,
					Port:   remote.Port,
				})
			}

			deployOpts := deployer.DeployOptions{
				LocalPath: cfg.Deploy.Local,
				Remote:    remoteTargets,
				Packages:  packages,
				DryRun:    dryRun,
				Verbose:   verbose,
			}

			if remoteOnly {
				deployOpts.LocalPath = ""
			}

			results, err := deployer.Deploy(deployOpts)
			if err != nil {
				return fmt.Errorf("deployment failed: %w", err)
			}

			successCount := 0
			for _, result := range results {
				if result.Error == nil {
					successCount++
				}
			}

			fmt.Printf("\nDeployment completed: %d/%d successful\n", successCount, len(results))
			for _, result := range results {
				if result.Error == nil {
					fmt.Printf("  ✓ %s (%s)\n", result.Target, result.Type)
				} else {
					fmt.Printf("  ✗ %s (%s): %v\n", result.Target, result.Type, result.Error)
				}
			}

			if successCount < len(results) {
				return fmt.Errorf("some deployments failed")
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&skipBuild, "skip-build", false, "Skip building")
	cmd.Flags().BoolVar(&skipPackage, "skip-package", false, "Skip packaging")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Simulate deployment without making changes")
	cmd.Flags().BoolVar(&remoteOnly, "remote-only", false, "Only deploy to remote targets")

	return cmd
}

func newVersionCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "version [patch|minor|major]",
		Short: "Manage application version",
		Long: `Manage application version.
		
Without arguments, shows the current version.
With argument 'patch', 'minor', or 'major', increments the version
and updates the configuration file.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cfgFile)
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			current := cfg.AppVersion.Current
			if current == "" {
				current = "0.0.0"
			}

			if len(args) == 0 {
				fmt.Printf("Current version: %s\n", current)
				return nil
			}

			increment := args[0]
			newVersion, err := version.Increment(current, increment)
			if err != nil {
				return fmt.Errorf("failed to increment version: %w", err)
			}

			cfg.AppVersion.Current = newVersion
			if err := config.Save(cfgFile, cfg); err != nil {
				return fmt.Errorf("failed to save config: %w", err)
			}

			fmt.Printf("Version updated: %s -> %s\n", current, newVersion)
			fmt.Printf("Configuration saved to: %s\n", cfgFile)

			return nil
		},
	}

	return cmd
}

func newConfigCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "config",
		Short: "Show current configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cfgFile)
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			jsonBytes, err := json.MarshalIndent(cfg, "", "  ")
			if err != nil {
				return fmt.Errorf("failed to marshal config: %w", err)
			}

			fmt.Println(string(jsonBytes))
			return nil
		},
	}
}
