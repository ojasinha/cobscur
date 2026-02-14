package logger

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

type PrivacyEvent struct {
	Timestamp time.Time `json:"timestamp"`
	EventType string    `json:"event_type"` // "blocked_tracker", "stripped_header", "allowed_request"
	URL string    `json:"url"`
	TrackerType string    `json:"tracker_type,omitempty"`
	OriginalUA string    `json:"original_user_agent,omitempty"`
	Details string    `json:"details,omitempty"`
}

type Logger struct {
	mu sync.Mutex
	file *os.File
	events []PrivacyEvent
	filepath string
}

func New(filepath string) (*Logger, error) {
	file, err := os.OpenFile(filepath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}

	return &Logger{
		file: file,
		events: make([]PrivacyEvent, 0),
		filepath: filepath,
	}, nil
}

func (l *Logger) LogBlockedTracker(url, trackerType string) {
	event := PrivacyEvent{
		Timestamp: time.Now(),
		EventType: "blocked_tracker",
		URL: url,
		TrackerType: trackerType,
	}

	l.logEvent(event)
}

func (l *Logger) LogAllowedRequest(url string) {
	event := PrivacyEvent{
		Timestamp: time.Now(),
		EventType: "allowed_request",
		URL: url,
	}

	l.logEvent(event)
}

func (l *Logger) LogStrippedHeaders(url, originalUA string) {
	event := PrivacyEvent{
		Timestamp: time.Now(),
		EventType: "stripped_headers",
		URL: url,
		OriginalUA: originalUA,
	}

	l.logEvent(event)
}

func (l *Logger) logEvent(event PrivacyEvent) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.events = append(l.events, event)

	jsonData, _ := json.Marshal(event)
	l.file.Write(jsonData)
	l.file.WriteString("\n")
}

func (l *Logger) GetSummary() map[string]int {
	l.mu.Lock()
	defer l.mu.Unlock()

	summary := make(map[string]int)
	summary["total_requests"] = 0
	summary["blocked_trackers"] = 0
	summary["allowed_requests"] = 0
	summary["headers_stripped"] = 0

	for _, event := range l.events {
		summary["total_requests"]++

		switch event.EventType {
			case "blocked_tracker":
				summary["blocked_trackers"]++
			case "allowed_request":
				summary["allowed_requests"]++
			case "stripped_headers":
				summary["headers_stripped"]++
		}
	}

	return summary
}

func (l *Logger) PrintSummary() {
	summary := l.GetSummary()

	fmt.Println("\nSession Summary:")
	fmt.Printf("   Total Requests: %d\n", summary["total_requests"])
	fmt.Printf("   Blocked Trackers: %d\n", summary["blocked_trackers"])
	fmt.Printf("   Allowed Requests: %d\n", summary["allowed_requests"])
	fmt.Printf("   Headers Stripped: %d\n", summary["headers_stripped"])
	fmt.Printf("   Log saved to: %s\n", l.filepath)
}

func (l *Logger) GetRecentEvents(limit int) []PrivacyEvent {
	l.mu.Lock()
	defer l.mu.Unlock()

	if len(l.events) == 0 {
		return []PrivacyEvent{}
	}

	if len(l.events) <= limit {
		return l.events
	}

	return l.events[len(l.events)-limit:]
}

func (l *Logger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.file.Close()
}
