package chat

import (
	"freefrom.space/nobot/chat"
	"freefrom.space/nobot/chat/room"
	"github.com/stretchr/testify/assert"
	"github.com/wagslane/go-tinytime"

	//"gopkg.in/go-playground/assert.v1"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestTimestamp(t *testing.T) {
	now := time.Now()
	t1 := now.Unix()
	t2 := now.UnixMilli()
	t3 := now.UnixNano()
	t4 := now.UnixMicro()
	//       1697088553
	// unix: 1697002301, milli: 1697002301218, nano: 1697002301218633000, micro: 1697002301218633
	t.Logf("unix: %d, milli: %d, nano: %d, micro: %d\n", t1, t2, t3, t4)
	ttNow1 := tinytime.New(uint32(now.Unix()))
	ttNow2, _ := tinytime.FromTime(now)
	ttNow3 := tinytime.Now()
	// all equal
	t.Logf("unix: %d, milli: %d, nano: %d\n", ttNow1, ttNow2, ttNow3)
}

func TestJwt2(t *testing.T) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":          "meet.freefrom.club",
		"iss":          "freefrom",
		"aud":          "freefrom_meet",
		"exp":          1,
		"maxOccupants": 10,
		"context": map[string]any{
			"user": map[string]any{
				"meetRoomRole": "1",
				"name":         "test",
				"avatar":       "https://meet.freefrom.club/images/avatar.png",
				"id":           "1224152344889458690",
			},
		},
		"room": "36878662955",
	})

	decodedSecret := MustDecodeBase64("MTIzZGY0MzU0MzI1c2FmZHNhZmRuYnJlczI0NTQzMWlndWh4Y3ZyeXNkYWdmc2RnZmRnZmRzdmh0cmo=")
	tokenString, err := token.SignedString(decodedSecret)
	if err != nil {
		t.Fatal(err)
	} else {
		t.Log(tokenString)
	}
}

func TestCheckRoomUserState(t *testing.T) {
	caller, callee := "alice", "bob"
	other1, other2, other3, other4 := "other1", "other2", "other3", "other4"

	assert.Equal(t, UrsCallerNotAvailable, CheckRoomUserState([]*chat.Room{
		{
			ID:      1,
			Caller:  caller,
			Callee:  callee,
			State:   room.StateStarted,
			EndedAt: nil,
		},
	}, caller, callee))
	assert.Equal(t, UrsAllOk, CheckRoomUserState([]*chat.Room{}, caller, callee))
	assert.Equal(t, UrsAllOk, CheckRoomUserState([]*chat.Room{
		{
			Caller: other1,
			Callee: other2,
			State:  room.StateStarted,
		},
	}, caller, callee))
	assert.Equal(t, UrsCallerNotAvailable, CheckRoomUserState([]*chat.Room{
		{
			Caller: caller,
			Callee: callee,
			State:  room.StateStarted,
		},
		{
			Caller: caller,
			Callee: other3,
			State:  room.StateStarted,
		},
	}, caller, callee))
	assert.Equal(t, UrsCallerNotAvailable, CheckRoomUserState([]*chat.Room{
		{
			Caller: caller,
			Callee: callee,
			State:  room.StateStarted,
		},
		{
			Caller: other3,
			Callee: other4,
			State:  room.StateStarted,
		},
	}, caller, callee))
	assert.Equal(t, UrsCallerNotAvailable, CheckRoomUserState([]*chat.Room{
		{
			Caller: caller,
			Callee: callee,
			State:  room.StateStarted,
		},
		{
			Caller: caller,
			Callee: other4,
			State:  room.StateStarted,
		},
	}, caller, callee))
}
