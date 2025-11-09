package job

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

var (
	configMu sync.Mutex
	dataDir  = "data"
)

// Config defines queue configuration parameters
type Config struct {
	MaxRetries  int     `json:"max_retries"`
	BackoffBase float64 `json:"backoff_base"`
}

func SaveConfig(c Config) error {
	configMu.Lock()
	defer configMu.Unlock()

	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dataDir, "config.json"), data, 0644)
}

func LoadConfig() (Config, error) {
	configMu.Lock()
	defer configMu.Unlock()

	path := filepath.Join(dataDir, "config.json")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return Config{}, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		return Config{}, err
	}
	return c, nil
}
