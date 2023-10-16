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
	tt "github.com/wagslane/go-tinytime"
	"net/http"
	"sync"
)

const (
	CallRoleUnknown CallRole = 1
	CallRoleCaller  CallRole = 2
	CallRoleCallee  CallRole = 3
)

type (
	CallRole int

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
		// ws连接时的基础信息
		Pubkey    string `validate:"required,hexadecimal,len=64" form:"pubkey"`
		TimeStamp int64  `validate:"required,gt=0" form:"timestamp"`
		Sign      string `validate:"required,base64" form:"sign"`

		// 运行时状态

		// 创建/加入房间后的 room id.
		ConnectedAt tt.TinyTime       // ws连接时间
		Role        CallRole          // 是否为主叫
		RoomState   *RuntimeRoomState `form:"-"` // 主叫创建房间时初始化此字段,被叫加入房间后,使用主叫创建的
	}

	RuntimeRoomState struct {
		mu sync.RWMutex

		RoomID            int64       `form:"-"`
		CallerWsOpen      bool        // 主叫是否在线( 以 on open/close消息为准,设置更新)
		CalleeWsOpen      bool        // 被叫
		CreatedAt         tt.TinyTime // (主叫)房间创建时间
		StartedAt         tt.TinyTime // 被叫接听,通话开始时间
		CallerLastMsgTime tt.TinyTime // 主叫最新 网络消息活动时间
		CalleeLastMsgTime tt.TinyTime // 被叫最新 网络消息活动时间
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

func decodeConnUser(r *http.Request) (*ConnUser, error) {
	req := &ConnUser{
		Role: CallRoleUnknown,
	}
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

func (cu *ConnUser) Init() {
	cu.Role = CallRoleUnknown
	cu.ConnectedAt = tt.Now()
}

func (cu *ConnUser) Verify() bool {
	return true
}

func (cu *ConnUser) SetAsCaller(roomID int64, now uint32) {
	cu.Role = CallRoleCaller
	cu.RoomState = &RuntimeRoomState{}
	cu.RoomState.CreateRoom(roomID, now)
}

func (cu *ConnUser) SetAsCallee(rrs *RuntimeRoomState) {
	cu.Role = CallRoleCallee
	rrs.JoinRoom()
	cu.RoomState = rrs
}

func (cu *ConnUser) OffLine() {
	cu.RoomState.OffLine(cu.Role)
}

func (cu *ConnUser) UpdateActiveTime() {
	if cu.Role == CallRoleCaller {
		cu.RoomState.UpdateCallerPingTime()
	} else if cu.Role == CallRoleCallee {
		cu.RoomState.UpdateCalleePingTime()
	}
}

var (
	emptySyncState = &SyncStateNotify{
		CallerPingTime: 0,
		CalleePingTime: 0,
		CallerOnline:   false,
		CalleeOnline:   false,
	}
)

func (cu *ConnUser) BuildRoomState() *SyncStateNotify {
	if cu.Role == CallRoleUnknown {
		return emptySyncState
	}
	return cu.RoomState.BuildRoomState()
}

func (rrs *RuntimeRoomState) CreateRoom(roomID int64, now uint32) {
	if rrs == nil {
		return
	}
	rrs.mu.Lock()
	defer rrs.mu.Unlock()

	rrs.RoomID = roomID
	rrs.CallerWsOpen = true

	t := tt.New(now)
	rrs.CreatedAt = t
	rrs.CallerLastMsgTime = t
}

func (rrs *RuntimeRoomState) JoinRoom() {
	if rrs == nil {
		return
	}
	rrs.mu.Lock()
	defer rrs.mu.Unlock()

	now := tt.Now()
	rrs.StartedAt = now
	rrs.CalleeLastMsgTime = now
	rrs.CalleeWsOpen = true
}

func (rrs *RuntimeRoomState) UpdateCallerPingTime() {
	if rrs == nil {
		return
	}
	rrs.mu.Lock()
	defer rrs.mu.Unlock()

	rrs.CallerLastMsgTime = tt.Now()
}

func (rrs *RuntimeRoomState) UpdateCalleePingTime() {
	if rrs == nil {
		return
	}
	rrs.mu.Lock()
	defer rrs.mu.Unlock()

	rrs.CalleeLastMsgTime = tt.Now()
}

func (rrs *RuntimeRoomState) OffLine(role CallRole) {
	if rrs == nil {
		return
	}
	rrs.mu.Lock()
	defer rrs.mu.Unlock()

	if role == CallRoleCaller {
		rrs.CallerWsOpen = false
	} else if role == CallRoleCallee {
		rrs.CalleeWsOpen = false
	}
}

func (rrs *RuntimeRoomState) BuildRoomState() *SyncStateNotify {
	if rrs == nil {
		return nil
	}
	rrs.mu.RLock()
	defer rrs.mu.RUnlock()

	now := tt.Now()

	resp := &SyncStateNotify{
		CallerOnline: rrs.CallerWsOpen,
		CalleeOnline: rrs.CalleeWsOpen,
	}
	if resp.CallerOnline {
		// TODO 去掉 转换到time.Time的操作
		resp.CallerPingTime = int32(now.Sub(rrs.CallerLastMsgTime).Seconds())
	}
	if resp.CalleeOnline {
		resp.CalleePingTime = int32(now.Sub(rrs.CalleeLastMsgTime).Seconds())
	}

	return resp
}
