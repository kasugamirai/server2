package chat

import (
	"testing"
	"time"
)

func TestBuildDailyRoom(t *testing.T) {
	et := time.Now().Add(time.Minute * 3)
	res, err := BuildDailyRoom(nil, "", "", et)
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
