package deployer

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

type DeployOptions struct {
	LocalPath string
	Remote    []RemoteTarget
	Packages  []string
	DryRun    bool
	Verbose   bool
}

type RemoteTarget struct {
	Host   string
	User   string
	Path   string
	SSHKey string
	Port   int
}

type DeployResult struct {
	Target string
	Type   string // "local" or "remote"
	Error  error
}

func Deploy(opts DeployOptions) ([]DeployResult, error) {
	results := make([]DeployResult, 0)

	if opts.LocalPath != "" {
		result := DeployResult{Target: opts.LocalPath, Type: "local"}
		if !opts.DryRun {
			if err := deployLocal(opts.LocalPath, opts.Packages, opts.Verbose); err != nil {
				result.Error = err
			}
		} else if opts.Verbose {
			fmt.Printf("[dry-run] Would deploy to local path: %s\n", opts.LocalPath)
			for _, pkg := range opts.Packages {
				fmt.Printf("[dry-run]   -> %s\n", pkg)
			}
		}
		results = append(results, result)
	}

	for _, remote := range opts.Remote {
		result := DeployResult{Target: fmt.Sprintf("%s@%s:%s", remote.User, remote.Host, remote.Path), Type: "remote"}
		if !opts.DryRun {
			if err := deployRemote(remote, opts.Packages, opts.Verbose); err != nil {
				result.Error = err
			}
		} else if opts.Verbose {
			fmt.Printf("[dry-run] Would deploy to remote: %s@%s:%s\n", remote.User, remote.Host, remote.Path)
			for _, pkg := range opts.Packages {
				fmt.Printf("[dry-run]   -> %s\n", pkg)
			}
		}
		results = append(results, result)
	}

	return results, nil
}

func deployLocal(localPath string, packages []string, verbose bool) error {
	if err := os.MkdirAll(localPath, 0755); err != nil {
		return fmt.Errorf("failed to create local directory: %w", err)
	}

	for _, pkg := range packages {
		if _, err := os.Stat(pkg); os.IsNotExist(err) {
			return fmt.Errorf("package file not found: %s", pkg)
		}

		destPath := filepath.Join(localPath, filepath.Base(pkg))
		if verbose {
			fmt.Printf("Copying %s -> %s\n", pkg, destPath)
		}

		if err := copyFile(pkg, destPath); err != nil {
			return fmt.Errorf("failed to copy %s: %w", pkg, err)
		}

		if strings.HasSuffix(pkg, ".tar.gz") || strings.HasSuffix(pkg, ".zip") {
			checksumFile := pkg + ".sha256"
			if _, err := os.Stat(checksumFile); err == nil {
				destChecksum := filepath.Join(localPath, filepath.Base(checksumFile))
				if err := copyFile(checksumFile, destChecksum); err != nil {
					return fmt.Errorf("failed to copy checksum file: %w", err)
				}
				if verbose {
					fmt.Printf("  Also copied checksum: %s\n", filepath.Base(checksumFile))
				}
			}
		}
	}

	if verbose {
		fmt.Printf("Successfully deployed %d package(s) to %s\n", len(packages), localPath)
	}

	return nil
}

func deployRemote(remote RemoteTarget, packages []string, verbose bool) error {
	if remote.Port == 0 {
		remote.Port = 22
	}

	sshConfig, err := createSSHConfig(remote, verbose)
	if err != nil {
		return fmt.Errorf("failed to create SSH config: %w", err)
	}

	address := fmt.Sprintf("%s:%d", remote.Host, remote.Port)
	client, err := ssh.Dial("tcp", address, sshConfig)
	if err != nil {
		return fmt.Errorf("failed to connect to %s: %w", address, err)
	}
	defer client.Close()

	for _, pkg := range packages {
		if _, err := os.Stat(pkg); os.IsNotExist(err) {
			return fmt.Errorf("package file not found: %s", pkg)
		}

		if verbose {
			fmt.Printf("Deploying %s to %s:%s\n", filepath.Base(pkg), remote.Host, remote.Path)
		}

		if err := copyFileViaSCP(client, pkg, remote.Path, verbose); err != nil {
			return fmt.Errorf("failed to deploy %s: %w", pkg, err)
		}

		checksumFile := pkg + ".sha256"
		if _, err := os.Stat(checksumFile); err == nil {
			if err := copyFileViaSCP(client, checksumFile, remote.Path, verbose); err != nil {
				return fmt.Errorf("failed to deploy checksum file: %w", err)
			}
			if verbose {
				fmt.Printf("  Also deployed checksum: %s\n", filepath.Base(checksumFile))
			}
		}
	}

	if verbose {
		fmt.Printf("Successfully deployed %d package(s) to %s:%s\n", len(packages), remote.Host, remote.Path)
	}

	return nil
}

func createSSHConfig(remote RemoteTarget, verbose bool) (*ssh.ClientConfig, error) {
	authMethods := []ssh.AuthMethod{}

	if remote.SSHKey != "" {
		keyPath := expandPath(remote.SSHKey)
		keyBytes, err := os.ReadFile(keyPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read SSH key %s: %w", keyPath, err)
		}

		signer, err := ssh.ParsePrivateKey(keyBytes)
		if err != nil {
			return nil, fmt.Errorf("failed to parse SSH key: %w", err)
		}

		authMethods = append(authMethods, ssh.PublicKeys(signer))
		if verbose {
			fmt.Printf("Using SSH key authentication: %s\n", keyPath)
		}
	}

	if len(authMethods) == 0 {
		return nil, fmt.Errorf("no authentication method available, SSH key required")
	}

	return &ssh.ClientConfig{
		User:            remote.User,
		Auth:            authMethods,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         30 * time.Second,
	}, nil
}

func copyFileViaSCP(client *ssh.Client, localPath, remoteDir string, verbose bool) error {
	session, err := client.NewSession()
	if err != nil {
		return err
	}
	defer session.Close()

	fileName := filepath.Base(localPath)

	file, err := os.Open(localPath)
	if err != nil {
		return err
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		return err
	}

	go func() {
		w, _ := session.StdinPipe()
		defer w.Close()
		fmt.Fprintf(w, "C%04o %d %s\n", fileInfo.Mode().Perm(), fileInfo.Size(), fileName)
		io.Copy(w, file)
		fmt.Fprint(w, "\x00")
	}()

	var stderr bytes.Buffer
	session.Stderr = &stderr

	cmd := fmt.Sprintf("scp -t %s", remoteDir)
	if err := session.Run(cmd); err != nil {
		return fmt.Errorf("scp failed: %v, stderr: %s", err, stderr.String())
	}

	return nil
}

func expandPath(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, path[2:])
	}
	return path
}

func copyFile(src, dst string) error {
	source, err := os.Open(src)
	if err != nil {
		return err
	}
	defer source.Close()

	destination, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destination.Close()

	_, err = io.Copy(destination, source)
	if err != nil {
		return err
	}

	sourceInfo, err := os.Stat(src)
	if err != nil {
		return err
	}

	return os.Chmod(dst, sourceInfo.Mode())
}
