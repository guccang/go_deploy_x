package packager

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type PackageOptions struct {
	Format       string
	IncludeFiles []string
	Compress     bool
	OutputDir    string
	BuildDir     string
	Version      string
	Verbose      bool
}

type PackageResult struct {
	Format     string
	OutputPath string
	Checksum   string
	Error      error
}

func Package(opts PackageOptions) ([]PackageResult, error) {
	if opts.Format == "" {
		opts.Format = "tar.gz"
	}

	if opts.OutputDir == "" {
		opts.OutputDir = "dist"
	}

	if opts.BuildDir == "" {
		opts.BuildDir = "dist"
	}

	if err := os.MkdirAll(opts.OutputDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	buildFiles, err := os.ReadDir(opts.BuildDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read build directory: %w", err)
	}

	var binaries []string
	for _, entry := range buildFiles {
		if !entry.IsDir() && isExecutableFile(entry.Name()) {
			binaries = append(binaries, entry.Name())
		}
	}

	if len(binaries) == 0 {
		return nil, fmt.Errorf("no binary files found in %s", opts.BuildDir)
	}

	results := make([]PackageResult, 0, len(binaries))

	for _, binary := range binaries {
		binaryPath := filepath.Join(opts.BuildDir, binary)
		result := PackageResult{}

		var outputPath string
		var err error

		switch strings.ToLower(opts.Format) {
		case "tar.gz", "tgz":
			outputPath = strings.TrimSuffix(binary, filepath.Ext(binary)) + ".tar.gz"
			outputPath = filepath.Join(opts.OutputDir, outputPath)
			err = createTarGz(binaryPath, outputPath, opts)
			result.Format = "tar.gz"
		case "zip":
			outputPath = strings.TrimSuffix(binary, filepath.Ext(binary)) + ".zip"
			outputPath = filepath.Join(opts.OutputDir, outputPath)
			err = createZip(binaryPath, outputPath, opts)
			result.Format = "zip"
		default:
			err = fmt.Errorf("unsupported format: %s", opts.Format)
		}

		if err != nil {
			result.Error = err
			result.OutputPath = outputPath
			results = append(results, result)
			continue
		}

		checksum, err := calculateChecksum(outputPath)
		if err != nil {
			result.Error = fmt.Errorf("failed to calculate checksum: %w", err)
			result.OutputPath = outputPath
			results = append(results, result)
			continue
		}

		result.OutputPath = outputPath
		result.Checksum = checksum
		results = append(results, result)

		if opts.Verbose {
			fmt.Printf("✓ Packaged %s -> %s (SHA256: %s)\n", binary, outputPath, checksum)
		}

		checksumFile := outputPath + ".sha256"
		if err := os.WriteFile(checksumFile, []byte(checksum+"  "+filepath.Base(outputPath)+"\n"), 0644); err != nil {
			return results, fmt.Errorf("failed to write checksum file: %w", err)
		}
	}

	return results, nil
}

func createTarGz(binaryPath, outputPath string, opts PackageOptions) error {
	outputFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outputFile.Close()

	gzipWriter := gzip.NewWriter(outputFile)
	defer gzipWriter.Close()

	tarWriter := tar.NewWriter(gzipWriter)
	defer tarWriter.Close()

	binaryName := filepath.Base(binaryPath)
	if err := addFileToTar(tarWriter, binaryPath, binaryName); err != nil {
		return fmt.Errorf("failed to add binary to tar: %w", err)
	}

	for _, includeFile := range opts.IncludeFiles {
		if _, err := os.Stat(includeFile); err == nil {
			if err := addFileToTar(tarWriter, includeFile, filepath.Base(includeFile)); err != nil {
				return fmt.Errorf("failed to add %s to tar: %w", includeFile, err)
			}
		}
	}

	return nil
}

func createZip(binaryPath, outputPath string, opts PackageOptions) error {
	outputFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outputFile.Close()

	zipWriter := zip.NewWriter(outputFile)
	defer zipWriter.Close()

	binaryName := filepath.Base(binaryPath)
	if err := addFileToZip(zipWriter, binaryPath, binaryName); err != nil {
		return fmt.Errorf("failed to add binary to zip: %w", err)
	}

	for _, includeFile := range opts.IncludeFiles {
		if _, err := os.Stat(includeFile); err == nil {
			if err := addFileToZip(zipWriter, includeFile, filepath.Base(includeFile)); err != nil {
				return fmt.Errorf("failed to add %s to zip: %w", includeFile, err)
			}
		}
	}

	return nil
}

func addFileToTar(tarWriter *tar.Writer, filePath, tarName string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		return err
	}

	header := &tar.Header{
		Name:    tarName,
		Size:    stat.Size(),
		Mode:    int64(stat.Mode()),
		ModTime: stat.ModTime(),
	}

	if err := tarWriter.WriteHeader(header); err != nil {
		return err
	}

	_, err = io.Copy(tarWriter, file)
	return err
}

func addFileToZip(zipWriter *zip.Writer, filePath, zipName string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		return err
	}

	header, err := zip.FileInfoHeader(stat)
	if err != nil {
		return err
	}
	header.Name = zipName
	header.Method = zip.Deflate

	writer, err := zipWriter.CreateHeader(header)
	if err != nil {
		return err
	}

	_, err = io.Copy(writer, file)
	return err
}

func calculateChecksum(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

func isExecutableFile(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return ext == "" || ext == ".exe"
}
