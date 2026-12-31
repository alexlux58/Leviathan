GO := $(if $(wildcard .tools/go/bin/go),$(CURDIR)/.tools/go/bin/go,go)
export GOCACHE := $(CURDIR)/.cache/go-build

.PHONY: check test fuzz benchmark web build run
check: test web

test:
	$(GO) vet ./...
	$(GO) test -race -count=1 ./...

fuzz:
	$(GO) test ./internal/marketdata -run='^$$' -fuzz=FuzzParse -fuzztime=3s -parallel=2

benchmark:
	$(GO) test ./internal/simulation -run='^$$' -bench=BenchmarkReplay240 -benchmem -count=3

web:
	cd web && npm test && npm run build

build:
	mkdir -p bin
	$(GO) build -trimpath -o bin/leviathan ./cmd/leviathan

run: build
	./bin/leviathan

# Local synthetic exercise. Pass whole integers, e.g. make lab LIMIT=184000.
.PHONY: lab
lab:
	@/bin/bash -o pipefail -c '"$(GO)" run ./cmd/eventlab -simulate -max-order-cents "$${LIMIT:-250000}" -slippage-bps "$${SLIPPAGE:-3}" | python3 scripts/lab_report.py'

.PHONY: stage-lab
stage-lab:
	@mkdir -p bin
	$(GO) build -trimpath -o bin/eventlab ./cmd/eventlab
	ANSIBLE_LOCAL_TEMP="$(CURDIR)/.cache/ansible" ANSIBLE_REMOTE_TEMP="$(CURDIR)/.cache/ansible-remote" ansible-playbook -i localhost, infrastructure/ansible/replay.yml
	@cd .cache/replay-node && /bin/bash -o pipefail -c './eventlab -simulate | python3 lab_report.py'
