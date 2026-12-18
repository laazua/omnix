BIN ?= omnix
GO ?= go
NPM ?= npm

.PHONY: all build dev web backend ca-agent fmt vet test race bench fuzz e2e cloud-sandbox ca-sandbox clean help
.NOTPARALLEL:

all: build

build: web backend

web:
	cd web && (test -d node_modules || $(NPM) ci) && $(NPM) run build

backend:
	$(GO) build -o $(BIN) ./cmd/omnix

ca-agent:
	$(GO) build -o ca-agent ./cmd/ca-agent

dev:
	@cd web && (test -d node_modules || $(NPM) ci)
	@$(GO) run ./cmd/omnix & \
	pid=$$!; \
	trap 'kill $$pid 2>/dev/null; wait $$pid 2>/dev/null 2>&1; printf "\ndev 已停止\n"; exit 0' INT TERM; \
	cd web && $(NPM) run dev -- --host 0.0.0.0; \
	code=$$?; kill $$pid 2>/dev/null; wait $$pid 2>/dev/null 2>&1; exit $$code

fmt:
	test -z "$$(gofmt -l .)"

vet:
	$(GO) vet ./...

test:
	$(GO) test ./...

race:
	$(GO) test -race ./...

bench:
	$(GO) test -run '^$$' -bench . -benchmem ./internal/httpapi

fuzz:
	$(GO) test -run '^$$' -fuzz=FuzzCleanValidate -fuzztime=3s ./internal/httpapi
	$(GO) test -run '^$$' -fuzz=FuzzParseRegionsJSON -fuzztime=3s ./internal/httpapi
	$(GO) test -run '^$$' -fuzz=FuzzIsValidAmount -fuzztime=3s ./internal/httpapi
	$(GO) test -run '^$$' -fuzz=FuzzValidatePermissionCode -fuzztime=3s ./internal/domain

e2e: web
	cd e2e && (test -d node_modules || $(NPM) ci) && $(NPM) test

cloud-sandbox:
	@$(GO) run ./cmd/cloud-sandbox; code=$$?; [ $$code -eq 0 ] || [ $$code -eq 130 ] || [ $$code -eq 143 ] && exit 0; exit $$code

ca-sandbox:
	@bash scripts/ca-sandbox.sh

clean:
	rm -f $(BIN) ca-agent
	rm -rf web/dist

help:
	@echo "build    构建前端 (web/dist) 与后端 ($(BIN))"
	@echo "dev      启动开发环境：后端 :8000 + 前端 :5173"
	@echo "web      仅构建前端"
	@echo "backend  仅构建后端"
	@echo "ca-agent 构建内网 CA 签发代理"
	@echo "fmt      检查 Go 格式"
	@echo "vet      go vet"
	@echo "test     go test ./..."
	@echo "race     go test -race ./..."
	@echo "bench    go benchmark ./internal/httpapi"
	@echo "fuzz     go fuzz smoke（internal/httpapi、internal/domain）"
	@echo "e2e      Playwright 端到端测试（需已安装 Chromium）"
	@echo "cloud-sandbox  启动独立模拟云平台（阿里云/腾讯云/AWS）"
	@echo "ca-sandbox     本地联调：mTLS+CA agent 签发沙箱"
	@echo "clean    删除 $(BIN)/ca-agent 与 web/dist"
