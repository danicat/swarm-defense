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
	_ "embed"
	"encoding/binary"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
)

//go:embed video/intro_frames.bin
var IntroVideoFrames []byte

//go:embed video/intro_audio.mp3
var IntroVideoAudio []byte

// VideoStream holds parsed frame slices pointing directly into an embedded
// SDV1 JPEG frame pack (zero extra memory copies).
type VideoStream struct {
	Width  int
	Height int
	FPS    int
	Frames [][]byte
}

// ParseVideoStream indexes an SDV1 packed JPEG frame stream.
func ParseVideoStream(data []byte) (*VideoStream, error) {
	if len(data) < 12 || string(data[0:4]) != "SDV1" {
		return nil, fmt.Errorf("assets: invalid video stream header")
	}
	w := int(binary.LittleEndian.Uint16(data[4:6]))
	h := int(binary.LittleEndian.Uint16(data[6:8]))
	fps := int(binary.LittleEndian.Uint16(data[8:10]))
	count := int(binary.LittleEndian.Uint16(data[10:12]))
	if w <= 0 || h <= 0 || fps <= 0 || count <= 0 {
		return nil, fmt.Errorf("assets: invalid video dimensions %dx%d @ %dfps (%d frames)", w, h, fps, count)
	}

	frames := make([][]byte, 0, count)
	off := 12
	for i := 0; i < count; i++ {
		if off+4 > len(data) {
			return nil, fmt.Errorf("assets: truncated frame %d length", i)
		}
		n := int(binary.LittleEndian.Uint32(data[off : off+4]))
		off += 4
		if n <= 0 || off+n > len(data) {
			return nil, fmt.Errorf("assets: truncated frame %d payload", i)
		}
		frames = append(frames, data[off:off+n])
		off += n
	}

	return &VideoStream{
		Width:  w,
		Height: h,
		FPS:    fps,
		Frames: frames,
	}, nil
}

// DecodeFrameInto decodes frame idx into dst (an RGBA buffer of size Width x Height).
func (v *VideoStream) DecodeFrameInto(idx int, dst *image.RGBA) error {
	if v == nil || len(v.Frames) == 0 {
		return fmt.Errorf("assets: empty video stream")
	}
	if idx < 0 {
		idx = 0
	}
	if idx >= len(v.Frames) {
		idx = len(v.Frames) - 1
	}
	img, err := jpeg.Decode(bytes.NewReader(v.Frames[idx]))
	if err != nil {
		return err
	}
	draw.Draw(dst, dst.Bounds(), img, img.Bounds().Min, draw.Src)
	return nil
}
