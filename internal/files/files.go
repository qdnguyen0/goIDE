package files

import (
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Manager struct {
	root string
}

type FileEntry struct {
	Name  string      `json:"name"`
	Path  string      `json:"path"`
	IsDir bool        `json:"isDir"`
	Children []*FileEntry `json:"children,omitempty"`
}

func NewManager(root string) *Manager {
	return &Manager{root: root}
}

// HandleList returns the full file tree as JSON.
func (m *Manager) HandleList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	tree, err := m.buildTree(m.root, "")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tree)
}

func (m *Manager) buildTree(absPath, relPath string) ([]*FileEntry, error) {
	entries, err := os.ReadDir(absPath)
	if err != nil {
		return nil, err
	}
	var result []*FileEntry
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		rel := filepath.Join(relPath, name)
		entry := &FileEntry{Name: name, Path: rel, IsDir: e.IsDir()}
		if e.IsDir() {
			children, err := m.buildTree(filepath.Join(absPath, name), rel)
			if err != nil {
				return nil, err
			}
			entry.Children = children
		}
		result = append(result, entry)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].IsDir != result[j].IsDir {
			return result[i].IsDir
		}
		return result[i].Name < result[j].Name
	})
	return result, nil
}

// HandleRead returns file contents.
func (m *Manager) HandleRead(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	path := r.URL.Query().Get("path")
	if path == "" {
		http.Error(w, "path required", http.StatusBadRequest)
		return
	}
	fullPath := m.safePath(path)
	if fullPath == "" {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	data, err := os.ReadFile(fullPath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write(data)
}

// HandleWrite creates or overwrites a file.
func (m *Manager) HandleWrite(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	fullPath := m.safePath(req.Path)
	if fullPath == "" {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	os.MkdirAll(filepath.Dir(fullPath), 0o755)
	if err := os.WriteFile(fullPath, []byte(req.Content), 0o644); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// HandleDelete removes a file or directory.
func (m *Manager) HandleDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	fullPath := m.safePath(req.Path)
	if fullPath == "" {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	if err := os.RemoveAll(fullPath); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// HandleMkdir creates a directory.
func (m *Manager) HandleMkdir(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	fullPath := m.safePath(req.Path)
	if fullPath == "" {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	if err := os.MkdirAll(fullPath, 0o755); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// HandleRename moves/renames a file or directory.
func (m *Manager) HandleRename(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		OldPath string `json:"oldPath"`
		NewPath string `json:"newPath"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	oldFull := m.safePath(req.OldPath)
	newFull := m.safePath(req.NewPath)
	if oldFull == "" || newFull == "" {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	os.MkdirAll(filepath.Dir(newFull), 0o755)
	if err := os.Rename(oldFull, newFull); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// HandleUpload processes multipart file uploads with directory structure preservation.
func (m *Manager) HandleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// 50 MB max
	r.ParseMultipartForm(50 << 20)

	targetDir := r.FormValue("dir")
	if targetDir == "" {
		targetDir = ""
	}

	for _, headers := range r.MultipartForm.File {
		for _, header := range headers {
			if err := m.saveUploadedFile(header, targetDir); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}
	w.WriteHeader(http.StatusOK)
}

func (m *Manager) saveUploadedFile(header *multipart.FileHeader, targetDir string) error {
	// The filename may include relative path for folder uploads (webkitRelativePath)
	relPath := header.Filename
	fullPath := m.safePath(filepath.Join(targetDir, relPath))
	if fullPath == "" {
		return nil
	}

	os.MkdirAll(filepath.Dir(fullPath), 0o755)

	src, err := header.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.Create(fullPath)
	if err != nil {
		return err
	}
	defer dst.Close()

	_, err = io.Copy(dst, src)
	return err
}

// safePath resolves a relative path within the workspace root, preventing traversal attacks.
func (m *Manager) safePath(relPath string) string {
	cleaned := filepath.Clean("/" + relPath)
	full := filepath.Join(m.root, cleaned)
	if !strings.HasPrefix(full, m.root) {
		return ""
	}
	return full
}
