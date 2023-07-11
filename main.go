///usr/bin/true ; exec go run "$0" "$@"

package main

import (
	"embed"

	"freefrom.space/nobot/cmd/server"
)

//go:embed web
var swaggerFS embed.FS

func main() {
	server.Main(&swaggerFS)
}
