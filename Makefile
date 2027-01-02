# Build the commands by default
.DEFAULT_GOAL := all

# Executables
GO ?= $(shell which go 2>/dev/null)
CURL ?= $(shell which curl 2>/dev/null)

# Modules come from go.mod, not a go.work in a parent directory. To use the
# workspace: make GOWORK=
GOWORK ?= off
export GOWORK

# Set OS and Architecture
ARCH ?= $(shell arch | tr A-Z a-z | sed 's/x86_64/amd64/' | sed 's/i386/amd64/' | sed 's/aarch64/arm64/')
OS ?= $(shell uname | tr A-Z a-z)

# Locations
BUILD_DIR ?= build
CMD_DIR := $(wildcard cmd/*)

# FFmpeg and the other libraries are from the go-media release which go.mod has.
# FFMPEG_LICENSE is gpl, with x264 and x265, or lgpl. The folder has the version in
# its name, so that changing it downloads the libraries, and builds with them
FFMPEG_LICENSE ?= gpl
GOMEDIA_VERSION ?= $(shell sed -n 's|^.*github.com/mutablelogic/go-media v\([^ ]*\).*$$|\1|p' go.mod)
GOMEDIA_NAME = go-media-$(GOMEDIA_VERSION)-$(FFMPEG_LICENSE)-$(OS)-$(ARCH)
GOMEDIA_URL = https://github.com/mutablelogic/go-media/releases/download/v$(GOMEDIA_VERSION)/$(GOMEDIA_NAME).tar.gz

# Set PREFIX to use libraries which are somewhere else, such as go-media's
# build/install, rather than download them
PREFIX ?= $(BUILD_DIR)/$(GOMEDIA_NAME)
override PREFIX := $(abspath $(PREFIX))
LIBRARIES := $(PREFIX)/lib/pkgconfig/libavcodec.pc

# Set cgo flags, for the targets which link with the libraries. Go's build cache doesn't
# notice when the libraries change, so a flag has a checksum of where and what they are
comma := ,
CGO_LIBRARIES = $(shell (echo "$(PREFIX)"; cat "$(PREFIX)"/lib/pkgconfig/*.pc) | cksum | cut -d' ' -f1)
CGO_ENV = PKG_CONFIG_PATH="$(PREFIX)/lib/pkgconfig$${PKG_CONFIG_PATH:+:$$PKG_CONFIG_PATH}" \
	CGO_CPPFLAGS="-DGO_MEDIA_LIBRARIES=$(CGO_LIBRARIES) $$CGO_CPPFLAGS" \
	CGO_LDFLAGS_ALLOW="-(W|D|l:).*" \
	CGO_LDFLAGS="-lstdc++$(if $(filter darwin,$(OS)), -Wl$(comma)-no_warn_duplicate_libraries) $$CGO_LDFLAGS"

# Set test flags, such as -v, or -run
TEST_FLAGS ?=

# Set build flags
VERSION_PKG = github.com/mutablelogic/go-server/pkg/version
BUILD_LD_FLAGS += -X $(VERSION_PKG).GitTag=$(shell git describe --tags --always)
BUILD_LD_FLAGS += -X $(VERSION_PKG).GitBranch=$(shell git name-rev HEAD --name-only --always)
BUILD_LD_FLAGS += -X $(VERSION_PKG).BuildDate=$(shell date -u +%Y-%m-%dT%H:%M:%SZ)
BUILD_FLAGS = -ldflags "-s -w $(BUILD_LD_FLAGS)"

###############################################################################
# ALL

.PHONY: all
all: build

###############################################################################
# BUILD

# Build the commands in the cmd directory
.PHONY: build
build: $(CMD_DIR)

.PHONY: $(CMD_DIR)
$(CMD_DIR): go-dep $(LIBRARIES)
	@echo Build $(notdir $@)
	@$(CGO_ENV) $(GO) build $(BUILD_FLAGS) -o $(BUILD_DIR)/$(notdir $@) ./$@

# Build the command without the server, which needs no libraries
.PHONY: client
client: go-dep
	@echo Build gomediaserver client
	@CGO_ENABLED=0 $(GO) build $(BUILD_FLAGS) -tags client -o $(BUILD_DIR)/client/gomediaserver ./cmd/gomediaserver

###############################################################################
# LIBRARIES

# Download the libraries
.PHONY: libraries
libraries: $(LIBRARIES)

# Unpacked in a temporary folder, so PREFIX is only there when it's complete
$(LIBRARIES):
	@test -n "$(CURL)" || (echo "Missing curl binary" && exit 1)
	@test "$(PREFIX)" = "$(abspath $(BUILD_DIR)/$(GOMEDIA_NAME))" && test ! -e "$(PREFIX)" || \
		(echo "No libraries in $(PREFIX)" && exit 1)
	@echo Download $(GOMEDIA_NAME)
	@$(CURL) -fsSLI --retry 3 -o /dev/null "$(GOMEDIA_URL)" || (echo "Can't find $(GOMEDIA_URL)" && exit 1)
	@install -d "$(BUILD_DIR)"
	@tmp=$$(mktemp -d "$(BUILD_DIR)/download.XXXXXX") && chmod 755 "$$tmp" && \
		$(CURL) -fsSL --retry 3 "$(GOMEDIA_URL)" | tar -xzf - -C "$$tmp" && \
		test -f "$$tmp/lib/pkgconfig/libavcodec.pc" && mv "$$tmp" "$(PREFIX)" || \
		(echo "Can't download $(GOMEDIA_URL)" && exit 1)

# Install the packages which the libraries link with, from Homebrew or Debian
.PHONY: packages
packages: $(LIBRARIES)
ifeq ($(OS),darwin)
	@HOMEBREW_NO_AUTO_UPDATE=1 brew bundle --no-upgrade --file "$(PREFIX)/Brewfile"
else
	@$(if $(filter-out 0,$(shell id -u)),sudo )apt-get install -y $$(cat "$(PREFIX)/debian-packages.txt")
endif

###############################################################################
# TEST

.PHONY: test
test: vet unit-test client

.PHONY: vet
vet: go-dep $(LIBRARIES)
	@echo Vet
	@$(CGO_ENV) $(GO) vet ./...

.PHONY: unit-test
unit-test: go-dep $(LIBRARIES)
	@echo Unit Tests
	@$(CGO_ENV) $(GO) test -race $(TEST_FLAGS) ./...

###############################################################################
# DEPENDENCIES

.PHONY: tidy
tidy: go-dep
	@echo Tidy
	@$(GO) mod tidy

.PHONY: go-dep
go-dep:
	@test -f "$(GO)" && test -x "$(GO)" || (echo "Missing go binary" && exit 1)
