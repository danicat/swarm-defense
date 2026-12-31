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

package main

import "swarm-defense/internal/sim"

// ScoreStore persists and retrieves the player's high score.
type ScoreStore interface {
	Load() int
	Save(score int)
}

// UserSettings holds player preferences persisted across sessions.
type UserSettings struct {
	ArtStyle  sim.ArtStyle
	Muted     bool
	GameSpeed int // 1 or 2
}

// SettingsStore is an optional extension of ScoreStore for persisting settings.
type SettingsStore interface {
	LoadSettings() UserSettings
	SaveSettings(settings UserSettings, highScore int)
}

// ScoreData represents the JSON structure for high score and settings persistence.
type ScoreData struct {
	HighScore int    `json:"high_score"`
	ArtStyle  string `json:"art_style,omitempty"`
	Muted     bool   `json:"muted,omitempty"`
	GameSpeed int    `json:"game_speed,omitempty"`
}

func artStyleToString(a sim.ArtStyle) string {
	if a == sim.ArtStyleClassic {
		return "classic"
	}
	return "anime"
}

func parseArtStyle(s string) sim.ArtStyle {
	if s == "classic" {
		return sim.ArtStyleClassic
	}
	return sim.ArtStyleAnime
}
