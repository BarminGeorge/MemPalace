FROM golang:1.26.5 AS build
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /out/mempalace ./cmd/yandex

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /out/mempalace /mempalace
USER 65532:65532
ENTRYPOINT ["/mempalace"]
