//go:build js && wasm

package main

import (
	"strconv"
	"syscall/js"
)

const wasmScoreStorageKey = "swarm_defense_high_score"

// LocalStorageScoreStore persists high scores in browser localStorage.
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
