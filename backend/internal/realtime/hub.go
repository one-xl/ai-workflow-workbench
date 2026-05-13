package realtime

import (
	"sync"
)

type Event struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

type Hub struct {
	mu          sync.RWMutex
	subscribers map[uint]map[chan Event]struct{}
}

func NewHub() *Hub {
	return &Hub{subscribers: map[uint]map[chan Event]struct{}{}}
}

func (h *Hub) Subscribe(workflowID uint) chan Event {
	ch := make(chan Event, 16)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.subscribers[workflowID] == nil {
		h.subscribers[workflowID] = map[chan Event]struct{}{}
	}
	h.subscribers[workflowID][ch] = struct{}{}
	return ch
}

func (h *Hub) Unsubscribe(workflowID uint, ch chan Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if subs, ok := h.subscribers[workflowID]; ok {
		delete(subs, ch)
		close(ch)
		if len(subs) == 0 {
			delete(h.subscribers, workflowID)
		}
	}
}

func (h *Hub) Publish(workflowID uint, event Event) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for ch := range h.subscribers[workflowID] {
		select {
		case ch <- event:
		default:
		}
	}
}
