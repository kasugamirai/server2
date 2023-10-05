package api

import "github.com/rs/zerolog"

type (
	// Room represents a video chat room
	Room struct {
		RoomID string `json:"roomID"`
		Caller string `json:"caller"` // The user who created the room
		Callee string `json:"callee"` // The user who joined the room
		State  string `json:"state"`  // Can be "open", "closed"
	}

	Config struct {
		AppMode   string
		DbURL     string
		DbMigrate bool
		Port      int
		LogLevel  zerolog.Level
		Verbose   bool
		ApiPrefix string
	}
)

func NewRoom(roomID string, caller string, callee string) *Room {
	return &Room{
		RoomID: roomID,
		Caller: caller,
		Callee: callee,
		State:  "open",
	}
}
