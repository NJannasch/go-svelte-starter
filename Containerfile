FROM docker.io/library/node:22-bookworm-slim AS web
WORKDIR /src/frontend
COPY frontend/package.json ./
RUN npm install --no-audit --no-fund
COPY frontend/ ./
RUN npm run format:check && npm test && npm run build

FROM docker.io/library/golang:1.24-bookworm AS build
WORKDIR /src
COPY go.mod ./
COPY . .
COPY --from=web /src/internal/webui/assets ./internal/webui/assets
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/app ./cmd/app

FROM build AS test
RUN test -z "$(gofmt -l cmd internal)" \
    && go vet ./... \
    && go test -race -count=1 ./...

FROM scratch AS runtime
COPY --from=build /out/app /app
EXPOSE 8080
ENTRYPOINT ["/app"]
