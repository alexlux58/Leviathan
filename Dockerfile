FROM node:24-alpine AS web
WORKDIR /src/web
COPY web/package*.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.27.3-alpine AS go
WORKDIR /src
COPY go.mod ./
COPY cmd/ cmd/
COPY internal/ internal/
RUN CGO_ENABLED=0 go build -trimpath -o /leviathan ./cmd/leviathan

FROM alpine:3.23
RUN addgroup -g 10001 leviathan && adduser -D -u 10001 -G leviathan leviathan
WORKDIR /app
COPY --from=go /leviathan /app/leviathan
COPY --from=web /src/web/dist/ /app/web/dist/
COPY testdata/ /app/testdata/
RUN mkdir /app/.data && chown leviathan:leviathan /app/.data
USER 10001:10001
# Loopback-only by design. The local Compose profile shares the API network namespace.
CMD ["/app/leviathan"]
