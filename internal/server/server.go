package server

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gorilla/websocket"
	"github.com/qdnguyen/goIDE/internal/files"
	"github.com/qdnguyen/goIDE/internal/lsp"
	"github.com/qdnguyen/goIDE/internal/runner"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Server struct {
	addr    string
	workDir string
}

func New(addr, workDir string) *Server {
	return &Server{addr: addr, workDir: workDir}
}

func (s *Server) Run() error {
	os.MkdirAll(s.workDir, 0o755)

	// Resolve to absolute path for LSP rootUri
	absWorkDir, err := filepath.Abs(s.workDir)
	if err != nil {
		absWorkDir = s.workDir
	}
	s.workDir = absWorkDir

	mux := http.NewServeMux()

	// Static frontend files — look relative to working directory first, then executable
	frontendDir := "frontend"
	if _, err := os.Stat(frontendDir); os.IsNotExist(err) {
		frontendDir = filepath.Join(getExeDir(), "frontend")
	}
	mux.Handle("/", http.FileServer(http.Dir(frontendDir)))

	// Workspace info for the frontend
	mux.HandleFunc("/api/workspace", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"rootUri": "file://" + s.workDir})
	})

	// REST API for file operations
	fm := files.NewManager(s.workDir)
	mux.HandleFunc("/api/files", fm.HandleList)
	mux.HandleFunc("/api/files/read", fm.HandleRead)
	mux.HandleFunc("/api/files/write", fm.HandleWrite)
	mux.HandleFunc("/api/files/delete", fm.HandleDelete)
	mux.HandleFunc("/api/files/mkdir", fm.HandleMkdir)
	mux.HandleFunc("/api/files/rename", fm.HandleRename)
	mux.HandleFunc("/api/upload", fm.HandleUpload)

	// WebSocket: LSP proxy to gopls
	mux.HandleFunc("/ws/lsp", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("lsp ws upgrade error: %v", err)
			return
		}
		defer conn.Close()

		proxy, err := lsp.NewProxy(s.workDir)
		if err != nil {
			log.Printf("failed to start gopls: %v", err)
			msg, _ := json.Marshal(map[string]string{"error": err.Error()})
			conn.WriteMessage(websocket.TextMessage, msg)
			return
		}
		defer proxy.Stop()

		proxy.Bridge(conn)
	})

	// WebSocket: code runner (go run)
	mux.HandleFunc("/ws/run", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("run ws upgrade error: %v", err)
			return
		}
		defer conn.Close()

		rn := runner.New(s.workDir)
		rn.Handle(conn)
	})

	log.Printf("Listening on %s", s.addr)
	return http.ListenAndServe(s.addr, mux)
}

func getExeDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}
