# Hallen-Koordinaten-Werkzeug (nur macOS). Aufruf meist über das Root-Makefile:
# make geo | geo-test | hallen-koordinaten HALLEN=… | hallen-pruefen
GO ?= go

.PHONY: build test clean

build: bin/geo bin/apple_geocode

bin/apple_geocode: apple_geocode.swift
	@mkdir -p bin
	swiftc -O -suppress-warnings $< -o $@

bin/geo: $(wildcard *.go) go.mod go.sum
	$(GO) build -o $@ .

test:
	$(GO) vet ./...
	$(GO) test ./...

clean:
	rm -rf bin
