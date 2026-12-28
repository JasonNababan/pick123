package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
	"math"
	"sort"
)

// Stat is what the app measures for one photo.
type Stat struct {
	I      int      `json:"i"`
	OK     bool     `json:"ok"`
	Light  float64  `json:"light"`  // average brightness, 0-255
	Shadow float64  `json:"shadow"` // % of pure black pixels
	Burnt  float64  `json:"burnt"`  // % of pure white pixels
	Warm   float64  `json:"warm"`   // -100 blue ... +100 orange
	Focus  float64  `json:"focus"`  // detail in the sharpest parts
	Color  string   `json:"color"`  // average colour
	Hist   [3][]int `json:"hist"`   // R, G, B histogram, 0-100
	Alike  float64  `json:"alike"`  // difference to the photo before (small = look-alike)
	sig    []float64
	thumb  []byte
}

const (
	workSize  = 1600
	thumbSize = 240
	histBins  = 48
)

// small is a reduced copy of the photo, stored as separate Y, Cb and Cr planes.
type small struct {
	w, h      int
	y, cb, cr []uint8
}

func shrink(img image.Image) small {
	b := img.Bounds()
	f := (max(b.Dx(), b.Dy()) + workSize - 1) / workSize
	if f < 1 {
		f = 1
	}
	w, h := b.Dx()/f, b.Dy()/f
	s := small{w, h, make([]uint8, w*h), make([]uint8, w*h), make([]uint8, w*h)}
	if src, ok := img.(*image.YCbCr); ok {
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				sum := 0
				x0 := b.Min.X + x*f
				for dy := 0; dy < f; dy++ {
					o := src.YOffset(x0, b.Min.Y+y*f+dy)
					for _, v := range src.Y[o : o+f] {
						sum += int(v)
					}
				}
				c := src.COffset(x0+f/2, b.Min.Y+y*f+f/2)
				i := y*w + x
				s.y[i], s.cb[i], s.cr[i] = uint8(sum/(f*f)), src.Cb[c], src.Cr[c]
			}
		}
		return s
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sum, i := 0, y*w+x
			for dy := 0; dy < f; dy++ {
				for dx := 0; dx < f; dx++ {
					c := color.YCbCrModel.Convert(img.At(b.Min.X+x*f+dx, b.Min.Y+y*f+dy)).(color.YCbCr)
					sum += int(c.Y)
					s.cb[i], s.cr[i] = c.Cb, c.Cr
				}
			}
			s.y[i] = uint8(sum / (f * f))
		}
	}
	return s
}

func analyze(data []byte) (Stat, error) {
	var st Stat
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return st, err
	}
	s := shrink(img)
	if s.w < 16 || s.h < 16 {
		return st, image.ErrFormat
	}
	st.OK = true
	var hist [3][histBins]int
	var sumR, sumG, sumB, sumY, warm, warmN float64
	black, white := 0, 0
	for i, y := range s.y {
		r, g, b := color.YCbCrToRGB(y, s.cb[i], s.cr[i])
		hist[0][int(r)*histBins/256]++
		hist[1][int(g)*histBins/256]++
		hist[2][int(b)*histBins/256]++
		fr, fg, fb := float64(r), float64(g), float64(b)
		sumR, sumG, sumB, sumY = sumR+fr, sumG+fg, sumB+fb, sumY+float64(y)
		if y < 8 {
			black++
		}
		if y > 250 {
			white++
		}
		if y > 25 && y < 245 { // very dark and burnt pixels carry no useful colour
			warm += (fr - fb) / (fr + fb + 1)
			warmN++
		}
	}
	n := float64(len(s.y))
	st.Light = round(sumY / n)
	st.Shadow = round(float64(black) * 100 / n)
	st.Burnt = round(float64(white) * 100 / n)
	if warmN > 0 {
		st.Warm = round(100 * warm / warmN)
	}
	st.Color = hex(sumR/n, sumG/n, sumB/n)
	for c := range hist {
		top := 1
		for _, v := range hist[c][1 : histBins-1] {
			top = max(top, v)
		}
		for _, v := range hist[c] {
			st.Hist[c] = append(st.Hist[c], min(100, v*100/top))
		}
	}
	st.Focus = round(focus(s))
	st.sig = signature(s)
	st.thumb, err = makeThumb(s, orientation(data))
	return st, err
}

func round(v float64) float64 { return math.Round(v*10) / 10 }

func hex(r, g, b float64) string {
	const d = "0123456789abcdef"
	out := []byte{'#'}
	for _, v := range []float64{r, g, b} {
		out = append(out, d[int(v)>>4], d[int(v)&15])
	}
	return string(out)
}

