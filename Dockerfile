FROM node:24-alpine AS web
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.24-alpine AS server
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /bombz ./cmd/server

FROM scratch
COPY --from=server /bombz /bombz
COPY --from=web /web/dist /web
ENV PORT=5555 STATIC_DIR=/web
USER 65534
EXPOSE 5555
ENTRYPOINT ["/bombz"]
