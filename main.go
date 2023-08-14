///usr/bin/true ; exec go run "$0" "$@"

package main

import (
	"freefrom.space/nobot/cmd/server"
)

func main() {
	server.Main()
}
