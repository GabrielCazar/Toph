package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type Note struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	UpdatedAt time.Time `json:"updatedAt"`
}

var vault string
var vaultMu sync.RWMutex

func workspacePath() string {
	vaultMu.RLock()
	defer vaultMu.RUnlock()
	return vault
}

func setWorkspace(dir string) error {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("workspace path is not a directory")
	}
	if err := syncWorkspaceIndex(abs); err != nil {
		return fmt.Errorf("cannot create workspace index: %w", err)
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	configDir = filepath.Join(configDir, "notas")
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return err
	}
	configPath := filepath.Join(configDir, "workspace.json")
	tmpPath := configPath + ".tmp"
	data, _ := json.Marshal(map[string]string{"path": abs})
	if err := os.WriteFile(tmpPath, data, 0600); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, configPath); err != nil {
		return err
	}
	vaultMu.Lock()
	vault = abs
	vaultMu.Unlock()
	return nil
}

func writeTree(root, rel, prefix string, lines *[]string) error {
	entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return err
	}
	visible := entries[:0]
	for _, entry := range entries {
		if rel == "" && (entry.Name() == "index.main" || entry.Name() == ".index.main.tmp") {
			continue
		}
		visible = append(visible, entry)
	}
	for i, entry := range visible {
		last := i == len(visible)-1
		branch, nextPrefix := "├── ", prefix+"│   "
		if last {
			branch, nextPrefix = "└── ", prefix+"    "
		}
		name := entry.Name()
		if entry.IsDir() {
			name += "/"
		}
		*lines = append(*lines, prefix+branch+name)
		if entry.IsDir() {
			child := name[:len(name)-1]
			childRel := child
			if rel != "" {
				childRel = rel + "/" + child
			}
			if err := writeTree(root, childRel, nextPrefix, lines); err != nil {
				return err
			}
		}
	}
	return nil
}

func syncWorkspaceIndex(root string) error {
	lines := []string{"# Notas workspace map (gerado automaticamente)", filepath.Base(root) + "/"}
	if err := writeTree(root, "", "", &lines); err != nil {
		return err
	}
	data := []byte(strings.Join(lines, "\n") + "\n")
	indexPath := filepath.Join(root, "index.main")
	if existing, err := os.ReadFile(indexPath); err == nil && string(existing) == string(data) {
		return nil
	}
	tmpPath := filepath.Join(root, ".index.main.tmp")
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmpPath, indexPath)
}

func watchWorkspace() {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		if root := workspacePath(); root != "" {
			if err := syncWorkspaceIndex(root); err != nil {
				log.Printf("Unable to refresh workspace index: %v", err)
			}
		}
	}
}

func loadWorkspace() {
	if configured := os.Getenv("NOTAS_VAULT"); configured != "" {
		if err := setWorkspace(configured); err != nil {
			log.Printf("Ignoring NOTAS_VAULT: %v", err)
		}
		return
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		return
	}
	data, err := os.ReadFile(filepath.Join(configDir, "notas", "workspace.json"))
	if err != nil {
		return
	}
	var config struct {
		Path string `json:"path"`
	}
	if json.Unmarshal(data, &config) == nil && config.Path != "" {
		if err := setWorkspace(config.Path); err != nil {
			log.Printf("Saved workspace is unavailable: %v", err)
		}
	}
}

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func safeID(s string) string {
	s = strings.TrimSuffix(s, ".md")
	return safeRelative(s)
}

