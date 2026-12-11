BIN ?= omnix
GO ?= go
NPM ?= npm

.PHONY: all build web backend fmt vet test e2e clean help
.NOTPARALLEL:

all: build

build: web backend

web:
	cd web && (test -d node_modules || $(NPM) ci) && $(NPM) run build

backend:
	$(GO) build -o $(BIN) ./cmd/omnix

fmt:
	test -z "$$(gofmt -l .)"

vet:
	$(GO) vet ./...

test:
	$(GO) test ./...

e2e: web
	cd e2e && (test -d node_modules || $(NPM) ci) && $(NPM) test

clean:
	rm -f $(BIN)
	rm -rf web/dist

help:
	@echo "build    构建前端 (web/dist) 与后端 ($(BIN))"
	@echo "web      仅构建前端"
	@echo "backend  仅构建后端"
	@echo "fmt      检查 Go 格式"
	@echo "vet      go vet"
	@echo "test     go test ./..."
	@echo "e2e      Playwright 端到端测试（需已安装 Chromium）"
	@echo "clean    删除 $(BIN) 与 web/dist"
