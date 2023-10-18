package chat

import (
	"freefrom.space/nobot/chat"
	"freefrom.space/nobot/chat/room"
	"github.com/stretchr/testify/assert"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestBuildDailyRoom(t *testing.T) {
	et := time.Now().Add(time.Minute * 3)
	res, err := BuildDailyRoom("", nil, "", "", et)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("room url: %s\n", res.Url)
}

func TestTimestamp(t *testing.T) {
	now := time.Now()
	t1 := now.Unix()
	t2 := now.UnixMilli()
	t3 := now.UnixMicro()
	t4 := now.UnixNano()
	//       1697088553
	// unix: 1697002301, milli: 1697002301218, micro: 1697002301218633, nano: 1697002301218633000
	// 1697002301
	// 1697002301218
	// 1697002301218633
	// 1697002301218633000
	t.Logf("unix: %d, milli: %d, micro: %d, nano: %d\n", t1, t2, t3, t4)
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
