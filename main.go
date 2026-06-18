// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Immerle http content provider backed by yt-dlp.
// ponytail: shells out to yt-dlp/ffmpeg instead of reimplementing YouTube; the
// whole catalog logic is three exec calls.
package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

// Track is the shape Immerle expects back.
type Track struct {
	ProviderTrackID string `json:"providerTrackId"`
	Title           string `json:"title,omitempty"`
	Artist          string `json:"artist,omitempty"`
	Duration        int    `json:"duration,omitempty"`
	CoverImageURL   string `json:"coverImageUrl,omitempty"`
	Suffix          string `json:"suffix"`
}

// ytJSON is the subset of yt-dlp --dump-json we care about.
type ytJSON struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	Uploader  string  `json:"uploader"`
	Channel   string  `json:"channel"`
	Duration  float64 `json:"duration"`
	Thumbnail string  `json:"thumbnail"`
}

func (y ytJSON) track() Track {
	artist := y.Uploader
	if artist == "" {
		artist = y.Channel
	}
	return Track{
		ProviderTrackID: y.ID,
		Title:           y.Title,
		Artist:          artist,
		Duration:        int(y.Duration),
		CoverImageURL:   y.Thumbnail,
		Suffix:          "mp3",
	}
}

func ytURL(id string) string { return "https://www.youtube.com/watch?v=" + id }

func main() {
	auth := os.Getenv("AUTH_TOKEN") // optional bearer; empty = no auth
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	r := chi.NewRouter()
	if auth != "" {
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if req.Header.Get("Authorization") != "Bearer "+auth {
					http.Error(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				next.ServeHTTP(w, req)
			})
		})
	}

	r.Get("/search", handleSearch)
	r.Get("/resolve", handleResolve)
	r.Get("/download", handleDownload)

	// Opt out of the optional browsing capabilities.
	for _, p := range []string{"/artists", "/artist/albums", "/artist/tracks", "/album/tracks", "/artist/image"} {
		r.Get(p, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) })
	}

	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}

func handleSearch(w http.ResponseWriter, req *http.Request) {
	q := req.URL.Query().Get("q")
	if q == "" {
		writeJSON(w, map[string]any{"results": []Track{}})
		return
	}
	limit := 20
	if n, err := strconv.Atoi(req.URL.Query().Get("limit")); err == nil && n > 0 {
		limit = n
	}

	out, err := runYTDLP(req.Context(), "--flat-playlist", "--dump-json",
		"ytsearch"+strconv.Itoa(limit)+":"+q)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	tracks := []Track{}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		var y ytJSON
		if json.Unmarshal([]byte(line), &y) == nil && y.ID != "" {
			tracks = append(tracks, y.track())
		}
	}
	writeJSON(w, map[string]any{"results": tracks})
}

func handleResolve(w http.ResponseWriter, req *http.Request) {
	id := req.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}
	out, err := runYTDLP(req.Context(), "--dump-json", ytURL(id))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	var y ytJSON
	if err := json.Unmarshal(out, &y); err != nil || y.ID == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	writeJSON(w, map[string]any{"result": y.track()})
}

func handleDownload(w http.ResponseWriter, req *http.Request) {
	id := req.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}
	// Stream bestaudio transcoded to mp3 straight to the response.
	cmd := exec.CommandContext(req.Context(), "yt-dlp",
		"-f", "bestaudio", "-x", "--audio-format", "mp3", "-o", "-", ytURL(id))
	cmd.Stdout = w
	cmd.Stderr = os.Stderr
	w.Header().Set("Content-Type", "audio/mpeg")
	if err := cmd.Run(); err != nil {
		log.Printf("download %s: %v", id, err)
	}
}

func runYTDLP(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "yt-dlp", args...)
	cmd.Stderr = os.Stderr
	return cmd.Output()
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
