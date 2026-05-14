# FIAP GS Helper — Makefile
# Requer: make (Git Bash: `winget install GnuWin32.Make` ou usar mingw32-make)

APP     = fiap-gs
MODULE  = github.com/andre-0303/fiap-gs
VERSION = v0.1.0
LDFLAGS = -ldflags="-s -w -X '$(MODULE)/cmd.Version=$(VERSION)'"

# ─── Build ────────────────────────────────────────────────────────────────────

build:
	go build $(LDFLAGS) -o $(APP) .

build-all: dist build-windows build-linux-amd64 build-linux-arm64 build-darwin-amd64 build-darwin-arm64

dist:
	mkdir -p dist

build-windows:
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build $(LDFLAGS) \
		-o dist/$(APP)_windows_amd64.exe .

build-linux-amd64:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build $(LDFLAGS) \
		-o dist/$(APP)_linux_amd64 .

build-linux-arm64:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build $(LDFLAGS) \
		-o dist/$(APP)_linux_arm64 .

build-darwin-amd64:
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) \
		-o dist/$(APP)_darwin_amd64 .

build-darwin-arm64:
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) \
		-o dist/$(APP)_darwin_arm64 .

# ─── Install ──────────────────────────────────────────────────────────────────

install:
	go install $(LDFLAGS) .

# ─── Test ─────────────────────────────────────────────────────────────────────

test:
	go test ./...

test-v:
	go test ./... -v

test-cover:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out

# ─── Clean ────────────────────────────────────────────────────────────────────

clean:
	rm -rf dist/ coverage.out $(APP) $(APP).exe

# ─── Version bump helper ──────────────────────────────────────────────────────

release:
	@echo "Current: $(VERSION)"
	@echo "Para liberar: edite VERSION no Makefile e rode 'make build-all'"

.PHONY: build build-all dist build-windows build-linux-amd64 build-linux-arm64 \
        build-darwin-amd64 build-darwin-arm64 install test test-v test-cover clean release
