package fsm

import (
	"github.com/asynkron/protoactor-go/actor"
	"github.com/rs/zerolog/log"
)

const (
	StateCreated   RoomState = "created"
	StateStarted   RoomState = "started"
	StateEnded     RoomState = "ended"
	StateRejected  RoomState = "rejected"
	StateCancelled RoomState = "cancelled"
	StateException RoomState = "exception"

	TriggerAccept        RoomAction = "accept"
	TriggerReject        RoomAction = "reject"
	TriggerEnd           RoomAction = "end"
	TriggerCancel        RoomAction = "start"
	TriggerError         RoomAction = "error"
	TriggerCallerTimeout RoomAction = "timeout"
)

type (
	RoomState  string
	RoomAction string

	RoomController struct {
		callerOnline bool
		calleeOnline bool
		state        RoomState
		actionLog    []RoomAction
	}

	RoomManagerActor struct {
	}

	CreateRoomParam struct {
		CalleePubKey string
	}
)

func NewRoomManagerProducer() actor.Actor {
	rma := &RoomManagerActor{}
	return rma
}

func NewRoomControllerProducer() actor.Actor {
	return &RoomController{}
}

func (r RoomManagerActor) Receive(c actor.Context) {
}

func (rc *RoomController) Receive(c actor.Context) {
	switch msg := c.Message().(type) {
	case *CreateRoomParam:
		log.Info().
			Str("callee", msg.CalleePubKey).
			Msg("create room")
		if c.Sender() != nil {
			if len(msg.CalleePubKey)%2 != 0 {
				c.Respond(true)
			} else {
				c.Respond(false)
			}
		}
	case *actor.Started:
		log.Info().Msg("started")
	case *actor.Stopping:
		log.Info().Msg("stopping")
	case *actor.Stopped:
		log.Info().Msg("stopped. no more msg will be received")
	case *actor.Restarting:
		log.Info().Msg("restarting")

	}
}

func NewRoomController() *RoomController {
	rc := &RoomController{
		state: StateCreated,
	}
	return rc
}

func (rc *RoomController) CreateRoom() {
}

func (rc *RoomController) AcceptRoom() {
}

func (rc *RoomController) Start() {
}

func (rc *RoomController) Reject(action RoomAction) {

}
