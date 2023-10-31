docker container stop chat-api-prod && docker container rm chat-api-prod
docker run --name chat-api-prod -d -p 8052:8050 --restart always --platform linux/arm64 chat:1.0.2 -- api --db_url "postgresql://postgres:postgres@db.ccjehbluyfnt.ap-northeast-1.rds.amazonaws.com:5432/postgres?search_path=chat&connect_timeout=3"
