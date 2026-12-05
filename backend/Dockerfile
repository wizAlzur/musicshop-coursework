FROM golang:1.26.2-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG SERVICE
RUN case "$SERVICE" in \
      identity|catalog|ordering|payment|gateway) target="./${SERVICE}" ;; \
      *) echo "unknown SERVICE" >&2; exit 1 ;; \
    esac && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /app "$target" && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /healthprobe ./cmd/healthprobe

FROM alpine:3.22 AS runtime
RUN apk add --no-cache ca-certificates && mkdir /certs && adduser -D -u 10001 app
COPY --from=build /app /app
COPY --from=build /healthprobe /healthprobe
USER 10001
ENTRYPOINT ["/app"]

FROM node:24-alpine AS frontend
WORKDIR /src
COPY --from=web_client package.json package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY --from=web_client *.html vite.config.mjs ./
COPY --from=web_client src ./src
RUN npm run build

FROM runtime AS gateway
COPY --from=frontend /src/dist /web
ENV WEB_ROOT=/web

FROM runtime AS app
