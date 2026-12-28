package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

const progressFile = ".pick123.json"

var (
	photoExt = []string{".jpg", ".jpeg", ".png"}
	// These travel together with the photo of the same name.
	sideExt = []string{".arw", ".cr2", ".cr3", ".nef", ".raf", ".dng", ".orf", ".rw2", ".pef", ".srw", ".xmp"}
	// Files people may expect to see but the app cannot open.
	otherExt = []string{".heic", ".heif", ".webp", ".tif", ".tiff", ".avif"}
	folders  = map[string]string{"1": "Good", "2": "Maybe", "3": "Bad"}
)

// Session is one opened photo folder.
type Session struct {
	ID      int
	Dir     string
	Files   []string
	Skipped int

	mu    sync.RWMutex // guards everything below
	tags  map[string]string
	stats []*Stat
	done  int
	moves [][2]string // from, to

	files sync.RWMutex // readers hold it while a photo is being read, moving takes it alone
	stop  chan struct{}
	once  sync.Once
}

func openSession(id int, path string) (*Session, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, errors.New("This folder could not be opened.")
	}
	if !info.IsDir() { // a photo was dropped: open the folder it is in
		path = filepath.Dir(path)
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, errors.New("This folder could not be opened.")
	}
	s := &Session{ID: id, Dir: path, tags: map[string]string{}, stop: make(chan struct{})}
	for _, e := range entries {
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if slices.Contains(photoExt, ext) {
			s.Files = append(s.Files, e.Name())
		} else if slices.Contains(otherExt, ext) {
			s.Skipped++
		}
	}
	if len(s.Files) == 0 {
		return nil, errors.New("No JPG or PNG photos in this folder.")
	}
	sort.Slice(s.Files, func(a, b int) bool { return strings.ToLower(s.Files[a]) < strings.ToLower(s.Files[b]) })
	s.stats = make([]*Stat, len(s.Files))
	if raw, err := os.ReadFile(filepath.Join(path, progressFile)); err == nil {
		saved := map[string]string{}
		if json.Unmarshal(raw, &saved) == nil {
			s.setTags(saved)
		}
	}
	return s, nil
}

func (s *Session) setTags(tags map[string]string) {
	clean := map[string]string{}
	for _, f := range s.Files {
		if _, ok := folders[tags[f]]; ok {
			clean[f] = tags[f]
		}
	}
	s.tags = clean
}

// Save keeps the marks in the photo folder, so sorting can continue later.
func (s *Session) Save(tags map[string]string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.setTags(tags)
	raw, _ := json.Marshal(s.tags)
	return os.WriteFile(filepath.Join(s.Dir, progressFile), raw, 0o644)
}

func (s *Session) read(i int) ([]byte, error) {
	s.files.RLock()
	defer s.files.RUnlock()
	return os.ReadFile(filepath.Join(s.Dir, s.Files[i]))
}

func (s *Session) Close() { s.once.Do(func() { close(s.stop) }) }

// Measure looks at every photo in the background.
func (s *Session) Measure() {
	jobs := make(chan int)
	for range min(4, max(1, runtime.NumCPU()-1)) {
		go func() {
			for i := range jobs {
				st := Stat{}
				if raw, err := s.read(i); err == nil {
					st, _ = analyze(raw)
				}
				st.I, st.Alike = i, 9
				s.mu.Lock()
				s.stats[i] = &st
				s.done++
				s.mu.Unlock()
			}
		}()
	}
	defer close(jobs)
	for i := range s.Files {
		select {
		case jobs <- i:
		case <-s.stop:
			return
		}
	}
}

// Stats returns the finished measurements from the wanted list of photos.
func (s *Session) Stats(have map[int]bool) (out []Stat, done int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for i, st := range s.stats {
		// wait for the photo before it, so look-alikes can be compared
		if st == nil || have[i] || (i > 0 && s.stats[i-1] == nil) {
			continue
		}
		c := *st
		if i > 0 {
			c.Alike = difference(s.stats[i-1].sig, st.sig)
		}
		out = append(out, c)
	}
	return out, s.done
}

func (s *Session) thumb(i int) []byte {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.stats[i] == nil {
		return nil
	}
	return s.stats[i].thumb
}

// Result is what the finish screen shows.
type Result struct {
	Good   int      `json:"good"`
	Maybe  int      `json:"maybe"`
	Bad    int      `json:"bad"`
	Errors []string `json:"errors"`
}

// Finish moves every marked photo into Good, Maybe or Bad. Nothing is deleted.
func (s *Session) Finish() Result {
	s.Close()
	s.files.Lock()
	defer s.files.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()

	side := map[string][]string{}
	if entries, err := os.ReadDir(s.Dir); err == nil {
		for _, e := range entries {
			ext := filepath.Ext(e.Name())
			if !e.IsDir() && slices.Contains(sideExt, strings.ToLower(ext)) {
				key := strings.ToLower(strings.TrimSuffix(e.Name(), ext))
				side[key] = append(side[key], e.Name())
			}
		}
	}
	res, count := Result{Errors: []string{}}, map[string]int{}
	for _, f := range s.Files {
		tag := s.tags[f]
		if tag == "" {
			continue
		}
		dir := filepath.Join(s.Dir, folders[tag])
		if err := os.MkdirAll(dir, 0o755); err != nil {
			res.Errors = append(res.Errors, f+": "+err.Error())
			continue
		}
		if err := s.move(f, dir); err != nil {
			res.Errors = append(res.Errors, f+": "+err.Error())
			continue
		}
		count[tag]++
		delete(s.tags, f)
		key := strings.ToLower(strings.TrimSuffix(f, filepath.Ext(f)))
		for _, extra := range side[key] {
			if err := s.move(extra, dir); err != nil {
				res.Errors = append(res.Errors, extra+": "+err.Error())
			}
		}
		delete(side, key)
	}
	if len(res.Errors) == 0 {
		os.Remove(filepath.Join(s.Dir, progressFile))
	}
	res.Good, res.Maybe, res.Bad = count["1"], count["2"], count["3"]
	return res
}

func (s *Session) move(name, dir string) error {
	from, to := filepath.Join(s.Dir, name), freePath(dir, name)
	if err := rename(from, to); err != nil {
		return err
	}
	s.moves = append(s.moves, [2]string{from, to})
	return nil
}

// Undo puts every moved photo back.
func (s *Session) Undo() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	errs := []string{}
	var left [][2]string
	for _, m := range s.moves {
		if _, err := os.Lstat(m[0]); err == nil {
			errs = append(errs, filepath.Base(m[0])+": a file with this name is already there")
			left = append(left, m)
		} else if err := rename(m[1], m[0]); err != nil {
			errs = append(errs, filepath.Base(m[0])+": "+err.Error())
			left = append(left, m)
		}
	}
	s.moves = left
	for _, d := range folders {
		os.Remove(filepath.Join(s.Dir, d)) // only works when the folder is empty
	}
	return errs
}

// rename tries again for a moment, because virus scanners and previews can hold a file.
func rename(from, to string) (err error) {
	for range 5 {
		if err = os.Rename(from, to); err == nil || errors.Is(err, os.ErrNotExist) {
			return err
		}
		time.Sleep(120 * time.Millisecond)
	}
	return err
}

// freePath never returns a name that exists, so no photo is overwritten.
func freePath(dir, name string) string {
	ext := filepath.Ext(name)
	path := filepath.Join(dir, name)
	for n := 2; ; n++ {
		if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
			return path
		}
		path = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", strings.TrimSuffix(name, ext), n, ext))
	}
}