func safeRelative(s string) string {
	clean := path.Clean(s)
	if clean == "." || strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "/") {
		return ""
	}
	return clean
}
func collect(dir, rel string, notes *[]Note) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		p := filepath.Join(dir, e.Name())
		id := path.Join(rel, e.Name())
		if e.IsDir() {
			collect(p, id, notes)
			continue
		}
		if !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		info, _ := e.Info()
		*notes = append(*notes, Note{ID: strings.TrimSuffix(id, ".md"), Title: strings.TrimSuffix(e.Name(), ".md"), Content: string(b), UpdatedAt: info.ModTime()})
	}
}
func folders(w http.ResponseWriter, r *http.Request) {
	root := workspacePath()
	if root == "" {
		http.Error(w, "choose a workspace first", http.StatusConflict)
		return
	}
	out := []string{}
	filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
		if e == nil && d.IsDir() && p != root {
			rel, _ := filepath.Rel(root, p)
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	json.NewEncoder(w).Encode(out)
}
func list(w http.ResponseWriter, r *http.Request) {
	root := workspacePath()
	if root == "" {
		http.Error(w, "choose a workspace first", http.StatusConflict)
		return
	}
	notes := []Note{}
	collect(root, "", &notes)
	sort.Slice(notes, func(i, j int) bool { return notes[i].UpdatedAt.After(notes[j].UpdatedAt) })
	json.NewEncoder(w).Encode(notes)
}
func note(w http.ResponseWriter, r *http.Request) {
	root := workspacePath()
	if root == "" {
		http.Error(w, "choose a workspace first", http.StatusConflict)
		return
	}
	raw, _ := url.PathUnescape(strings.TrimPrefix(r.URL.EscapedPath(), "/api/notes/"))
	id := safeID(raw)
	if id == "" {
		http.Error(w, "invalid note id", 400)
		return
	}
	notePath := filepath.Join(root, filepath.FromSlash(id)+".md")
	switch r.Method {
	case http.MethodGet:
		b, e := os.ReadFile(notePath)
		if e != nil {
			http.Error(w, "note not found", 404)
			return
		}
		info, _ := os.Stat(notePath)
		json.NewEncoder(w).Encode(Note{ID: id, Title: id, Content: string(b), UpdatedAt: info.ModTime()})
	case http.MethodPut:
		if err := os.MkdirAll(filepath.Dir(notePath), 0755); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		var n Note
		if json.NewDecoder(r.Body).Decode(&n) != nil {
			http.Error(w, "invalid JSON", 400)
			return
		}
		if err := os.WriteFile(notePath, []byte(n.Content), 0644); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		if err := syncWorkspaceIndex(root); err != nil {
			log.Printf("Unable to refresh workspace index: %v", err)
		}
		note(w, &http.Request{Method: http.MethodGet, URL: r.URL})
	default:
		w.Header().Set("Allow", "GET, PUT")
		http.Error(w, "method not allowed", 405)
	}
}

type itemOperation struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Kind        string `json:"kind"`
}

func itemPath(root, id, kind string) (string, error) {
	clean := safeRelative(id)
	if clean == "" || (kind != "note" && kind != "folder") {
		return "", fmt.Errorf("invalid workspace item")
	}
	if kind == "note" {
		clean += ".md"
	}
	return filepath.Join(root, filepath.FromSlash(clean)), nil
}

func copyPath(source, destination string) error {
	info, err := os.Lstat(source)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("symbolic links cannot be copied")
	}
	if info.IsDir() {
		if err := os.Mkdir(destination, info.Mode().Perm()); err != nil {
			return err
		}
		entries, err := os.ReadDir(source)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if err := copyPath(filepath.Join(source, entry.Name()), filepath.Join(destination, entry.Name())); err != nil {
				return err
			}
		}
		return nil
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("only regular files and folders can be copied")
	}
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

func operateItem(w http.ResponseWriter, r *http.Request, operation string) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	root := workspacePath()
	if root == "" {
		http.Error(w, "choose a workspace first", http.StatusConflict)
		return
	}
	var request itemOperation
	if json.NewDecoder(r.Body).Decode(&request) != nil {
		http.Error(w, "invalid JSON", 400)
		return
	}
	sourceID, destinationID := safeRelative(request.Source), safeRelative(request.Destination)
	if sourceID == "" || destinationID == "" {
		http.Error(w, "invalid source or destination", 400)
		return
	}
	if request.Kind == "folder" && (destinationID == sourceID || strings.HasPrefix(destinationID, sourceID+"/")) {
		http.Error(w, "a folder cannot be moved or copied into itself", 400)
		return
	}
	source, err := itemPath(root, sourceID, request.Kind)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	destination, err := itemPath(root, destinationID, request.Kind)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	if source == destination {
		http.Error(w, "source and destination are the same", 400)
		return
	}
	if _, err := os.Lstat(source); err != nil {
		http.Error(w, "source does not exist", 404)
		return
	}
	if _, err := os.Lstat(destination); err == nil {
		http.Error(w, "destination already exists", 409)
		return
	} else if !os.IsNotExist(err) {
		http.Error(w, err.Error(), 500)
		return
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0755); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if operation == "move" {
		err = os.Rename(source, destination)
	} else {
		err = copyPath(source, destination)
	}
	if err != nil {
		_ = os.RemoveAll(destination)
		http.Error(w, err.Error(), 500)
		return
	}
	if err := syncWorkspaceIndex(root); err != nil {
		log.Printf("Unable to refresh workspace index: %v", err)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"destination": destinationID})
}

