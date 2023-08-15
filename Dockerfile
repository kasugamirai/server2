# syntax=docker/dockerfile:1
FROM --platform=linux/arm64/v8 golang:1.21.0-bullseye AS build

WORKDIR /workspace/app

# copy deps
COPY go.mod .
COPY go.sum .

# download deps
RUN go mod download

# build for docker cache
COPY cmd/cache/ ./cmd/cache/

RUN CGO_ENABLED=1 go build ./cmd/cache/build_cache_main.go

# static assets

COPY core/ ./core/
COPY eve/ ./eve/
COPY cmd/gen/ ./cmd/gen/
RUN go run cmd/gen/main.go eve
RUN go run cmd/gen/main.go core
COPY cmd/ogen/ ./cmd/ogen/
COPY ogent/ ./ogent/
RUN go run cmd/ogen/ogm.go -s vp

# source codes
COPY api/ ./api/
COPY base/ ./base/
COPY graph/ ./graph/
COPY mtt/ ./mtt/
COPY twt/ ./twt/
COPY cmd/internal/ ./cmd/internal/
COPY cmd/swiss/ ./cmd/swiss/

# build main package
RUN CGO_ENABLED=1 go build -o /go-app cmd/swiss/swiss.go
RUN strip /go-app

# https://github.com/GoogleContainerTools/distroless/blob/main/base/README.md
# static: 包含CA /etc/passwd /tmp目录 tzdata时区数据
# base-debian11: static的基础之上, glibc openssl, 使用libc/cgo的程序需要使用此版本
FROM --platform=linux/arm64/v8 gcr.io/distroless/base-debian11

WORKDIR /

#COPY --from=build /usr/share/zoneinfo/Asia/Tokyo /etc/localtime
COPY --from=build /go-app /go-app
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/go-app"]
