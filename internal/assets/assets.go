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
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"path"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed sprites/*.png sprites/*.json sprites_anime/*.png sprites_anime/*.json art/*.jpg
var SpriteFS embed.FS

// StyleDirClassic and StyleDirAnime identify the embedded sprite set folders.
const (
	StyleDirClassic = "sprites"
	StyleDirAnime   = "sprites_anime"
)

// AsepriteRect is a frame rectangle in an Aseprite JSON manifest.
type AsepriteRect struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

// AsepriteFrame describes a single frame in an Aseprite JSON array manifest.
type AsepriteFrame struct {
	Filename string       `json:"filename"`
	Frame    AsepriteRect `json:"frame"`
	Duration int          `json:"duration"`
}

// AsepriteTag describes a named animation tag in an Aseprite JSON manifest.
type AsepriteTag struct {
	Name      string `json:"name"`
	From      int    `json:"from"`
	To        int    `json:"to"`
	Direction string `json:"direction"`
}

// AsepriteMeta holds sprite sheet metadata and animation tags.
type AsepriteMeta struct {
	FrameTags []AsepriteTag `json:"frameTags"`
}

// AsepriteManifest is the parsed Aseprite JSON array manifest.
type AsepriteManifest struct {
	Frames []AsepriteFrame `json:"frames"`
	Meta   AsepriteMeta    `json:"meta"`
}

// SpriteClip holds pre-sliced Ebitengine frames and timing metadata for a sprite.
// All frames are sliced once at boot so Draw() performs zero allocations.
type SpriteClip struct {
	Name        string
	Frames      []*ebiten.Image
	DurationsMS []int
	FrameWidth  int
	FrameHeight int
}

// FrameAt returns the frame image for the given animation index, wrapping cleanly.
func (c *SpriteClip) FrameAt(index int) *ebiten.Image {
	if c == nil || len(c.Frames) == 0 {
		return nil
	}
	n := len(c.Frames)
	idx := index % n
	if idx < 0 {
		idx += n
	}
	return c.Frames[idx]
}

// FrameForTick returns the frame image for a 60 Hz tick counter, honoring the
// manifest's frame durations.
func (c *SpriteClip) FrameForTick(tick int) *ebiten.Image {
	if c == nil || len(c.Frames) == 0 {
		return nil
	}
	if len(c.Frames) == 1 {
		return c.Frames[0]
	}
	totalMS := 0
	for _, d := range c.DurationsMS {
		if d > 0 {
			totalMS += d
		} else {
			totalMS += 100
		}
	}
	if totalMS <= 0 {
		return c.Frames[0]
	}
	elapsedMS := (tick * 1000 / 60) % totalMS
	if elapsedMS < 0 {
		elapsedMS += totalMS
	}
	acc := 0
	for i, d := range c.DurationsMS {
		if d <= 0 {
			d = 100
		}
		acc += d
		if elapsedMS < acc {
			return c.Frames[i]
		}
	}
	return c.Frames[len(c.Frames)-1]
}

// LoadManifest reads and validates an embedded Aseprite JSON manifest from the
// default (Classic) sprite directory.
func LoadManifest(name string) (*AsepriteManifest, error) {
	return LoadManifestFrom(StyleDirClassic, name)
}

// LoadManifestFrom reads and validates an embedded Aseprite JSON manifest from dir.
func LoadManifestFrom(dir, name string) (*AsepriteManifest, error) {
	jsonPath := path.Join(dir, name+".json")
	data, err := SpriteFS.ReadFile(jsonPath)
	if err != nil {
		return nil, fmt.Errorf("assets: read manifest %q: %w", jsonPath, err)
	}
	var m AsepriteManifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("assets: parse manifest %q: %w", jsonPath, err)
	}
	if len(m.Frames) == 0 {
		return nil, fmt.Errorf("assets: manifest %q has no frames", jsonPath)
	}
	return &m, nil
}

// DecodeSpritePNG decodes an embedded PNG sprite sheet from the default (Classic) directory.
func DecodeSpritePNG(name string) (image.Image, error) {
	return DecodeSpritePNGFrom(StyleDirClassic, name)
}

// DecodeSpritePNGFrom decodes an embedded PNG sprite sheet from dir.
func DecodeSpritePNGFrom(dir, name string) (image.Image, error) {
	pngPath := path.Join(dir, name+".png")
	data, err := SpriteFS.ReadFile(pngPath)
	if err != nil {
		return nil, fmt.Errorf("assets: read png %q: %w", pngPath, err)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("assets: decode png %q: %w", pngPath, err)
	}
	return img, nil
}

// LoadClip decodes the embedded PNG + Aseprite JSON from the default (Classic) directory.
func LoadClip(name string) (*SpriteClip, error) {
	return LoadClipFrom(StyleDirClassic, name)
}

// LoadClipFrom decodes the embedded PNG + Aseprite JSON from dir and pre-slices all
// frames into standalone Ebitengine images once at startup.
func LoadClipFrom(dir, name string) (*SpriteClip, error) {
	manifest, err := LoadManifestFrom(dir, name)
	if err != nil {
		return nil, err
	}
	decoded, err := DecodeSpritePNGFrom(dir, name)
	if err != nil {
		return nil, err
	}
	sheet := ebiten.NewImageFromImage(decoded)
	bounds := decoded.Bounds()

	clip := &SpriteClip{
		Name:        name,
		Frames:      make([]*ebiten.Image, len(manifest.Frames)),
		DurationsMS: make([]int, len(manifest.Frames)),
		FrameWidth:  manifest.Frames[0].Frame.W,
		FrameHeight: manifest.Frames[0].Frame.H,
	}

	for i, f := range manifest.Frames {
		rect := image.Rect(f.Frame.X, f.Frame.Y, f.Frame.X+f.Frame.W, f.Frame.Y+f.Frame.H)
		if !rect.In(bounds) {
			return nil, fmt.Errorf("assets: frame %d (%v) of %q out of sheet bounds %v", i, rect, name, bounds)
		}
		clip.Frames[i] = sheet.SubImage(rect).(*ebiten.Image)
		if f.Duration > 0 {
			clip.DurationsMS[i] = f.Duration
		} else {
			clip.DurationsMS[i] = 100
		}
	}

	return clip, nil
}

// LoadArtImage decodes an embedded 2D anime illustration JPEG from art/<name>.jpg.
func LoadArtImage(name string) (*ebiten.Image, error) {
	artPath := path.Join("art", name+".jpg")
	data, err := SpriteFS.ReadFile(artPath)
	if err != nil {
		return nil, fmt.Errorf("assets: read art %q: %w", artPath, err)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("assets: decode art %q: %w", artPath, err)
	}
	return ebiten.NewImageFromImage(img), nil
}
