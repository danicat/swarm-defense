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

//go:build js && wasm

package main

import (
	"encoding/json"
	"strconv"
	"syscall/js"

	"swarm-defense/internal/sim"
)

const (
	wasmScoreStorageKey    = "swarm_defense_high_score"
	wasmSettingsStorageKey = "swarm_defense_settings"
)

// LocalStorageScoreStore persists high scores and settings in browser localStorage.
type LocalStorageScoreStore struct{}

// NewDefaultScoreStore returns the platform-native ScoreStore for WebAssembly.
func NewDefaultScoreStore() ScoreStore {
	return &LocalStorageScoreStore{}
}

func (l *LocalStorageScoreStore) Load() (score int) {
	defer func() {
		if recover() != nil {
			score = 0
		}
	}()

	storage := js.Global().Get("localStorage")
	if !storage.Truthy() {
		return 0
	}
	val := storage.Call("getItem", wasmScoreStorageKey)
	if val.IsNull() || val.IsUndefined() {
		return 0
	}
	n, err := strconv.Atoi(val.String())
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func (l *LocalStorageScoreStore) Save(score int) {
	defer func() {
		_ = recover()
	}()

	storage := js.Global().Get("localStorage")
	if !storage.Truthy() {
		return
	}
	storage.Call("setItem", wasmScoreStorageKey, strconv.Itoa(score))
}

func (l *LocalStorageScoreStore) LoadSettings() (settings UserSettings) {
	settings = UserSettings{ArtStyle: sim.ArtStyleAnime, GameSpeed: 1}
	defer func() {
		_ = recover()
	}()

	storage := js.Global().Get("localStorage")
	if !storage.Truthy() {
		return settings
	}
	val := storage.Call("getItem", wasmSettingsStorageKey)
	if val.IsNull() || val.IsUndefined() {
		return settings
	}
	var data ScoreData
	if err := json.Unmarshal([]byte(val.String()), &data); err != nil {
		return settings
	}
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

func (l *LocalStorageScoreStore) SaveSettings(settings UserSettings, highScore int) {
	defer func() {
		_ = recover()
	}()

	storage := js.Global().Get("localStorage")
	if !storage.Truthy() {
		return
	}
	data := ScoreData{
		HighScore: highScore,
		ArtStyle:  artStyleToString(settings.ArtStyle),
		Muted:     settings.Muted,
		GameSpeed: settings.GameSpeed,
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return
	}
	storage.Call("setItem", wasmSettingsStorageKey, string(raw))
}
