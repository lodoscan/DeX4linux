BINARY := dex4linux
PKG := ./cmd/dex4linux
LDFLAGS := -s -w

.PHONY: all linux windows install clean

all: linux windows

linux:
	mkdir -p dist
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o dist/$(BINARY)-linux-amd64 $(PKG)

windows:
	mkdir -p windows
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o windows/$(BINARY).exe $(PKG)

install: linux
	sudo install -Dm755 dist/$(BINARY)-linux-amd64 /usr/local/bin/$(BINARY)

clean:
	rm -rf dist windows/$(BINARY).exe
