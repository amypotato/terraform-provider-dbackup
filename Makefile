VERSION := 0.1.0
PLATFORM := $(shell go env GOOS)_$(shell go env GOARCH)
EXE := $(shell go env GOEXE)
MIRROR ?= $(CURDIR)/.local-mirror
PACKAGE := local/dbackup/$(VERSION)/$(PLATFORM)/terraform-provider-dbackup_v$(VERSION)$(EXE)

.PHONY: build install generate test acceptance test-upgrade docs lint vulncheck snapshot smoke
build:
	go build -o terraform-provider-dbackup$(EXE) .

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

test-upgrade:
	python3 test/acceptance.py tofu --upgrade
	python3 test/acceptance.py terraform --upgrade

docs: install
	python3 scripts/reference.py "$(MIRROR)"

lint:
	golangci-lint run --build-tags smoke ./...
	go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12

vulncheck:
	go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 -test -tags smoke ./...

snapshot:
	PROVIDER_NAMESPACE=local goreleaser release --snapshot --clean
	python3 test/packages.py

smoke:
	go test -tags smoke -count 1 -v ./test/smoke

.PHONY: coverage
coverage:
	go test -coverprofile=coverage.out ./internal/client ./internal/provider
	go tool cover -func=coverage.out > coverage.txt
	go tool cover -html=coverage.out -o coverage.html
	tail -1 coverage.txt
