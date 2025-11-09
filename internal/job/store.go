package job

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var jobMu sync.Mutex

func EnsureDataDir() {
	_ = os.MkdirAll(dataDir, 0755)
}

func SaveJob(j Job) error {
	jobMu.Lock()
	defer jobMu.Unlock()

	EnsureDataDir()
	j.UpdatedAt = time.Now()

	path := filepath.Join(dataDir, j.ID+".json")
	data, err := json.MarshalIndent(j, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func UpdateJob(j Job) error {
	return SaveJob(j) // For now, update = overwrite existing job file
}

func LoadJob(id string) (Job, error) {
	jobMu.Lock()
	defer jobMu.Unlock()

	path := filepath.Join(dataDir, id+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		return Job{}, err
	}

	var j Job
	if err := json.Unmarshal(data, &j); err != nil {
		return Job{}, err
	}
	return j, nil
}

func LoadJobs() ([]Job, error) {
	jobMu.Lock()
	defer jobMu.Unlock()

	files, err := os.ReadDir(dataDir)
	if err != nil {
		return nil, err
	}

	var jobs []Job
	for _, f := range files {
		if filepath.Ext(f.Name()) == ".json" && f.Name() != "dlq.json" && f.Name() != "config.json" {
			data, err := os.ReadFile(filepath.Join(dataDir, f.Name()))
			if err != nil {
				continue
			}
			var j Job
			if err := json.Unmarshal(data, &j); err == nil {
				jobs = append(jobs, j)
			}
		}
	}
	return jobs, nil
}

func DeleteJob(id string) error {
	jobMu.Lock()
	defer jobMu.Unlock()
	return os.Remove(filepath.Join(dataDir, id+".json"))
}