func main() {
	loadWorkspace()
	go watchWorkspace()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/workspace", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", 405)
			return
		}
		root := workspacePath()
		if root == "" {
			json.NewEncoder(w).Encode(map[string]any{"selected": false})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"selected": true, "path": root, "name": filepath.Base(root)})
	})
	mux.HandleFunc("/api/workspace/select", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", 405)
			return
		}
		var selection struct {
			Path string `json:"path"`
		}
		if json.NewDecoder(r.Body).Decode(&selection) != nil || selection.Path == "" {
			http.Error(w, "provide a workspace directory", 400)
			return
		}
		if err := setWorkspace(selection.Path); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		root := workspacePath()
		json.NewEncoder(w).Encode(map[string]any{"selected": true, "path": root, "name": filepath.Base(root)})
	})
	mux.HandleFunc("/api/workspace/choose", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", 405)
			return
		}
		args := []string{"--file-selection", "--directory", "--title=Escolha a pasta do workspace"}
		if root := workspacePath(); root != "" {
			args = append(args, "--filename="+filepath.Clean(root)+string(os.PathSeparator))
		}
		output, err := exec.Command("zenity", args...).Output()
		if err != nil {
			json.NewEncoder(w).Encode(map[string]any{"cancelled": true})
			return
		}
		if err := setWorkspace(strings.TrimSpace(string(output))); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		root := workspacePath()
		json.NewEncoder(w).Encode(map[string]any{"selected": true, "path": root, "name": filepath.Base(root)})
	})
	mux.HandleFunc("/api/notes", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", 405)
			return
		}
		list(w, r)
	})
	mux.HandleFunc("/api/notes/", note)
	mux.HandleFunc("/api/items/copy", func(w http.ResponseWriter, r *http.Request) { operateItem(w, r, "copy") })
	mux.HandleFunc("/api/items/move", func(w http.ResponseWriter, r *http.Request) { operateItem(w, r, "move") })
	mux.HandleFunc("/api/folders", folders)
	mux.HandleFunc("/api/folders/", func(w http.ResponseWriter, r *http.Request) {
		root := workspacePath()
		if root == "" {
			http.Error(w, "choose a workspace first", http.StatusConflict)
			return
		}
		raw, _ := url.PathUnescape(strings.TrimPrefix(r.URL.EscapedPath(), "/api/folders/"))
		id := safeRelative(raw)
		if id == "" {
			http.Error(w, "invalid folder", 400)
			return
		}
		if r.Method != http.MethodPut {
			http.Error(w, "method not allowed", 405)
			return
		}
		if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(id)), 0755); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		if err := syncWorkspaceIndex(root); err != nil {
			log.Printf("Unable to refresh workspace index: %v", err)
		}
		w.WriteHeader(201)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) { fmt.Fprintln(w, `{"status":"ok"}`) })
	log.Printf("Notas API listening on 127.0.0.1:8080 (workspace %s)", workspacePath())
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", cors(mux)))
}
func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && origin != "http://localhost:5173" && origin != "http://127.0.0.1:5173" && origin != "tauri://localhost" && origin != "http://tauri.localhost" && origin != "https://tauri.localhost" {
			http.Error(w, "origin not allowed", http.StatusForbidden)
			return
		}
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
		if r.Method == "OPTIONS" {
			w.WriteHeader(204)
			return
		}
		next.ServeHTTP(w, r)
	})
}
