# syntax=docker/dockerfile:1

FROM node:20-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.24-alpine AS build
ENV CGO_ENABLED=0 GOTOOLCHAIN=local
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist ./web/dist
RUN go build -trimpath -ldflags="-s -w" -o /out/fastanalytics ./cmd/fastanalytics

FROM alpine:3.20
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 fa && mkdir /data && chown fa /data
COPY --from=build /out/fastanalytics /usr/local/bin/fastanalytics
USER fa
ENV FA_DATA_DIR=/data FA_LISTEN=:8080
VOLUME /data
EXPOSE 8080
HEALTHCHECK --interval=15s --timeout=3s --start-period=20s --retries=3 \
  CMD wget -q --spider http://127.0.0.1:8080/healthz || exit 1
ENTRYPOINT ["fastanalytics"]
CMD ["serve"]
