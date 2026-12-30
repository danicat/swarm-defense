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
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestHighScorePathUsesUserConfigDir(t *testing.T) {
	tempConfigDir := t.TempDir()
	orig := userConfigDir
	userConfigDir = func() (string, error) {
		return tempConfigDir, nil
	}
	t.Cleanup(func() {
		userConfigDir = orig
	})

	got, err := highScorePath()
	if err != nil {
		t.Fatalf("highScorePath() unexpected error: %v", err)
	}

	want := filepath.Join(tempConfigDir, "swarm-defense", "highscores.json")
	if got != want {
		t.Errorf("highScorePath() = %q, want %q", got, want)
	}
}

func TestSaveAndLoadHighScoreIsolated(t *testing.T) {
	tempConfigDir := t.TempDir()
	workDir := t.TempDir()
	t.Chdir(workDir)

	orig := userConfigDir
	userConfigDir = func() (string, error) {
		return tempConfigDir, nil
	}
	t.Cleanup(func() {
		userConfigDir = orig
	})

	// Initially no file exists: should return 0 without creating files.
	if got := LoadHighScore(); got != 0 {
		t.Errorf("LoadHighScore() before save = %d, want 0", got)
	}

	// Save and reload score.
	const expectedScore = 4250
	SaveHighScore(expectedScore)

	if got := LoadHighScore(); got != expectedScore {
		t.Errorf("LoadHighScore() = %d, want %d", got, expectedScore)
	}

	// Overwrite with higher score.
	const newHighScore = 9999
	SaveHighScore(newHighScore)

	if got := LoadHighScore(); got != newHighScore {
		t.Errorf("LoadHighScore() after overwrite = %d, want %d", got, newHighScore)
	}

	// Verify private permissions on Unix systems.
	scoreDir := filepath.Join(tempConfigDir, "swarm-defense")
	scoreFile := filepath.Join(scoreDir, "highscores.json")
	if runtime.GOOS != "windows" {
		dirInfo, err := os.Stat(scoreDir)
		if err != nil {
			t.Fatalf("stat score dir: %v", err)
		}
		if perm := dirInfo.Mode().Perm(); perm != 0700 {
			t.Errorf("score dir permissions = %04o, want 0700", perm)
		}

		fileInfo, err := os.Stat(scoreFile)
		if err != nil {
			t.Fatalf("stat score file: %v", err)
		}
		if perm := fileInfo.Mode().Perm(); perm != 0600 {
			t.Errorf("score file permissions = %04o, want 0600", perm)
		}
	}

	// Verify nothing was written to the working directory.
	entries, err := os.ReadDir(workDir)
	if err != nil {
		t.Fatalf("read workDir: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("expected no files in working directory, found %d", len(entries))
	}
}

func TestSaveAndLoadHighScoreFailsCleanlyWithoutFallback(t *testing.T) {
	workDir := t.TempDir()
	t.Chdir(workDir)

	orig := userConfigDir
	userConfigDir = func() (string, error) {
		return "", errors.New("config dir unavailable")
	}
	t.Cleanup(func() {
		userConfigDir = orig
	})

	SaveHighScore(1234)

	if got := LoadHighScore(); got != 0 {
		t.Errorf("LoadHighScore() when config dir unavailable = %d, want 0", got)
	}

	entries, err := os.ReadDir(workDir)
	if err != nil {
		t.Fatalf("read workDir: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("expected no fallback files in working directory, found %d", len(entries))
	}
}

func TestSaveAndLoadHighScoreEmptyConfigDirFailsCleanly(t *testing.T) {
	workDir := t.TempDir()
	t.Chdir(workDir)

	orig := userConfigDir
	userConfigDir = func() (string, error) {
		return "", nil
	}
	t.Cleanup(func() {
		userConfigDir = orig
	})

	SaveHighScore(5678)

	if got := LoadHighScore(); got != 0 {
		t.Errorf("LoadHighScore() with empty config dir = %d, want 0", got)
	}

	entries, err := os.ReadDir(workDir)
	if err != nil {
		t.Fatalf("read workDir: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("expected no fallback files in working directory, found %d", len(entries))
	}
}

func TestSaveAndLoadFromFile(t *testing.T) {
	testPath := filepath.Join(t.TempDir(), "highscores.json")

	score, err := loadFromFile(testPath)
	if err == nil {
		t.Errorf("expected error when loading non-existent file, got none")
	}
	if score != 0 {
		t.Errorf("expected score 0, got %d", score)
	}

	if err := saveToFile(testPath, ScoreData{HighScore: 4250}); err != nil {
		t.Fatalf("failed to save score: %v", err)
	}

	loadedScore, err := loadFromFile(testPath)
	if err != nil {
		t.Fatalf("failed to load score: %v", err)
	}
	if loadedScore != 4250 {
		t.Errorf("expected loaded score 4250, got %d", loadedScore)
	}
}
