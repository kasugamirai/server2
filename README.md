# server

freefrom backend service

```shell
docker run --name dev-postgres -p 5432:5432 --restart always -v pgdata:/var/lib/postgresql/data -e POSTGRES_PASSWORD=postgres -d postgres

# 在Mac arm上测试容器
docker run --platform linux/amd64 --rm swiss:latest -- api

# dev hot reload
air -c .air-api.toml
```
