package main

import (
	"log"
	"net/http"
	"time"

	"github.com/online-code-platform/docker"
	"github.com/online-code-platform/sandbox"
	"github.com/online-code-platform/ws"
)

func main() {
	executor, err := docker.NewCodeExecutor()
	if err != nil {
		log.Fatalf("Failed to create Docker executor: %v", err)
	}
	defer executor.Close()

	sandboxManager := sandbox.NewManager()
	wsHandler := ws.NewHandler(sandboxManager, executor)

	go startCleanupRoutine(sandboxManager)

	fs := http.FileServer(http.Dir("../frontend"))
	http.Handle("/", fs)

	http.HandleFunc("/ws", wsHandler.HandleWebSocket)

	log.Println("Server starting on :8080...")
	log.Println("Open http://localhost:8080 in your browser")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

func startCleanupRoutine(sm *sandbox.Manager) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		sm.CleanupOldSandboxes(30 * time.Minute)
		log.Printf("Active sandboxes: %d", sm.Count())
	}
}
