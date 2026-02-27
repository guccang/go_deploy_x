package builder

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"golang.org/x/sync/errgroup"
)

type BuildOptions struct {
	Platforms []string
	Ldflags   string
	Tags      []string
	GCFlags   string
	OutputDir string
	MainPath  string
	Verbose   bool
}

type BuildResult struct {
	Platform string
	Output   string
	Error    error
}

func Build(opts BuildOptions) ([]BuildResult, error) {
	if len(opts.Platforms) == 0 {
		opts.Platforms = []string{fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH)}
	}

	if opts.OutputDir == "" {
		opts.OutputDir = "dist"
	}

	if err := os.MkdirAll(opts.OutputDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	var mu sync.Mutex
	results := make([]BuildResult, 0, len(opts.Platforms))

	g := new(errgroup.Group)
	g.SetLimit(runtime.NumCPU())

	for _, platform := range opts.Platforms {
		platform := platform
		g.Go(func() error {
			result := BuildResult{Platform: platform}

			parts := strings.Split(platform, "/")
			if len(parts) != 2 {
				result.Error = fmt.Errorf("invalid platform format: %s, expected GOOS/GOARCH", platform)
				mu.Lock()
				results = append(results, result)
				mu.Unlock()
				return result.Error
			}

			goos, goarch := parts[0], parts[1]

			outputName := fmt.Sprintf("%s-%s-%s", filepath.Base(opts.MainPath), goos, goarch)
			if goos == "windows" {
				outputName += ".exe"
			}

			outputPath := filepath.Join(opts.OutputDir, outputName)

			cmdArgs := []string{"build", "-o", outputPath}

			if opts.Ldflags != "" {
				cmdArgs = append(cmdArgs, "-ldflags", opts.Ldflags)
			}

			if len(opts.Tags) > 0 {
				cmdArgs = append(cmdArgs, "-tags", strings.Join(opts.Tags, ","))
			}

			if opts.GCFlags != "" {
				cmdArgs = append(cmdArgs, "-gcflags", opts.GCFlags)
			}

			cmdArgs = append(cmdArgs, opts.MainPath)

			cmd := exec.Command("go", cmdArgs...)
			cmd.Env = append(os.Environ(),
				"GOOS="+goos,
				"GOARCH="+goarch,
				"CGO_ENABLED=0",
			)

			if opts.Verbose {
				fmt.Printf("Building %s -> %s\n", platform, outputPath)
				cmd.Stdout = os.Stdout
				cmd.Stderr = os.Stderr
			}

			if err := cmd.Run(); err != nil {
				result.Error = fmt.Errorf("build failed for %s: %w", platform, err)
				result.Output = outputPath
				mu.Lock()
				results = append(results, result)
				mu.Unlock()
				return result.Error
			}

			result.Output = outputPath
			mu.Lock()
			results = append(results, result)
			mu.Unlock()

			if opts.Verbose {
				fmt.Printf("✓ Built %s -> %s\n", platform, outputPath)
			}

			return nil
		})
	}

	err := g.Wait()
	return results, err
}

func ValidatePlatform(platform string) bool {
	parts := strings.Split(platform, "/")
	if len(parts) != 2 {
		return false
	}

	validOS := map[string]bool{
		"linux": true, "darwin": true, "windows": true, "freebsd": true,
		"android": true, "dragonfly": true, "netbsd": true, "openbsd": true,
		"plan9": true, "solaris": true, "illumos": true,
	}

	validArch := map[string]bool{
		"386": true, "amd64": true, "arm": true, "arm64": true,
		"mips": true, "mipsle": true, "mips64": true, "mips64le": true,
		"ppc64": true, "ppc64le": true, "riscv64": true, "s390x": true,
		"wasm": true,
	}

	return validOS[parts[0]] && validArch[parts[1]]
}
