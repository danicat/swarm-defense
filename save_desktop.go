// Copyright 2026 Daniela Petruzalek
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

//go:build !js

package main

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"

	"swarm-defense/internal/sim"
)

const (
	configDirName = "swarm-defense"
	scoreFileName = "highscores.json"
)

// userConfigDir resolves the OS user configuration directory.
// Overridden in tests to avoid touching real user settings.
var userConfigDir = os.UserConfigDir

// FileScoreStore persists high scores in the OS user configuration directory.
type FileScoreStore struct {
	configDirFn func() (string, error)
}

// NewDefaultScoreStore returns the platform-native ScoreStore.
func NewDefaultScoreStore() ScoreStore {
	return &FileScoreStore{configDirFn: func() (string, error) {
		return userConfigDir()
	}}
}

func (f *FileScoreStore) path() (string, error) {
	fn := f.configDirFn
	if fn == nil {
		fn = userConfigDir
	}
	configDir, err := fn()
	if err != nil {
		return "", err
	}
	if configDir == "" {
		return "", errors.New("user config directory is empty")
	}
	return filepath.Join(configDir, configDirName, scoreFileName), nil
}

// Load returns the saved high score, or 0 if none exists or an error occurs.
func (f *FileScoreStore) Load() int {
	path, err := f.path()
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

// Save persists the high score using an atomic write in the user config directory,
// preserving any previously stored settings.
func (f *FileScoreStore) Save(score int) {
	path, err := f.path()
	if err != nil {
		log.Printf("warning: could not resolve high score path: %v", err)
		return
	}

	data := loadDataOrDefault(path)
	data.HighScore = score
	if err := saveToFile(path, data); err != nil {
		log.Printf("warning: could not save high score: %v", err)
	}
}

// LoadSettings retrieves saved user preferences, defaulting to Anime Pixel, unmuted, 1x speed.
func (f *FileScoreStore) LoadSettings() UserSettings {
	path, err := f.path()
	if err != nil {
		return UserSettings{ArtStyle: sim.ArtStyleAnime, GameSpeed: 1}
	}
	data := loadDataOrDefault(path)
	spd := data.GameSpeed
	if spd != 2 {
		spd = 1
	}
	return UserSettings{
		ArtStyle:  parseArtStyle(data.ArtStyle),
		Muted:     data.Muted,
		GameSpeed: spd,
	}
}

// SaveSettings persists both user preferences and high score atomically.
func (f *FileScoreStore) SaveSettings(settings UserSettings, highScore int) {
	path, err := f.path()
	if err != nil {
		log.Printf("warning: could not resolve settings path: %v", err)
		return
	}
	data := loadDataOrDefault(path)
	if highScore > data.HighScore {
		data.HighScore = highScore
	}
	data.ArtStyle = artStyleToString(settings.ArtStyle)
	data.Muted = settings.Muted
	data.GameSpeed = settings.GameSpeed
	if err := saveToFile(path, data); err != nil {
		log.Printf("warning: could not save settings: %v", err)
	}
}

func loadDataOrDefault(path string) ScoreData {
	file, err := os.Open(path)
	if err != nil {
		return ScoreData{ArtStyle: "anime", GameSpeed: 1}
	}
	defer file.Close()
	var data ScoreData
	if err := json.NewDecoder(file).Decode(&data); err != nil {
		return ScoreData{ArtStyle: "anime", GameSpeed: 1}
	}
	return data
}

func highScorePath() (string, error) {
	return (&FileScoreStore{}).path()
}

func LoadHighScore() int {
	return (&FileScoreStore{}).Load()
}

func SaveHighScore(score int) {
	(&FileScoreStore{}).Save(score)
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
