package config

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	vault "github.com/Ruslan-Shevyrev/Vault_GO"
)

type Logger interface {
	Info(message string)
	Error(message string)
	Warning(message string)
}

type defaultLogger struct{}

func (defaultLogger) Info(message string) {
	log.Printf("[INFO] %s\n", message)
}

func (defaultLogger) Error(message string) {
	log.Printf("[ERROR] %s\n", message)
}

func (defaultLogger) Warning(message string) {
	log.Printf("[WARNING] %s\n", message)
}

type Config struct {
	filePath string
	params   map[string]string
	loaded   bool
	vault    *vault.Vault
}

func New(
	filePath string,
	vaultServiceName string,
	vaultCertPath string,
	vaultURL string,
	logger Logger,
) (*Config, error) {

	cfg := &Config{
		filePath: filePath,
		params:   make(map[string]string),
	}

	if vaultServiceName == "" {
		vaultServiceName, _ = cfg.GetParameter("VAULT_SERVICE_NAME")
	}

	if vaultServiceName != "" {

		if vaultURL == "" {
			var err error

			vaultURL, err = cfg.GetParameter("VAULT_URL")
			if err != nil {
				return nil, err
			}
		}

		if vaultCertPath == "" {
			var err error

			vaultCertPath, err = cfg.GetParameter("VAULT_CERT_PATH")
			if err != nil {
				return nil, err
			}
		}

		v, err := vault.New(
			vaultServiceName,
			vaultCertPath,
			vaultURL,
			logger,
		)

		if err != nil {
			return nil, err
		}

		cfg.vault = v
	}

	return cfg, nil
}

func (c *Config) loadFile() error {
	c.loaded = true

	if c.filePath == "" {
		return nil
	}

	file, err := os.Open(c.filePath)
	if err != nil {
		return fmt.Errorf("config initialization error: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" ||
			strings.HasPrefix(line, "#") ||
			strings.HasPrefix(line, ";") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		c.params[key] = value
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("config initialization error: %w", err)
	}

	return nil
}

func (c *Config) GetParameter(name string) (string, error) {

	if value, exists := os.LookupEnv(name); exists {
		return value, nil
	}

	if !c.loaded {
		if err := c.loadFile(); err != nil {
			return "", err
		}
	}

	if value, exists := c.params[name]; exists {
		return value, nil
	}

	return "", fmt.Errorf("parameter '%s' not found", name)
}

func (c *Config) GetVaultParameter(
	secretPath string,
	name string,
) (string, error) {

	if c.vault != nil {

		secret, err := c.vault.GetSecret(
			secretPath,
			name,
		)

		if err == nil && secret != "" {
			return secret, nil
		}
	}

	return c.GetParameter(name)
}
