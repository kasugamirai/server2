package chat

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/bwmarrin/snowflake"
	"github.com/decred/dcrd/dcrec/secp256k1/v4/schnorr"
	"github.com/go-playground/form/v4"
	"github.com/go-playground/mold/v4/modifiers"
	"github.com/go-playground/validator/v10"
	"github.com/rs/zerolog/log"
	"net/http"
	"sync"
	"time"
)

type (
	UserReqParam struct {
		// ws连接时, 客户端上传的基础信息. 通过校验后才能成功建立ws连接
		Pubkey    string   `validate:"required,hexadecimal,len=64" form:"pubkey"`
		TimeStamp int64    `validate:"required,gt=0" form:"timestamp"`
		Sign      string   `validate:"required,base64" form:"sign"`
		Role      CallRole `validate:"required,oneof=caller callee" form:"role"`
	}

	UserState struct {
		UserReqParam

		PeerPubkey   string // 创建/加入房间后的 room id.
		PeerOnline   bool
		RoomID       snowflake.ID
		RoomState    RoomState
		RoomDailyURL string

		ConnectedAt time.Time // ws连接时间
		CreatedAt   time.Time
		StartedAt   time.Time

		CloseOnFinish bool // tmp fix

		autoCancelTimer *time.Timer

		rum *RoomUserMgr
		mu  sync.Mutex
	}

	CallRole  string
	RoomState string
)

const (
	WsSessionKeyClientID       = "WsSessionKeyClientID"
	WsSessionKeyCloseDuplicate = "WsSessionKeyCloseDuplicate"

	CallRoleCaller CallRole = "caller"
	CallRoleCallee CallRole = "callee"

	StateInit      RoomState = "" // 用户连上ws之后,还未发送第一个创建房间/加入/拒绝房间的命令之前
	StateCreated   RoomState = "created"
	StateStarted   RoomState = "started"
	StateEnded     RoomState = "ended"
	StateRejected  RoomState = "rejected"
	StateCancelled RoomState = "cancelled"
	StateRejoin    RoomState = "rejoin"
)

var (
	formDecoder = form.NewDecoder()
	validate    = validator.New()
	conform     = modifiers.New()
)

