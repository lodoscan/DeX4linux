.PHONY: build build-windows install clean

build:
	go build -ldflags="-s -w" -o dex4linux ./cmd/dex4linux

build-windows:
	GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o windows/dex4linux.exe ./cmd/dex4linux

install: build
	sudo install -Dm755 dex4linux /usr/local/bin/dex4linux
	sudo install -Dm755 bin/dex /usr/local/bin/dex
	sudo install -Dm755 bin/dex-mirror /usr/local/bin/dex-mirror
	sudo install -Dm755 bin/dex-cast /usr/local/bin/dex-cast

clean:
	rm -f dex4linux windows/dex4linux.exe
