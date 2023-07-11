package graph

//go:generate go run github.com/99designs/gqlgen generate

import (
	"freefrom.space/nobot/api"
	"freefrom.space/nobot/graph/model"
)

type Resolver struct {
	Handler *api.AppHandler
}

var todoList []*model.Todo
