FROM node:22-alpine AS frontend
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build

FROM golang:1.26.12-alpine AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ryevo ./cmd/ryevo

FROM scratch
WORKDIR /app
COPY --from=backend /out/ryevo /app/ryevo
COPY --from=backend /src/internal/games/chessgame/LICENSE.chess /app/licenses/chess.txt
COPY --from=backend /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=frontend /src/web/dist/ /app/web/
ENV RYEVO_ENV=production \
    RYEVO_STATIC_DIR=/app/web
USER 65532:65532
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 CMD ["/app/ryevo", "healthcheck"]
ENTRYPOINT ["/app/ryevo"]
