FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /server ./cmd/server

FROM alpine:3.20
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata
COPY --from=build /server /app/server
COPY config.yaml /app/config.yaml
EXPOSE 8080
ENV CAD_DATABASE_HOST=mysql
ENV CAD_ALGORITHM_BASE_URL=http://python-algo:5000
ENV CAD_UPLOAD_PUBLIC_BASE=http://go-server:8080
CMD ["/app/server", "-config", "/app/config.yaml"]
