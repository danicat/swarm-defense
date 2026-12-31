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

import (
	"testing"

	"swarm-defense/internal/sim"
)

func TestGameLayout(t *testing.T) {
	g := &Game{}
	w, h := g.Layout(1280, 960)
	if w != sim.ScreenWidth || h != sim.ScreenHeight {
		t.Errorf("Layout() = (%d, %d), want (%d, %d)", w, h, sim.ScreenWidth, sim.ScreenHeight)
	}
}

func TestHitTestCatalog(t *testing.T) {
	if slot := hitTestCatalog(hudCatalogX+4, hudCatalogY+4); slot != 0 {
		t.Errorf("hitTestCatalog slot 0 = %d, want 0", slot)
	}
	if slot := hitTestCatalog(hudCatalogX+7*hudSlotStride+4, hudCatalogY+4); slot != 7 {
		t.Errorf("hitTestCatalog slot 7 = %d, want 7", slot)
	}
	if slot := hitTestCatalog(10, 10); slot != -1 {
		t.Errorf("hitTestCatalog outside = %d, want -1", slot)
	}
}

type memoryScoreStore struct {
	score int
	saves int
}

func (m *memoryScoreStore) Load() int      { return m.score }
func (m *memoryScoreStore) Save(score int) { m.score = score; m.saves++ }

func TestDispatchEventsSavesHighScore(t *testing.T) {
	store := &memoryScoreStore{}
	s := sim.New(1, 0)
	s.HighScore = 420
	g := &Game{
		sim:    s,
		sounds: NewSoundSystem(nil),
		store:  store,
	}

	g.dispatchEvents([]sim.EventKind{sim.EventArrowShoot, sim.EventNewHighScore})
	if store.saves != 1 || store.score != 420 {
		t.Errorf("store = (saves=%d, score=%d), want (1, 420)", store.saves, store.score)
	}
}

func TestMenuHitTests(t *testing.T) {
	if idx := hitTestTitleMenu(titleBtnX+10, titleBtnY+10); idx != sim.TitleMenuStart {
		t.Errorf("hitTestTitleMenu start = %d, want %d", idx, sim.TitleMenuStart)
	}
	if idx := hitTestTitleMenu(titleBtnX+10, titleBtnY+titleBtnStride+10); idx != sim.TitleMenuOptions {
		t.Errorf("hitTestTitleMenu options = %d, want %d", idx, sim.TitleMenuOptions)
	}
	if idx := hitTestOptionsMenu(optRowX+10, optRowY+10); idx != sim.OptionsMenuArtStyle {
		t.Errorf("hitTestOptionsMenu artStyle = %d, want %d", idx, sim.OptionsMenuArtStyle)
	}
	if idx := hitTestOverMenu(overBtnX[0]+10, overBtnY+10); idx != sim.OverMenuRetry {
		t.Errorf("hitTestOverMenu retry = %d, want %d", idx, sim.OverMenuRetry)
	}
	if idx := hitTestOverMenu(overBtnX[1]+10, overBtnY+10); idx != sim.OverMenuTitle {
		t.Errorf("hitTestOverMenu title = %d, want %d", idx, sim.OverMenuTitle)
	}
}
