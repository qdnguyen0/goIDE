package runner

import (
	"bufio"
	"context"
	"encoding/json"
	"log"
	"os/exec"
	"time"

	"github.com/gorilla/websocket"
)

const maxRunTime = 30 * time.Second

type Runner struct {
	workDir string
	cancel  context.CancelFunc
}

// Message types exchanged over the runner WebSocket.
type runRequest struct {
	Action string `json:"action"` // "run", "stop"
	File   string `json:"file"`   // relative path to run (e.g. "01_variables.go")
}

type runOutput struct {
	Type string `json:"type"` // "stdout", "stderr", "exit", "error"
	Data string `json:"data"`
}

func New(workDir string) *Runner {
	return &Runner{workDir: workDir}
}

// Handle manages the runner WebSocket lifecycle.
// The client sends {"action":"run"} to start and {"action":"stop"} to kill.
func (r *Runner) Handle(conn *websocket.Conn) {
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			return
		}
		var req runRequest
		if err := json.Unmarshal(msg, &req); err != nil {
			writeOutput(conn, "error", "invalid message")
			continue
		}
		switch req.Action {
		case "run":
			if r.cancel != nil {
				r.cancel()
			}
			r.execute(conn, req.File)
		case "stop":
			if r.cancel != nil {
				r.cancel()
				r.cancel = nil
			}
		}
	}
}

func (r *Runner) execute(conn *websocket.Conn, file string) {
	ctx, cancel := context.WithTimeout(context.Background(), maxRunTime)
	r.cancel = cancel

	target := "."
	if file != "" {
		target = file
	}
	cmd := exec.CommandContext(ctx, "go", "run", target)
	cmd.Dir = r.workDir

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		writeOutput(conn, "error", err.Error())
		cancel()
		return
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		writeOutput(conn, "error", err.Error())
		cancel()
		return
	}

	if err := cmd.Start(); err != nil {
		writeOutput(conn, "error", err.Error())
		cancel()
		return
	}

	done := make(chan struct{})

	// Stream stdout
	go func() {
		scanner := bufio.NewScanner(stdoutPipe)
		for scanner.Scan() {
			writeOutput(conn, "stdout", scanner.Text()+"\n")
		}
	}()

	// Stream stderr
	go func() {
		scanner := bufio.NewScanner(stderrPipe)
		for scanner.Scan() {
			writeOutput(conn, "stderr", scanner.Text()+"\n")
		}
	}()

	// Wait for process completion
	go func() {
		defer close(done)
		err := cmd.Wait()
		if err != nil {
			if ctx.Err() == context.DeadlineExceeded {
				writeOutput(conn, "error", "execution timed out (30s limit)")
			}
			writeOutput(conn, "exit", err.Error())
		} else {
			writeOutput(conn, "exit", "0")
		}
		cancel()
	}()

	<-done
	r.cancel = nil
}

func writeOutput(conn *websocket.Conn, typ, data string) {
	msg, err := json.Marshal(runOutput{Type: typ, Data: data})
	if err != nil {
		log.Printf("marshal error: %v", err)
		return
	}
	conn.WriteMessage(websocket.TextMessage, msg)
}
