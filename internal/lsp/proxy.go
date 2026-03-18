package lsp

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os/exec"
	"strconv"
	"strings"
	"sync"

	"github.com/gorilla/websocket"
)

// Proxy manages a gopls subprocess and bridges it to a WebSocket connection.
type Proxy struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout io.ReadCloser
	mu     sync.Mutex
}

// NewProxy spawns gopls as a subprocess communicating via stdin/stdout.
func NewProxy(workDir string) (*Proxy, error) {
	cmd := exec.Command("gopls", "serve")
	cmd.Dir = workDir

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("stdin pipe: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		stdin.Close()
		return nil, fmt.Errorf("stdout pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		stdin.Close()
		stdout.Close()
		return nil, fmt.Errorf("start gopls: %w", err)
	}

	log.Printf("gopls started (pid %d)", cmd.Process.Pid)
	return &Proxy{cmd: cmd, stdin: stdin, stdout: stdout}, nil
}

// Stop terminates the gopls process.
func (p *Proxy) Stop() {
	p.stdin.Close()
	p.cmd.Process.Kill()
	p.cmd.Wait()
	log.Println("gopls stopped")
}

// Bridge connects the WebSocket to gopls stdin/stdout using LSP's
// Content-Length framed protocol (JSON-RPC 2.0 over stdio).
//
// Client → WS text message (raw JSON-RPC) → wrap with Content-Length header → gopls stdin
// gopls stdout → parse Content-Length header → extract JSON body → WS text message → Client
func (p *Proxy) Bridge(conn *websocket.Conn) {
	done := make(chan struct{})

	// goroutine: gopls stdout → WebSocket
	go func() {
		defer close(done)
		reader := bufio.NewReader(p.stdout)
		for {
			body, err := readLSPMessage(reader)
			if err != nil {
				if err != io.EOF {
					log.Printf("gopls read error: %v", err)
				}
				return
			}
			if err := conn.WriteMessage(websocket.TextMessage, body); err != nil {
				log.Printf("ws write error: %v", err)
				return
			}
		}
	}()

	// main goroutine: WebSocket → gopls stdin
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			log.Printf("ws read error: %v", err)
			break
		}
		if err := p.writeLSPMessage(msg); err != nil {
			log.Printf("gopls write error: %v", err)
			break
		}
	}

	<-done
}

// writeLSPMessage wraps a JSON body with Content-Length header and writes to gopls stdin.
func (p *Proxy) writeLSPMessage(body []byte) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	header := fmt.Sprintf("Content-Length: %d\r\n\r\n", len(body))
	if _, err := io.WriteString(p.stdin, header); err != nil {
		return err
	}
	_, err := p.stdin.Write(body)
	return err
}

// readLSPMessage reads one Content-Length framed LSP message from the reader.
func readLSPMessage(r *bufio.Reader) ([]byte, error) {
	contentLength := -1
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		line = strings.TrimSpace(line)
		if line == "" {
			break
		}
		if strings.HasPrefix(line, "Content-Length:") {
			val := strings.TrimSpace(strings.TrimPrefix(line, "Content-Length:"))
			contentLength, err = strconv.Atoi(val)
			if err != nil {
				return nil, fmt.Errorf("bad Content-Length %q: %w", val, err)
			}
		}
	}
	if contentLength < 0 {
		return nil, fmt.Errorf("missing Content-Length header")
	}
	body := make([]byte, contentLength)
	if _, err := io.ReadFull(r, body); err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	return body, nil
}
