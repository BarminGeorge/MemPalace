FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /app/server ./cmd/server

FROM alpine:3.20
WORKDIR /app
COPY --from=build /app/server ./server
COPY web ./web
COPY migrations ./migrations
EXPOSE 8080
ENV PORT=8080 WEB_DIR=web
CMD ["./server"]
