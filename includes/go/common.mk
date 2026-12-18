#
# Copyright 2022-2023 The sacloud/makefile Authors
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#      http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
#

AUTHOR                  ?= The sacloud/makefile Authors
COPYRIGHT_YEAR          ?= 2023
COPYRIGHT_FILES         ?= $$(find . -name "*.go" -print | grep -v "/vendor/")
GO                      ?= go
DEFAULT_GOALS           ?= fmt set-license go-licenses-check goimports lint test
TEXTLINT_ACTION_VERSION ?= v0.1.0

.DEFAULT_GOAL = default

.PHONY: test
test:
	@echo "running 'go test'..."
	TF_ACC= SAKURACLOUD_APPEND_USER_AGENT="$(UNIT_TEST_UA)" go test -v $(TESTARGS) -timeout=30s ./...

.PHONY: testacc
testacc:
	@echo "running 'go test' with TESTACC=1..."
	TF_ACC=1 SAKURACLOUD_APPEND_USER_AGENT="$(ACC_TEST_UA)" go test -v $(TESTARGS) -timeout 240m ./...

.PHONY: dev-tools
dev-tools:
	mise install --locked

.PHONY: goimports
goimports: fmt
	@echo "running gosimports..."
	@mise exec -- gosimports -l -w .

.PHONY: fmt
fmt:
	@echo "running gofmt..."
	@find . -name '*.go' | grep -v vendor | xargs gofmt -s -w

.PHONY: godoc
godoc:
	godoc -http=localhost:6060

.PHONY: lint
lint: lint-go lint-text lint-action

.PHONY: lint-go
lint-go:
	@echo "running golanci-lint..."
	@mise exec -- golangci-lint run --fix ./...

.PHONY: textlint lint-text
textlint: lint-text
lint-text:
	@echo "running textlint..."
	@docker run -t --rm -v $$PWD:/work -w /work ghcr.io/sacloud/textlint-action:$(TEXTLINT_ACTION_VERSION) .

.PHONY: lint-action
lint-action:
	@echo "running rhysd/actionlint..."
	@mise exec -- actionlint

.PHONY: set-license
set-license:
	@mise exec -- addlicense -l apache -c "$(AUTHOR)" -y "$(COPYRIGHT_YEAR)" -s=only $(COPYRIGHT_FILES)

.PHONY: go-licenses-check
go-licenses-check:
	@echo "running go-licenses..."
	@mise exec -- go-licenses check . --ignore github.com/segmentio/asm/,golang.org/x/sys/,golang.org/x/crypto/chacha20,github.com/klauspost/compress/s2,github.com/klauspost/crc32,github.com/klauspost/cpuid/v2,github.com/minio/crc64nvme
