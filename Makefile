VERSION := 0.1.0
PLATFORM := $(shell go env GOOS)_$(shell go env GOARCH)
MIRROR ?= $(CURDIR)/.local-mirror
PACKAGE := local/dbackup/$(VERSION)/$(PLATFORM)/terraform-provider-dbackup_v$(VERSION)

.PHONY: build install generate test acceptance docs
build:
	go build -o terraform-provider-dbackup .

install:
	go build -ldflags "-X main.version=$(VERSION)" -o "$(MIRROR)/registry.terraform.io/$(PACKAGE)" .
	mkdir -p "$(MIRROR)/registry.opentofu.org/$(dir $(PACKAGE))"
	cp "$(MIRROR)/registry.terraform.io/$(PACKAGE)" "$(MIRROR)/registry.opentofu.org/$(PACKAGE)"

generate:
	go generate ./...

test:
	go vet ./...
	go test -race ./...

acceptance:
	python3 test/acceptance.py tofu
	python3 test/acceptance.py terraform

docs: install
	python3 scripts/reference.py "$(MIRROR)"
