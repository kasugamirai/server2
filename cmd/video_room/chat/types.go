package chat

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/decred/dcrd/dcrec/secp256k1/v4/schnorr"
	"github.com/go-playground/form/v4"
	"github.com/go-playground/mold/v4/modifiers"
	"github.com/go-playground/validator/v10"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"net/http"
	"sync"
	"time"
)

type (
	CallRole string

	Config struct {
		AppMode   string
		DbURL     string
		DbMigrate bool
		Port      int
		LogLevel  zerolog.Level
		Verbose   bool
		ApiPrefix string
	}

	UserState struct {
		// ws连接时, 客户端上传的基础信息. 通过校验后才能成功建立ws连接
		Pubkey    string   `validate:"required,hexadecimal,len=64" form:"pubkey"`
		TimeStamp int64    `validate:"required,gt=0" form:"timestamp"`
		Sign      string   `validate:"required,base64" form:"sign"`
		Role      CallRole `validate:"required,oneof=caller callee" form:"role"`

		// 运行时状态

		// 创建/加入房间后的 room id.
		PeerPubkey string
		PeerOnline bool
		RoomID     int64
		RoomState  RoomState

		ConnectedAt time.Time `form:"-"` // ws连接时间
		CreatedAt   time.Time
		StartedAt   time.Time

		mu    sync.Mutex
		close func()
	}

	RoomState string
)

var (
	formDecoder = form.NewDecoder()
	validate    = validator.New()
	conform     = modifiers.New()
)

const (
	WsSessionKeyClientID = "WsSessionKeyClientID"

	CallRoleCaller CallRole = "caller"
	CallRoleCallee CallRole = "callee"

	StateCreated   RoomState = "created"
	StateStarted   RoomState = "started"
	StateEnded     RoomState = "ended"
	StateRejected  RoomState = "rejected"
	StateCancelled RoomState = "cancelled"
	StateException RoomState = "exception"
)

func userStateFromRequest(r *http.Request) (*UserState, error) {
	req := &UserState{}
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

	req.ConnectedAt = time.Now()
	if !req.verify() {
		log.Error().
			Str("pubkey", req.Pubkey).
			Msg("Verification failed for pubkey")
		return nil, ErrSignatureInvalid
	}

	return req, nil
}

var ErrSignatureInvalid = errors.New("signature invalid")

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

func (us *UserState) verify() bool {
	return true
}

// Tick ws连接活跃时, 间隔 (一秒)定时器消息.
func (us *UserState) Tick(counter int) {

}

// OffLine ws close的调用
func (us *UserState) OffLine() {
}

func (us *UserState) CreateRoom(roomID int64, now *time.Time) {
	us.RoomID = roomID
	us.CreatedAt = *now
}

func (us *UserState) JoinRoom(callerKey string) {
	us.RoomState = StateStarted
	us.PeerPubkey = callerKey
}
