FROM golang:1.26.3-bookworm

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOPROXY=https://goproxy.cn,direct \
    GOSUMDB=sum.golang.google.cn

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /app/moldlineage ./cmd/moldlineage

WORKDIR /data
ENTRYPOINT ["/app/moldlineage"]
CMD ["--smoke-test"]