// focus looks at the five most detailed tiles of an 8x8 grid, so a sharp face
// in front of a soft background still counts as sharp.
func focus(s small) float64 {
	w, h := s.w, s.h
	soft := make([]int, w*h) // light blur first, so noise does not count as detail
	for y := 1; y < h-1; y++ {
		for x := 1; x < w-1; x++ {
			i := y*w + x
			p := func(o int) int { return int(s.y[i+o]) }
			soft[i] = p(-w-1) + 2*p(-w) + p(-w+1) + 2*p(-1) + 4*p(0) + 2*p(1) + p(w-1) + 2*p(w) + p(w+1)
		}
	}
	tiles := make([]float64, 0, 64)
	for ty := 0; ty < 8; ty++ {
		for tx := 0; tx < 8; tx++ {
			var sum, sq, n float64
			for y := max(2, ty*h/8); y < min(h-2, (ty+1)*h/8); y++ {
				for x := max(2, tx*w/8); x < min(w-2, (tx+1)*w/8); x++ {
					i := y*w + x
					v := float64(soft[i-w]+soft[i+w]+soft[i-1]+soft[i+1]-4*soft[i]) / 16
					sum, sq, n = sum+v, sq+v*v, n+1
				}
			}
			if n > 0 {
				tiles = append(tiles, sq/n-(sum/n)*(sum/n))
			}
		}
	}
	sort.Float64s(tiles)
	top, sum := tiles[max(0, len(tiles)-5):], 0.0
	for _, v := range top {
		sum += v
	}
	return sum / float64(len(top))
}

// signature is a tiny normalised grey copy used to spot look-alikes.
func signature(s small) []float64 {
	const sw, sh = 32, 24
	sig := make([]float64, sw*sh)
	for y := 0; y < sh; y++ {
		for x := 0; x < sw; x++ {
			sum, n := 0, 0
			for yy := y * s.h / sh; yy < (y+1)*s.h/sh; yy += 2 {
				for xx := x * s.w / sw; xx < (x+1)*s.w/sw; xx += 2 {
					sum += int(s.y[yy*s.w+xx])
					n++
				}
			}
			sig[y*sw+x] = float64(sum) / float64(max(n, 1))
		}
	}
	var mean, dev float64
	for _, v := range sig {
		mean += v / float64(len(sig))
	}
	for _, v := range sig {
		dev += (v - mean) * (v - mean) / float64(len(sig))
	}
	dev = math.Sqrt(dev) + 1
	for i := range sig {
		sig[i] = (sig[i] - mean) / dev
	}
	return sig
}

func difference(a, b []float64) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 9
	}
	sum := 0.0
	for i := range a {
		sum += math.Abs(a[i] - b[i])
	}
	return math.Round(sum/float64(len(a))*100) / 100
}

func makeThumb(s small, orient int) ([]byte, error) {
	k := float64(max(s.w, s.h)) / thumbSize
	if k < 1 {
		k = 1
	}
	w, h := max(1, int(float64(s.w)/k)), max(1, int(float64(s.h)/k))
	tw, th := w, h
	if orient >= 5 {
		tw, th = h, w
	}
	out := image.NewRGBA(image.Rect(0, 0, tw, th))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			x0, x1 := int(float64(x)*k), min(s.w, int(float64(x+1)*k)+1)
			y0, y1 := int(float64(y)*k), min(s.h, int(float64(y+1)*k)+1)
			var sy, su, sv, n int
			for yy := y0; yy < y1; yy++ {
				for xx := x0; xx < x1; xx++ {
					i := yy*s.w + xx
					sy, su, sv, n = sy+int(s.y[i]), su+int(s.cb[i]), sv+int(s.cr[i]), n+1
				}
			}
			r, g, b := color.YCbCrToRGB(uint8(sy/n), uint8(su/n), uint8(sv/n))
			dx, dy := turn(x, y, w, h, orient)
			out.SetRGBA(dx, dy, color.RGBA{r, g, b, 255})
		}
	}
	var buf bytes.Buffer
	err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: 78})
	return buf.Bytes(), err
}

// turn maps a stored pixel to its upright place for an EXIF orientation.
func turn(x, y, w, h, o int) (int, int) {
	switch o {
	case 2:
		return w - 1 - x, y
	case 3:
		return w - 1 - x, h - 1 - y
	case 4:
		return x, h - 1 - y
	case 5:
		return y, x
	case 6:
		return h - 1 - y, x
	case 7:
		return h - 1 - y, w - 1 - x
	case 8:
		return y, w - 1 - x
	}
	return x, y
}

// orientation reads the EXIF orientation of a JPEG (1 when there is none).
func orientation(d []byte) int {
	for p := 2; p+4 < len(d) && d[0] == 0xFF && d[1] == 0xD8 && d[p] == 0xFF; {
		size := int(d[p+2])<<8 | int(d[p+3])
		if d[p+1] == 0xDA || size < 2 || p+2+size > len(d) {
			break
		}
		seg := d[p+4 : p+2+size]
		if d[p+1] == 0xE1 && len(seg) > 14 && string(seg[:6]) == "Exif\x00\x00" {
			t := seg[6:]
			var bo binary.ByteOrder = binary.BigEndian
			if t[0] == 'I' {
				bo = binary.LittleEndian
			}
			at := int(bo.Uint32(t[4:]))
			if at < 8 || at+2 > len(t) {
				return 1
			}
			for k, n := 0, int(bo.Uint16(t[at:])); k < n; k++ {
				e := at + 2 + k*12
				if e+12 > len(t) {
					break
				}
				if bo.Uint16(t[e:]) == 0x0112 {
					if v := int(bo.Uint16(t[e+8:])); v >= 1 && v <= 8 {
						return v
					}
				}
			}
			return 1
		}
		p += 2 + size
	}
	return 1
}
