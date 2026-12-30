package main

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
)

// ScoreData represents the JSON structure for high score persistence.
type ScoreData struct {
	HighScore int `json:"high_score"`
}

const (
	configDirName = "swarm-defense"
	scoreFileName = "highscores.json"
)

// userConfigDir resolves the OS user configuration directory.
// Overridden in tests to avoid touching real user settings.
var userConfigDir = os.UserConfigDir

// highScorePath returns the full path to the user's high score file inside
// the operating system's standard user configuration directory.
func highScorePath() (string, error) {
	configDir, err := userConfigDir()
	if err != nil {
		return "", err
	}
	if configDir == "" {
		return "", errors.New("user config directory is empty")
	}
	return filepath.Join(configDir, configDirName, scoreFileName), nil
}

// LoadHighScore loads the high score from the user's configuration directory.
// Returns 0 if the file does not exist or cannot be loaded.
func LoadHighScore() int {
	path, err := highScorePath()
	if err != nil {
		log.Printf("warning: could not resolve high score path: %v", err)
		return 0
	}

	score, err := loadFromFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Printf("warning: could not load high score: %v", err)
		}
		return 0
	}

	return score
}

// SaveHighScore persists the high score to the user's configuration directory.
// Errors are logged and handled without panicking or falling back to the
// current working directory.
func SaveHighScore(score int) {
	path, err := highScorePath()
	if err != nil {
		log.Printf("warning: could not resolve high score path: %v", err)
		return
	}

	if err := saveToFile(path, ScoreData{HighScore: score}); err != nil {
		log.Printf("warning: could not save high score: %v", err)
	}
}

// loadFromFile reads and decodes the ScoreData from a given path.
func loadFromFile(path string) (int, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	var data ScoreData
	if err := decoder.Decode(&data); err != nil {
		return 0, err
	}

	return data.HighScore, nil
}

// saveToFile writes the ScoreData to the given path using an atomic write
// with private directory (0700) and file (0600) permissions.
func saveToFile(path string, data ScoreData) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	bytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	// Attempt atomic write: write to private temp file, sync, close, rename.
	tempFile, err := os.CreateTemp(dir, "swarm_defense_score_temp_*.json")
	if err == nil {
		tempName := tempFile.Name()
		defer os.Remove(tempName)

		if err := writeAndSync(tempFile, bytes); err == nil {
			if err := os.Rename(tempName, path); err == nil {
				return nil
			}
		}
	}

	// Fallback to direct private file write if atomic rename fails.
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	return writeAndSync(file, bytes)
}

func writeAndSync(file *os.File, data []byte) error {
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}
