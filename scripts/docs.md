
```zsh
go run cmd/video_room/chat_main.go api \
  --db_url "postgresql://postgres:postgres@db.ccjehbluyfnt.ap-northeast-1.rds.amazonaws.com:5432/postgres?search_path=chat&connect_timeout=3" \
  --port 8052
```