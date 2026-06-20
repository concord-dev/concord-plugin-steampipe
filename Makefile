BIN := bin/concord-plugin-steampipe
VERSION ?= v0.1.0
INSTALL_DIR := $(HOME)/.concord/plugins/steampipe/$(VERSION)

.PHONY: build install clean

build:
	go build -o $(BIN) ./cmd/concord-plugin-steampipe

install: build
	mkdir -p $(INSTALL_DIR)
	cp $(BIN) $(INSTALL_DIR)/concord-plugin-steampipe

clean:
	rm -rf bin
