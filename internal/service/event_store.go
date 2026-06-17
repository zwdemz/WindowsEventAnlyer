package service

import (
	"sync"
	"windows-event-analyzer/internal/model"
)

// EventStore 事件存储(内存缓存)
type EventStore struct {
	mu     sync.RWMutex
	events map[string][]model.EventRecord // 按文件路径存储事件
}

// NewEventStore 创建 EventStore
func NewEventStore() *EventStore {
	return &EventStore{
		events: make(map[string][]model.EventRecord),
	}
}

// StoreEvents 存储事件
func (s *EventStore) StoreEvents(filePath string, events []model.EventRecord) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events[filePath] = events
}

// GetEvents 获取事件
func (s *EventStore) GetEvents(filePath string) []model.EventRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if events, ok := s.events[filePath]; ok {
		return events
	}
	return make([]model.EventRecord, 0)
}

// GetAllEvents 获取所有事件
func (s *EventStore) GetAllEvents() []model.EventRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()

	allEvents := make([]model.EventRecord, 0)
	for _, events := range s.events {
		allEvents = append(allEvents, events...)
	}
	return allEvents
}

// ClearEvents 清空事件
func (s *EventStore) ClearEvents(filePath string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.events, filePath)
}

// ClearAll 清空所有事件
func (s *EventStore) ClearAll() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = make(map[string][]model.EventRecord)
}
