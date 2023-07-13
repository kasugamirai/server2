# server

freefrom backend service

```shell
docker run --name dev-postgres -p 5432:5432 --restart always -v pgdata:/var/lib/postgresql/data -e POSTGRES_PASSWORD=postgres -d postgres
```
