package main

import (
	"flag"
	"log"

	"github.com/qdnguyen/goIDE/internal/server"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	workDir := flag.String("dir", "./workspace", "Project workspace directory")
	flag.Parse()

	log.Printf("goIDE starting on %s (workspace: %s)", *addr, *workDir)
	srv := server.New(*addr, *workDir)
	if err := srv.Run(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
