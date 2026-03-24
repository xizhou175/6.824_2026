package main

import "fmt"

// === EXERCISE: Message Dispatcher ===
//
// Build a system that receives different types of messages and handles each one.
// This mirrors how KVRaft's DoOp handles different request types.

// Define three message types
type TextMessage struct {
	From string
	Body string
}

type ImageMessage struct {
	From     string
	URL      string
	Width    int
	Height   int
}

type SystemAlert struct {
	Level   string // "info", "warning", "error"
	Message string
}

// TODO 1: Implement HandleMessage using a type switch.
// It should:
//   - TextMessage:  return "Text from {From}: {Body}"
//   - ImageMessage: return "Image from {From}: {URL} ({Width}x{Height})"
//   - SystemAlert:  return "[{LEVEL}] {Message}" (Level should be uppercase)
//   - unknown type: return "Unknown message type"
//
// Hint: use fmt.Sprintf for formatting, strings.ToUpper for uppercase
//
// func HandleMessage(msg any) string {
//     switch m := msg.(type) {
//     case TextMessage:
//         ...
//     case ImageMessage:
//         ...
//     case SystemAlert:
//         ...
//     default:
//         ...
//     }
// }

// TODO 2: Implement CountByType.
// Given a slice of messages ([]any), count how many of each type there are.
// Return a map[string]int with keys "text", "image", "alert", "unknown".
//
// func CountByType(messages []any) map[string]int {
//     counts := map[string]int{}
//     for _, msg := range messages {
//         switch msg.(type) {
//         case TextMessage:
//             counts["text"]++
//         ...
//         }
//     }
//     return counts
// }

func main() {
	messages := []any{
		TextMessage{From: "Alice", Body: "Hello!"},
		ImageMessage{From: "Bob", URL: "pic.jpg", Width: 800, Height: 600},
		SystemAlert{Level: "warning", Message: "Disk space low"},
		TextMessage{From: "Charlie", Body: "How are you?"},
		42, // unknown type
		SystemAlert{Level: "error", Message: "Server down"},
	}

	// Uncomment after completing TODOs:

	// fmt.Println("=== Handle Messages ===")
	// for _, msg := range messages {
	//     fmt.Println(HandleMessage(msg))
	// }
	//
	// fmt.Println("\n=== Count by Type ===")
	// counts := CountByType(messages)
	// for typ, count := range counts {
	//     fmt.Printf("  %s: %d\n", typ, count)
	// }

	_ = messages
	fmt.Println("Complete the TODOs!")
}
