# OS & ARCH detection
OS := $(shell go env GOOS)
ARCH := $(shell go env GOARCH)
PREFIX ?= $(HOME)/.local
BINDIR := $(PREFIX)/bin

# Windows needs .exe
ifeq ($(OS),windows)
	EXT := .exe
else
	EXT :=
endif

init:
	go mod tidy

clean:
	rm -rf bin kv

build:
	mkdir -p kv
	GOOS=$(OS) GOARCH=$(ARCH) go build -o kv/kv$(EXT)
	GOOS=$(OS) GOARCH=$(ARCH) go build -o kv/kv-cli$(EXT) ./cli

install: clean build
	mv kv/kv$(EXT) $(BINDIR)/
	mv kv/kv-cli$(EXT) $(BINDIR)/
	@echo "Installed binaries to $(BINDIR)"
