package chat

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"github.com/decred/dcrd/dcrec/secp256k1/v4/schnorr"
	"net/http"

	"github.com/go-playground/form/v4"
	"github.com/go-playground/mold/v4/modifiers"
	"github.com/go-playground/validator/v10"
	"github.com/rs/zerolog"
)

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

	CreateRoomRequest struct {
		Pubkey       string `validate:"required,hexadecimal,len=64" form:"pubkey"`
		DisplayName  string `validate:"required" mod:"trim" form:"displayName"`
		AvatarURL    string `validate:"required" form:"avatarURL"`
		CalleePubKey string `validate:"required,hexadecimal,len=64" form:"calleePubKey"`
		TimeStamp    int64  `validate:"required,gt=0" form:"timestamp"`
		Sign         string `validate:"required,base64" form:"sign"`
	}
)

var (
	formDecoder = form.NewDecoder()
	validate    = validator.New()
	conform     = modifiers.New()
)

const (
	WsSessionKeyClientID = "WsSessionKeyClientID"
)

func decodeCreateRoomRequest(r *http.Request) (*CreateRoomRequest, error) {
	req := &CreateRoomRequest{}
	queryValues := r.URL.Query()

	if err := formDecoder.Decode(req, queryValues); err != nil {
		return nil, err
	}
	if err := conform.Struct(context.Background(), req); err != nil {
		return nil, err
	}
	if err := validate.Struct(req); err != nil {
		return nil, err
	}

	return req, nil
}

func CheckSignature(inputMsg string, sigMsg string, pubkeyHex string) (bool, error) {
	pk, err := hex.DecodeString(pubkeyHex)
	if err != nil {
		return false, fmt.Errorf("event pubkey '%s' is invalid hex: %w", pubkeyHex, err)
	}

	pubkey, err := schnorr.ParsePubKey(pk)
	if err != nil {
		return false, fmt.Errorf("event has invalid pubkey '%s': %w", pubkeyHex, err)
	}
	signBuf, err := base64.StdEncoding.DecodeString(sigMsg)
	if err != nil {
		return false, fmt.Errorf("invalid base64 input '%s': %w", sigMsg, err)
	}

	sig, err := schnorr.ParseSignature(signBuf)
	if err != nil {
		return false, fmt.Errorf("failed to parse signature: %w", err)
	}

	// check signature
	h := sha256.Sum256([]byte(inputMsg))
	return sig.Verify(h[:], pubkey), nil
}

func (req *CreateRoomRequest) Verify() bool {
	return true
}

func NewRoom(roomID string, caller string, callee string) *Room {
	return &Room{
		RoomID: roomID,
		Caller: caller,
		Callee: callee,
		State:  "open",
	}
}
