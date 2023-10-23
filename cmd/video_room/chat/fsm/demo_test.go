package fsm

import (
	"testing"

	"github.com/asynkron/protoactor-go/actor"
)

func TestNewRoomController(t *testing.T) {
	system := actor.NewActorSystem()
	props := actor.PropsFromProducer(func() actor.Actor { return &RoomController{} })
	pid := system.Root.Spawn(props)
	system.Root.Send(pid, &CreateRoomParam{CalleePubKey: "Roger"})
}
