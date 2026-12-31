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

package assets

import (
	"image"
	"testing"
)

var expectedClips = []struct {
	name      string
	minFrames int
	w, h      int
}{
	{"tile_grass_a", 1, 32, 32},
	{"tile_grass_b", 1, 32, 32},
	{"tile_path", 1, 32, 32},
	{"tile_obstacle", 1, 32, 32},
	{"tile_foundation", 1, 32, 32},
	{"tile_enemy_base", 4, 32, 32},
	{"tile_player_base", 4, 32, 32},
	{"bld_arrow", 4, 32, 32},
	{"bld_cannon", 4, 32, 32},
	{"bld_ice", 4, 32, 32},
	{"bld_mine", 4, 32, 32},
	{"unit_knight", 4, 32, 32},
	{"unit_archer", 4, 32, 32},
	{"unit_mage", 4, 32, 32},
	{"unit_healer", 4, 32, 32},
	{"enemy_goblin", 4, 32, 32},
	{"enemy_orc", 4, 32, 32},
	{"enemy_troll", 4, 32, 32},
	{"enemy_bat", 4, 32, 32},
	{"enemy_fire_elem", 4, 32, 32},
	{"enemy_assassin", 4, 32, 32},
	{"enemy_necro", 4, 32, 32},
	{"enemy_skeleton", 4, 32, 32},
	{"enemy_dragon_boss", 4, 64, 64},
	{"proj_arrow", 1, 16, 16},
	{"proj_cannon", 1, 16, 16},
	{"proj_ice", 1, 16, 16},
	{"proj_fire", 1, 16, 16},
	{"proj_magic", 1, 16, 16},
	{"proj_heal", 1, 16, 16},
}

func TestEmbeddedSpritesAndManifestsValid(t *testing.T) {
	for _, tc := range expectedClips {
		m, err := LoadManifest(tc.name)
		if err != nil {
			t.Fatalf("LoadManifest(%q) error: %v", tc.name, err)
		}
		if len(m.Frames) < tc.minFrames {
			t.Errorf("%q frames = %d, want >= %d", tc.name, len(m.Frames), tc.minFrames)
		}
		img, err := DecodeSpritePNG(tc.name)
		if err != nil {
			t.Fatalf("DecodeSpritePNG(%q) error: %v", tc.name, err)
		}
		bounds := img.Bounds()
		for i, f := range m.Frames {
			if f.Frame.W != tc.w || f.Frame.H != tc.h {
				t.Errorf("%q frame %d size = %dx%d, want %dx%d", tc.name, i, f.Frame.W, f.Frame.H, tc.w, tc.h)
			}
			r := image.Rect(f.Frame.X, f.Frame.Y, f.Frame.X+f.Frame.W, f.Frame.Y+f.Frame.H)
			if !r.In(bounds) {
				t.Errorf("%q frame %d rect %v out of PNG bounds %v", tc.name, i, r, bounds)
			}
		}
	}
}
