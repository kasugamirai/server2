package chat

import (
	"context"
	"encoding/json"
	"freefrom.space/nobot/chat"
	"github.com/asynkron/protoactor-go/actor"
	"github.com/lxzan/gws"
	"github.com/rs/zerolog/log"
	"net/http"
	"time"
)

type (
	WsHandler struct {
		// 本服务器当前连接的 conn, key是用户公钥, hex格式
		//sessions *gws.ConcurrentMap[string, *gws.Conn]

		// 房间 状态 当前只在db中维护更新
		//DbClient *chat.Client
		roomUserMgr *RoomUserMgr

		System *actor.ActorSystem
	}

	WsServer struct {
		handler  *WsHandler
		upgrader *gws.Upgrader
	}
)

const (
	PingInterval = 10 * time.Second
	PingWait     = 20 * time.Second
)

func NewWsServer(entClient *chat.Client, system *actor.ActorSystem, nodeID int64) (*WsServer, error) {
	roomUserMgr, err := NewRoomUserMgr(entClient, nodeID)
	if err != nil {
		return nil, err
	}
	handler := &WsHandler{
		roomUserMgr: roomUserMgr,
		System:      system,
	}
	wsUpgrader := gws.NewUpgrader(handler, &gws.ServerOption{
		ReadAsyncEnabled: false,
		CompressEnabled:  true,
		Authorize:        NewWsAuthorize(handler),
	})
	return &WsServer{
		handler:  handler,
		upgrader: wsUpgrader,
	}, nil
}

func (c *WsServer) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	// TODO Upgrade之后, 原来的resp writer会被hijack, 就不能再返回常规的http resp了,可以考虑
	// 把检查URL 和校验参数放到upgrade之前进行
	ws, err := c.upgrader.Upgrade(writer, request)
	if err != nil {
		log.Err(err).Msg("ws upgrade failed")
		return
	}
	go ws.ReadLoop() // on open, read msg loop, on close
}

func NewWsAuthorize(h *WsHandler) func(*http.Request, gws.SessionStorage) bool {
	return func(request *http.Request, session gws.SessionStorage) bool {
		// 检查客户端请求参数是否合法, 其余的状态检查在连接建立后再检查, 这样可以简化(统一)处理,方便客户端获取错误返回值
		userState, err := userStateFromRequest(request)
		if err != nil {
			log.Err(err).Msg("create user state failed")
			return false
		}

		// 如果同一用户已经成功连接了, 拒绝同一公钥 新连接建立.
		if h.roomUserMgr.IsUserOnline(userState.Pubkey) {
			log.Info().Msg("same pubkey user already connected, reject new conn")
			return false
		}
		// 保存连接参数到session store
		session.Store(WsSessionKeyClientID, userState)
		return true
	}
}

func (h *WsHandler) OnOpen(ws *gws.Conn) {
	// 确保一个用户只能有一个活跃的ws连接.
	// 连接建立之后, 即使断开重连,其 房间 状态也不会丢失
	h.roomUserMgr.UserOnline(ws)
	// 设置 读写超时时间, ping + 等待间隔
	_ = ws.SetDeadline(time.Now().Add(PingInterval + PingWait))
}

func (h *WsHandler) OnClose(socket *gws.Conn, err error) {
	// note: write失败时 此回调也会被调用
	h.roomUserMgr.UserOffline(socket)
}

func (h *WsHandler) OnMessage(socket *gws.Conn, message *gws.Message) {
	defer message.Close()

	// simulate a simple ping msg
	if b := message.Bytes(); len(b) == 4 && string(b) == "ping" {
		h.OnPing(socket, nil)
		return
	}
	clientData := MustGetUserState(socket)
	if clientData == nil {
		log.Warn().Msg("ws conn param get failed")
		return
	}

	var strList []string
	if err := json.Unmarshal(message.Bytes(), &strList); err != nil {
		h.kickConn(socket, "invalid request format")
		return
	}
	if len(strList) != 2 {
		h.kickConn(socket, "invalid request format")
		return
	}

	// TODO timeout here
	ctx := context.Background()

	resp, err := HandleRequest(ctx, h, socket, clientData, strList[0], strList[1])
	if err == nil {
		if err := socket.WriteMessage(message.Opcode, resp); err == nil {
			log.Info().
				Str("cmd", strList[0]).
				Str("resp", string(resp)).
				Msg("response cmd ok")
		} else {
			log.Err(err).Msg("on msg: write msg failed")
		}
	} else {
		log.Err(err).Msg("handle request failed")

		var wsResp = WsResponse{
			Cmd:      strList[0],
			Ok:       false,
			ErrorMsg: err.Error(),
		}
		errResp, err := json.Marshal(wsResp)
		if err != nil {
			log.Debug().Err(err).Msg("marshal json failed")
			return
		}
		err = socket.WriteMessage(message.Opcode, errResp)
		if err != nil {
			log.Err(err).Msg("write msg failed")
		}
	}
	// tmp patch
	if clientData.CanClose() {
		socket.WriteClose(1000, []byte("done"))
	}
}

func (h *WsHandler) OnPing(socket *gws.Conn, payload []byte) {
	clientData := MustGetUserState(socket)
	log.Trace().Str("user", clientData.Pubkey).Msg("on ping")

	if err := socket.SetDeadline(time.Now().Add(PingInterval + PingWait)); err != nil {
		log.Err(err).Msg("Failed to set connection deadline")
	}

	// Send a Pong response.
	if err := socket.WritePong([]byte("pong")); err != nil {
		log.Err(err).Msg("Failed to send pong response")
	}

	/*
		ctx := context.Background()
		req := &SyncStateReq{}
		if resp, err := HandleSyncState(ctx, h, clientData, req); err == nil {
			var wsResp = WsResponse{
				Cmd:  CmdSyncState,
				Ok:   true,
				Data: resp,
			}
			respBuf, err := json.Marshal(wsResp)
			if err != nil {
				log.Err(err).Msg("response json marshal error")
				return
			}
			if err = socket.WriteMessage(gws.OpcodeText, respBuf); err != nil {
				log.Err(err).Msg("write msg failed")
			}
		}
	*/
}

func (h *WsHandler) OnPong(socket *gws.Conn, payload []byte) {
	log.Debug().Msg("on pong")
}

func (h *WsHandler) kickConn(socket *gws.Conn, reason string) {
	log.Debug().Str("reason", reason).Msg("kick client")
	socket.WriteClose(1000, []byte(reason))
}

func MustGetUserState(ws *gws.Conn) *UserState {
	if crReq, exist := ws.Session().Load(WsSessionKeyClientID); exist {
		return crReq.(*UserState)
	} else {
		panic("user state not in session storage")
	}
}
