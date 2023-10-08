package chat

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"github.com/decred/dcrd/dcrec/secp256k1/v4/schnorr"
	"github.com/go-playground/form/v4"
	"github.com/go-playground/mold/v4/modifiers"
	"github.com/go-playground/validator/v10"
	"github.com/rs/zerolog"
	"net/http"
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

	ConnUser struct {
		Pubkey      string `validate:"required,hexadecimal,len=64" form:"pubkey"`
		DisplayName string `validate:"required" mod:"trim" form:"display_name"`
		AvatarURL   string `validate:"required" form:"avatar_url"`
		//PeerPubKey  string `validate:"required,hexadecimal,len=64" form:"peer_pubkey"`
		TimeStamp int64  `validate:"required,gt=0" form:"timestamp"`
		Sign      string `validate:"required,base64" form:"sign"`
		//CallType    string `validate:"required,oneof=caller callee" form:"call_type"`
	}

	CreateChatReq struct {
		PeerPubkey string `json:"peer_pubkey" validate:"required,hexadecimal,len=64"`
		CreatedAt  int64  `json:"created_at" validate:"required,gt=0"`
	}

	CreateChatRes struct {
		ChatID          string `json:"chat_id"`
		AllThinkerToken string `json:"all_thinker_token"`
	}

	WsResponse struct {
		Cmd       string `json:"cmd"`
		Ok        bool   `json:"ok"`
		Data      any    `json:"data"`
		ErrorCode int32  `json:"error_code"`
		ErrorMsg  string `json:"error_msg,omitempty"`
	}
)

const (
	CmdCreateChat = "CreateChat"
	CmdAcceptChat = "AcceptChat"
	CmdRejectChat = "RejectChat"
	CmdCancelChat = "CancelChat"
)

var (
	formDecoder = form.NewDecoder()
	validate    = validator.New()
	conform     = modifiers.New()
)

const (
	WsSessionKeyClientID = "WsSessionKeyClientID"
)

func decodeConnUser(r *http.Request) (*ConnUser, error) {
	req := &ConnUser{}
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

func (req *ConnUser) Verify() bool {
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
