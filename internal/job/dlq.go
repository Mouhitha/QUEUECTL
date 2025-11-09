package job

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

var dlqMu sync.Mutex
var dlqFile = filepath.Join(dataDir, "dlq.json")

func LoadDLQ() ([]Job, error) {
	dlqMu.Lock()
	defer dlqMu.Unlock()

	if _, err := os.Stat(dlqFile); os.IsNotExist(err) {
		return []Job{}, nil
	}

	data, err := os.ReadFile(dlqFile)
	if err != nil {
		return nil, err
	}

	var jobs []Job
	if len(data) == 0 {
		return []Job{}, nil
	}

	if err := json.Unmarshal(data, &jobs); err != nil {
		return nil, err
	}

	return jobs, nil
}

func SaveDLQ(jobs []Job) error {
	dlqMu.Lock()
	defer dlqMu.Unlock()

	EnsureDataDir()

	data, err := json.MarshalIndent(jobs, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dlqFile, data, 0644)
}

func AddToDLQ(j Job) error {
	jobs, _ := LoadDLQ()
	jobs = append(jobs, j)
	return SaveDLQ(jobs)
}

func RemoveFromDLQ(id string) error {
	jobs, err := LoadDLQ()
	if err != nil {
		return err
	}

	var updated []Job
	for _, j := range jobs {
		if j.ID != id {
			updated = append(updated, j)
		}
	}
	return SaveDLQ(updated)
}

func ClearDLQ() error {
	return os.WriteFile(dlqFile, []byte("[]"), 0644)
}
