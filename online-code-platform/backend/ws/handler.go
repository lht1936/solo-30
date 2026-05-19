package ws

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/online-code-platform/docker"
	"github.com/online-code-platform/sandbox"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type Message struct {
	Type     string `json:"type"`
	Code     string `json:"code,omitempty"`
	Language string `json:"language,omitempty"`
	SandboxID string `json:"sandboxId,omitempty"`
}

type Response struct {
	Type     string      `json:"type"`
	Data     interface{} `json:"data,omitempty"`
	Error    string      `json:"error,omitempty"`
}

type Handler struct {
	sandboxManager *sandbox.Manager
	executor       *docker.CodeExecutor
	connections    map[*websocket.Conn]string
	mu             sync.RWMutex
}

func NewHandler(sm *sandbox.Manager, exec *docker.CodeExecutor) *Handler {
	return &Handler{
		sandboxManager: sm,
		executor:       exec,
		connections:    make(map[*websocket.Conn]string),
	}
}

func (h *Handler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer h.cleanupConnection(conn)

	sandboxID := h.sandboxManager.CreateSandbox()
	h.registerConnection(conn, sandboxID)

	log.Printf("New connection: sandbox %s", sandboxID)

	h.sendResponse(conn, Response{
		Type: "connected",
		Data: map[string]string{"sandboxId": sandboxID},
	})

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		h.handleMessage(conn, sandboxID, msg)
	}
}

func (h *Handler) handleMessage(conn *websocket.Conn, sandboxID string, msg []byte) {
	var message Message
	if err := json.Unmarshal(msg, &message); err != nil {
		h.sendResponse(conn, Response{
			Type:  "error",
			Error: "Invalid message format",
		})
		return
	}

	switch message.Type {
	case "execute":
		h.executeCode(conn, sandboxID, message.Code, message.Language)
	case "updateCode":
		h.sandboxManager.UpdateSandboxCode(sandboxID, message.Code)
	case "updateLanguage":
		h.sandboxManager.UpdateSandboxLanguage(sandboxID, message.Language)
	default:
		h.sendResponse(conn, Response{
			Type:  "error",
			Error: "Unknown message type",
		})
	}
}

func (h *Handler) executeCode(conn *websocket.Conn, sandboxID, code, language string) {
	if code == "" {
		if sb, ok := h.sandboxManager.GetSandbox(sandboxID); ok {
			code = sb.Code
			language = sb.Language
		}
	}

	if code == "" {
		h.sendResponse(conn, Response{
			Type:  "error",
			Error: "No code to execute",
		})
		return
	}

	h.sendResponse(conn, Response{
		Type: "executionStart",
	})

	result, err := h.executor.ExecuteCode(language, code)
	if err != nil {
		h.sendResponse(conn, Response{
			Type:  "error",
			Error: err.Error(),
		})
		return
	}

	h.sendResponse(conn, Response{
		Type: "executionResult",
		Data: result,
	})
}

func (h *Handler) sendResponse(conn *websocket.Conn, resp Response) {
	h.mu.Lock()
	defer h.mu.Unlock()

	data, err := json.Marshal(resp)
	if err != nil {
		log.Printf("JSON marshal error: %v", err)
		return
	}

	if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
		log.Printf("WebSocket write error: %v", err)
	}
}

func (h *Handler) registerConnection(conn *websocket.Conn, sandboxID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.connections[conn] = sandboxID
}

func (h *Handler) cleanupConnection(conn *websocket.Conn) {
	h.mu.Lock()
	sandboxID := h.connections[conn]
	delete(h.connections, conn)
	h.mu.Unlock()

	if sandboxID != "" {
		h.sandboxManager.RemoveSandbox(sandboxID)
		log.Printf("Connection closed: sandbox %s removed", sandboxID)
	}

	conn.Close()
}
