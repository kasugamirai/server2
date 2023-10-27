# server

freefrom backend service


## 使用当前目录的Dockerfile构建一个名为swiss的镜像，并使用latest作为其标签
```shell
docker build -t swiss:latest .
docker build -t chat:latest -f chat.Dockerfile .
```
## 运行一个名为dev-postgres的容器实例，映射它的5432端口到主机的5432端口。
## 设置容器总是重新启动，并将数据持久化到名为pgdata的卷中。
## 同时，为PostgreSQL数据库设置了密码为'postgres'。
```shell
docker run --name dev-postgres -p 5432:5432 --restart always -v pgdata:/var/lib/postgresql/data -e POSTGRES_PASSWORD=postgres -d postgres
docker run --platform linux/arm64 --rm chat:latest -- api --db_url "postgresql://postgres:postgres@host.docker.internal:5432/postgres?search_path=chat&connect_timeout=3"
docker run --name chat-api-prod -d -p 8054:8050 --restart always --platform linux/arm64 chat:latest -- api --db_url "postgresql://postgres:postgres@host.docker.internal:5432/postgres?search_path=chat&connect_timeout=3"
```
## 在Mac arm上测试容器
## 在Mac的ARM架构上，测试刚刚构建的swiss镜像。
## 使用linux/amd64平台运行swiss镜像并执行api命令。
## 使用--rm确保容器结束后会被自动删除。
```shell
docker run --platform linux/amd64 --rm swiss:latest -- api
```
## dev hot reload
## 使用air工具进行开发热重载（hot reload）。
## -c选项表示加载.air-api.toml配置文件。
```shell
air -c .air-api.toml
```
