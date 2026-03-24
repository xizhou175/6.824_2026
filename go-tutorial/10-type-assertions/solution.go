//go:build ignore

package main

import (
	"fmt"
	"strings"
)

type TextMessage struct {
	From string
	Body string
}

type ImageMessage struct {
	From   string
	URL    string
	Width  int
	Height int
}

type SystemAlert struct {
	Level   string
	Message string
}

func HandleMessage(msg any) string {
	switch m := msg.(type) {
	case TextMessage:
		return fmt.Sprintf("Text from %s: %s", m.From, m.Body)
	case ImageMessage:
		return fmt.Sprintf("Image from %s: %s (%dx%d)", m.From, m.URL, m.Width, m.Height)
	case SystemAlert:
		return fmt.Sprintf("[%s] %s", strings.ToUpper(m.Level), m.Message)
	default:
		return fmt.Sprintf("Unknown message type: %T", m)
	}
}

func CountByType(messages []any) map[string]int {
	counts := map[string]int{}
	for _, msg := range messages {
		switch msg.(type) {
		case TextMessage:
			counts["text"]++
		case ImageMessage:
			counts["image"]++
		case SystemAlert:
			counts["alert"]++
		default:
			counts["unknown"]++
		}
	}
	return counts
}

func main() {
	messages := []any{
		TextMessage{From: "Alice", Body: "Hello!"},
		ImageMessage{From: "Bob", URL: "pic.jpg", Width: 800, Height: 600},
		SystemAlert{Level: "warning", Message: "Disk space low"},
		TextMessage{From: "Charlie", Body: "How are you?"},
		42,
		SystemAlert{Level: "error", Message: "Server down"},
	}

	fmt.Println("=== Handle Messages ===")
	for _, msg := range messages {
		fmt.Println(HandleMessage(msg))
	}

	fmt.Println("\n=== Count by Type ===")
	counts := CountByType(messages)
	for typ, count := range counts {
		fmt.Printf("  %s: %d\n", typ, count)
	}
}
