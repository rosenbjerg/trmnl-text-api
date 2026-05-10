package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

type Response struct {
	Source string `json:"source"`
	File   string `json:"file"`
	Text   string `json:"text"`
}

func main() {
	dir := flag.String("dir", "./texts", "path to the directory containing text folders")
	port := flag.String("port", "8080", "port to listen on")
	flag.Parse()

	absDir, err := filepath.Abs(*dir)
	if err != nil {
		log.Fatalf("invalid directory path: %v", err)
	}

	if _, err := os.Stat(absDir); err != nil {
		log.Fatalf("directory does not exist: %s", absDir)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		// index: list all available endpoints
		if r.URL.Path == "/" {
			folders := discoverFolders(absDir)
			json.NewEncoder(w).Encode(map[string]any{
				"endpoints": folders,
			})
			return
		}

		slug := strings.TrimPrefix(r.URL.Path, "/")

		// find the folder whose slug matches the request
		folderName, folderPath, ok := findFolderBySlug(absDir, slug)
		if !ok {
			http.NotFound(w, r)
			return
		}

		files, err := collectTextFiles(folderPath)
		if err != nil || len(files) == 0 {
			http.Error(w, "no texts available", http.StatusNotFound)
			return
		}

		file := files[rand.Intn(len(files))]
		content, err := os.ReadFile(file)
		if err != nil {
			http.Error(w, "failed to read file", http.StatusInternalServerError)
			return
		}

		json.NewEncoder(w).Encode(Response{
			Source: folderName,
			File:   strings.TrimSuffix(filepath.Base(file), filepath.Ext(file)),
			Text:   strings.TrimSpace(string(content)),
		})
	})

	addr := fmt.Sprintf(":%s", *port)
	log.Printf("listening on %s — serving texts from %s", addr, absDir)
	log.Fatal(http.ListenAndServe(addr, mux))
}

// discoverFolders returns a slug list of all current subdirectories with .txt files.
func discoverFolders(root string) []string {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}

	var slugs []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		files, _ := collectTextFiles(filepath.Join(root, e.Name()))
		if len(files) > 0 {
			slugs = append(slugs, slugify(e.Name()))
		}
	}
	return slugs
}

// findFolderBySlug scans the root directory for a folder whose slugified name matches.
func findFolderBySlug(root, slug string) (name string, path string, ok bool) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return "", "", false
	}

	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if slugify(e.Name()) == slug {
			return e.Name(), filepath.Join(root, e.Name()), true
		}
	}
	return "", "", false
}

func collectTextFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var files []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if strings.ToLower(filepath.Ext(e.Name())) == ".txt" {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	return files, nil
}

func slugify(s string) string {
	s = norm.NFKD.String(s)

	var b strings.Builder
	for _, r := range s {
		if r <= unicode.MaxASCII {
			b.WriteRune(r)
		}
	}
	s = b.String()

	s = strings.ToLower(s)
	s = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			return r
		}
		return '-'
	}, s)

	for strings.Contains(s, "--") {
		s = strings.ReplaceAll(s, "--", "-")
	}
	return strings.Trim(s, "-")
}
