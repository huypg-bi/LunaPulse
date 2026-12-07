FROM golang:alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ENV CGO_ENABLED=0
RUN go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
 && go build -trimpath -ldflags="-s -w" -o /out/seed ./cmd/seed

FROM alpine:latest
RUN apk add --no-cache ca-certificates && adduser -D -H app
COPY --from=build /out/api /out/seed /usr/local/bin/
USER app
ENV HOST=0.0.0.0 PORT=8080
EXPOSE 8080
# The API applies pending database migrations (embedded in the binary) on start.
HEALTHCHECK --interval=10s --timeout=5s --start-period=20s --start-interval=1s --retries=5 \
  CMD wget -qO /dev/null "http://127.0.0.1:${PORT}/api/health" || exit 1
CMD ["api"]
