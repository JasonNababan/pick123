package main

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
)

func photo(t *testing.T, level uint8) []byte {
	img := image.NewRGBA(image.Rect(0, 0, 640, 400))
	for y := range 400 {
		for x := range 640 {
			v := level
			if (x/4+y/4)%2 == 0 {
				v += 40
			}
			img.Set(x, y, color.RGBA{v, v, v, 255})
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func write(t *testing.T, data []byte, path ...string) {
	p := filepath.Join(path...)
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func exists(path ...string) bool {
	_, err := os.Stat(filepath.Join(path...))
	return err == nil
}

func TestFinishAndUndo(t *testing.T) {
	d := t.TempDir()
	for _, f := range []string{"a.JPG", "b.jpg", "c.jpg", "d.png"} {
		write(t, photo(t, 100), d, f)
	}
	write(t, []byte("raw"), d, "a.ARW")
	write(t, []byte("keep me"), d, "Good", "a.JPG")
	s, err := openSession(1, d)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Save(map[string]string{"a.JPG": "1", "b.jpg": "2", "c.jpg": "3", "../evil.jpg": "3", "d.png": "9"}); err != nil {
		t.Fatal(err)
	}
	again, _ := openSession(2, d)
	if len(again.tags) != 3 {
		t.Fatalf("marks not kept: %v", again.tags)
	}
	r := s.Finish()
	if r.Good != 1 || r.Maybe != 1 || r.Bad != 1 || len(r.Errors) != 0 {
		t.Fatalf("%+v", r)
	}
	old, _ := os.ReadFile(filepath.Join(d, "Good", "a.JPG"))
	if string(old) != "keep me" || !exists(d, "Good", "a (2).JPG") || !exists(d, "Good", "a.ARW") ||
		!exists(d, "Maybe", "b.jpg") || !exists(d, "Bad", "c.jpg") || !exists(d, "d.png") || exists(d, progressFile) {
		t.Fatal("photos are not where they should be")
	}
	if e := s.Undo(); len(e) != 0 {
		t.Fatal(e)
	}
	for _, f := range []string{"a.JPG", "a.ARW", "b.jpg", "c.jpg", "d.png", "Good/a.JPG"} {
		if !exists(d, f) {
			t.Fatal("not back:", f)
		}
	}
	if exists(d, "Maybe") || exists(d, "Bad") {
		t.Fatal("empty folders left behind")
	}
}

func TestAnalyze(t *testing.T) {
	dark, err := analyze(photo(t, 0))
	if err != nil {
		t.Fatal(err)
	}
	light, _ := analyze(photo(t, 200))
	if dark.Light > 40 || light.Light < 200 || light.Focus < 100 || len(light.thumb) == 0 {
		t.Fatalf("dark %v light %v focus %v", dark.Light, light.Light, light.Focus)
	}
	if _, err := analyze([]byte("not a photo")); err == nil {
		t.Fatal("broken file accepted")
	}
}
