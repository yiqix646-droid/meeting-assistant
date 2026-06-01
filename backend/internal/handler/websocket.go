package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type StatusHub struct {
	mu      sync.RWMutex
	clients map[int64]map[*websocket.Conn]bool
}

func NewStatusHub() *StatusHub {
	return &StatusHub{clients: make(map[int64]map[*websocket.Conn]bool)}
}

func (h *StatusHub) Register(meetingID int64, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[meetingID] == nil {
		h.clients[meetingID] = make(map[*websocket.Conn]bool)
	}
	h.clients[meetingID][conn] = true
}

func (h *StatusHub) Unregister(meetingID int64, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if conns, ok := h.clients[meetingID]; ok {
		delete(conns, conn)
		if len(conns) == 0 {
			delete(h.clients, meetingID)
		}
	}
}

func (h *StatusHub) Broadcast(meetingID int64, data interface{}) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	conns := h.clients[meetingID]
	payload, _ := json.Marshal(data)
	for conn := range conns {
		if err := conn.WriteMessage(websocket.TextMessage, payload); err != nil {
			log.Printf("websocket write error: %v", err)
		}
	}
}

func (hh *Handler) MeetingStatusWS(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	if hh.hub == nil {
		hh.hub = NewStatusHub()
	}
	hh.hub.Register(id, conn)
	defer hh.hub.Unregister(id, conn)

	// send initial status
	if status, err := hh.svc.GetMeetingStatus(id); err == nil {
		_ = conn.WriteJSON(status)
	}

	conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			status, err := hh.svc.GetMeetingStatus(id)
			if err != nil {
				return
			}
			if err := conn.WriteJSON(status); err != nil {
				return
			}
			if status.Status == "done" || status.Status == "failed" {
				return
			}
		}
	}
}
