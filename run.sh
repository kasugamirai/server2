#!/bin/bash

if [[ $# -eq 0 ]]; then
  arg=$(gum choose "fetch" "publish" "update-source" "mirror-rss-keys" "update-relays" "create-keys" \
    "list" \
    "follow" \
    "twitter" \
    "dev" "quit")
else
  arg=$1
fi

if [[ $arg == "quit" ]]; then
  exit
else
  exec go run cmd/toolkit/main.go rss "$arg"
fi
