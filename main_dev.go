//go:build !windows

package main

import (
	"fmt"
	"io/fs"
	"net/http"
	"os"
)

// Development preview: go run . /path/to/photos, then open http://127.0.0.1:4123
func main() {
	api := &API{choose: func() string { return os.Getenv("PICK123_FOLDER") }, reveal: func(string) error { return nil }}
	if len(os.Args) > 1 {
		api.start = os.Args[1]
	}
	files, _ := fs.Sub(assets, "frontend")
	static := http.FileServerFS(files)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if f, err := fs.Stat(files, trim(r.URL.Path)); r.Method == http.MethodGet && err == nil && f != nil {
			static.ServeHTTP(w, r)
			return
		}
		api.ServeHTTP(w, r)
	})
	fmt.Println("http://127.0.0.1:4123")
	fmt.Println(http.ListenAndServe("127.0.0.1:4123", nil))
}

func trim(p string) string {
	if p == "/" {
		return "."
	}
	return p[1:]
}
