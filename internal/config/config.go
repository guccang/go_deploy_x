package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

type ProjectConfig struct {
	Name   string `yaml:"name" mapstructure:"name" json:"name"`
	Main   string `yaml:"main" mapstructure:"main" json:"main"`
	Output string `yaml:"output" mapstructure:"output" json:"output"`
}

type BuildConfig struct {
	Platforms []string `yaml:"platforms" mapstructure:"platforms" json:"platforms"`
	Ldflags   string   `yaml:"ldflags" mapstructure:"ldflags" json:"ldflags"`
	Tags      []string `yaml:"tags" mapstructure:"tags" json:"tags"`
	GCFlags   string   `yaml:"gcflags" mapstructure:"gcflags" json:"gcflags"`
}

type PackageConfig struct {
	Format       string   `yaml:"format" mapstructure:"format" json:"format"`
	IncludeFiles []string `yaml:"include_files" mapstructure:"include_files" json:"include_files"`
	Compress     bool     `yaml:"compress" mapstructure:"compress" json:"compress"`
}

type RemoteDeployConfig struct {
	Host   string `yaml:"host" mapstructure:"host" json:"host"`
	User   string `yaml:"user" mapstructure:"user" json:"user"`
	Path   string `yaml:"path" mapstructure:"path" json:"path"`
	SSHKey string `yaml:"ssh_key" mapstructure:"ssh_key" json:"ssh_key"`
	Port   int    `yaml:"port" mapstructure:"port" json:"port"`
}

type DeployConfig struct {
	Local  string               `yaml:"local" mapstructure:"local" json:"local"`
	Remote []RemoteDeployConfig `yaml:"remote" mapstructure:"remote" json:"remote"`
}

type AppVersionConfig struct {
	Current       string `yaml:"current" mapstructure:"current" json:"current"`
	AutoIncrement string `yaml:"auto_increment" mapstructure:"auto_increment" json:"auto_increment"`
}

type Config struct {
	ConfigVersion string           `yaml:"config_version" mapstructure:"config_version" json:"config_version"`
	Project       ProjectConfig    `yaml:"project" mapstructure:"project" json:"project"`
	Build         BuildConfig      `yaml:"build" mapstructure:"build" json:"build"`
	Package       PackageConfig    `yaml:"package" mapstructure:"package" json:"package"`
	Deploy        DeployConfig     `yaml:"deploy" mapstructure:"deploy" json:"deploy"`
	AppVersion    AppVersionConfig `yaml:"app_version" mapstructure:"app_version" json:"app_version"`
}

func Load(configFile string) (*Config, error) {
	viper.SetConfigFile(configFile)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	if err := validateConfig(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func DefaultConfig() *Config {
	return &Config{
		ConfigVersion: "1.0",
		Project: ProjectConfig{
			Name:   "myapp",
			Main:   "./cmd/myapp",
			Output: "./dist",
		},
		Build: BuildConfig{
			Platforms: []string{
				"linux/amd64",
				"darwin/amd64",
				"windows/amd64",
				"linux/arm64",
			},
			Ldflags: "-X main.Version={{.Version}}",
			Tags:    []string{},
			GCFlags: "",
		},
		Package: PackageConfig{
			Format:       "tar.gz",
			IncludeFiles: []string{"README.md"},
			Compress:     true,
		},
		Deploy: DeployConfig{
			Local:  "/usr/local/bin",
			Remote: []RemoteDeployConfig{},
		},
		AppVersion: AppVersionConfig{
			Current:       "1.0.0",
			AutoIncrement: "patch",
		},
	}
}

func Save(configFile string, cfg *Config) error {
	viper.SetConfigFile(configFile)
	viper.SetConfigType("yaml")

	viper.Set("config_version", cfg.ConfigVersion)
	viper.Set("project", cfg.Project)
	viper.Set("build", cfg.Build)
	viper.Set("package", cfg.Package)
	viper.Set("deploy", cfg.Deploy)
	viper.Set("app_version", cfg.AppVersion)

	dir := filepath.Dir(configFile)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	if err := viper.WriteConfig(); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

func validateConfig(cfg *Config) error {
	if cfg.Project.Name == "" {
		return fmt.Errorf("project name is required")
	}
	if cfg.Project.Main == "" {
		return fmt.Errorf("project main path is required")
	}
	if len(cfg.Build.Platforms) == 0 {
		return fmt.Errorf("at least one build platform must be specified")
	}
	return nil
}