// 检查ws 连接的查询字符串
func userStateFromRequest(rum *RoomUserMgr, r *http.Request) (*UserState, error) {
	req := UserReqParam{}

	queryValues := r.URL.Query()
	if err := formDecoder.Decode(&req, queryValues); err != nil {
		return nil, err
	}
	if err := conform.Struct(context.Background(), &req); err != nil {
		return nil, err
	}
	if err := validate.Struct(&req); err != nil {
		return nil, err
	}
	if !req.verify() {
		log.Error().Str("pubkey", req.Pubkey).Msg("Verification failed for pubkey")
		return nil, ErrSignatureInvalid
	}

	userState := &UserState{UserReqParam: req}
	userState.Init(rum)
	return userState, nil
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

func (us *UserReqParam) verify() bool {
	return true
}

// Init ws连接时初始化
func (us *UserState) Init(rum *RoomUserMgr) {
	us.ConnectedAt = time.Now()
	us.RoomState = StateInit
	us.rum = rum
}

// OffLine ws close的调用
func (us *UserState) OffLine() {
}

func (us *UserState) CreateRoom(sfNode *snowflake.Node, peerPubKey string) (*CreateChatOk, error) {
	us.mu.Lock()
	defer us.mu.Unlock()

	if us.RoomState != StateInit {
		log.Warn().Msg("user room state should be init when create")
		return nil, ErrStateException
	}

	createdTime := time.Now()
	expiredTime := createdTime.Add(DailyTokenExpireTimeSeconds * time.Second)
	dailyRoomInfo, err := BuildDailyRoom(&expiredTime)
	if err != nil {
		log.Err(err).Msg("build daily room url failed")
		return nil, err
	}

	us.RoomID = sfNode.Generate()
	us.PeerPubkey = peerPubKey
	us.RoomState = StateCreated
	us.CreatedAt = createdTime
	us.RoomDailyURL = dailyRoomInfo.Url

	return &CreateChatOk{
		RoomID:           us.RoomID.String(),
		DailyRoomURL:     dailyRoomInfo.Url,
		TokenExpiredTime: expiredTime.Unix(),
	}, nil
}

func (us *UserState) OnJoinRoom(joinTime *time.Time) bool {
	us.mu.Lock()
	defer us.mu.Unlock()

	if us.Role != CallRoleCaller || us.RoomState != StateCreated {
		log.Warn().Msg("user room state should be created when callee join")
		return false
	}

	us.RoomState = StateStarted
	us.StartedAt = *joinTime
	return true
}

func (us *UserState) CanJoin() bool {
	us.mu.Lock()
	defer us.mu.Unlock()

	if us.Role != CallRoleCallee || us.RoomState != StateInit {
		return false
	}
	return true
}

func (us *UserState) JoinRoom(peerUser *UserState, now *time.Time) bool {
	us.mu.Lock()
	defer us.mu.Unlock()
	if us.Role != CallRoleCallee || us.RoomState != StateInit {
		log.Warn().Msg("user room state should be init when call join")
		return false
	}

	if !peerUser.OnJoinRoom(now) {
		log.Warn().Msg("join peer user failed")
		return false
	}

	us.RoomID = peerUser.RoomID
	us.RoomState = StateStarted
	us.PeerPubkey = peerUser.Pubkey
	us.StartedAt = *now
	return true
}

// CanCancel 只有主叫 在房间 创建状态才可以取消
func (us *UserState) CanCancel() bool {
	us.mu.Lock()
	defer us.mu.Unlock()

	if us.Role == CallRoleCaller && us.RoomState == StateCreated {
		return true
	}
	return false
}

func (us *UserState) Cancel() bool {
	us.mu.Lock()
	defer us.mu.Unlock()

	if us.Role != CallRoleCaller || us.RoomState != StateCreated {
		log.Warn().Msg("user room state should be created when cancel")
		return false
	}

	us.RoomState = StateCancelled

	us.CloseOnFinish = true
	return true
}

func (us *UserState) CanClose() bool {
	us.mu.Lock()
	defer us.mu.Unlock()

	return us.CloseOnFinish
}

func (us *UserState) CanEnd() bool {
	us.mu.Lock()
	defer us.mu.Unlock()

	if us.RoomState != StateStarted {
		return false
	}
	return true
}

func (us *UserState) EndCall() bool {
	us.mu.Lock()
	defer us.mu.Unlock()

	if us.RoomState != StateStarted {
		return false
	}

	us.RoomState = StateEnded
	us.CloseOnFinish = true
	return true
}

func (us *UserState) OnPeerEndCall() {
	us.mu.Lock()
	defer us.mu.Unlock()

	if us.RoomState != StateStarted {
		log.Warn().Msg("on peer end: state should be started")
	}

	us.RoomState = StateEnded
	us.CloseOnFinish = true
}

func (us *UserState) CanReject() bool {
	us.mu.Lock()
	defer us.mu.Unlock()

	if us.Role != CallRoleCallee || us.RoomState != StateInit {
		return false
	}
	return true
}

func (us *UserState) OnReject() {
	us.mu.Lock()
	defer us.mu.Unlock()

	if us.Role != CallRoleCaller || us.RoomState != StateCreated {
		log.Warn().Msg("on callee reject: state or role error")
	}

	us.RoomState = StateRejected
	us.CloseOnFinish = true
}

func (us *UserState) Reject() bool {
	us.mu.Lock()
	defer us.mu.Unlock()

	if us.Role != CallRoleCallee || us.RoomState != StateInit {
		return false
	}
	us.RoomState = StateRejected
	us.CloseOnFinish = true

	return true
}

func (us *UserState) OnCancel() {
	us.mu.Lock()
	defer us.mu.Unlock()

	if us.Role != CallRoleCallee || us.RoomState != StateInit {
		log.Warn().
			Str("room state", string(us.RoomState)).
			Msg("on caller cancel: state or role error")
	}

	us.RoomState = StateCancelled
	us.CloseOnFinish = true
}

func (us *UserState) IsWaitingForCreate() bool {
	us.mu.Lock()
	defer us.mu.Unlock()

	if us.RoomState == StateInit {
		return true
	}

	return false
}

func (us *UserState) IsWaitingForStart() bool {
	us.mu.Lock()
	defer us.mu.Unlock()

	if us.RoomState == StateCreated {
		return true
	}

	return false
}

func (us *UserState) IsWaitingForAcceptOrReject() bool {
	us.mu.Lock()
	defer us.mu.Unlock()

	if us.Role == CallRoleCallee && us.RoomState == StateInit {
		return true
	}

	return false
}

// Rejoin 有效时间内重连上来后,设置重连状态
func (us *UserState) Rejoin(preUS *UserState) bool {
	us.mu.Lock()
	defer us.mu.Unlock()

	if us.RoomState != StateInit {
		log.Warn().Msg("state should be init")
	}

	us.RoomState = StateRejoin

	us.PeerPubkey = preUS.PeerPubkey
	us.RoomDailyURL = preUS.RoomDailyURL
	us.RoomID = preUS.RoomID
	us.CreatedAt = preUS.CreatedAt
	us.StartedAt = preUS.StartedAt

	return true
}

// Restore 重连状态下期待客户端发一个 恢复指令, 修改状态为 开启. (以便后续可以执行end call)
func (us *UserState) Restore() bool {
	us.mu.Lock()
	defer us.mu.Unlock()

	if us.RoomState != StateRejoin {
		log.Warn().Msg("state should be init")
		return false
	}

	us.RoomState = StateStarted
	return true
}
