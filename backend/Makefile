.PHONY: build generate test test-unit test-integration test-integration-fast test-e2e

VERSION ?= $(shell ./scripts/resolve-version.sh)
LDFLAGS ?= -s -w -X main.Version=$(VERSION)

build:
	CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -trimpath -o bin/server ./cmd/server

generate:
	go generate ./ent
	go generate ./cmd/server

test: test-unit
	golangci-lint run ./...

test-unit:
	@test -n "$$SCOPED_ADMIN_TEST_DSN" || echo "未设置 SCOPED_ADMIN_TEST_DSN，跳过受限管理员、会员、签到和排行榜等数据库专项" >&2
	@test -n "$$ENTERPRISE_TEST_DSN" || echo "未设置 ENTERPRISE_TEST_DSN，跳过企业数据库专项" >&2
	@test -n "$$SUB2API_PROBE_TEST_SOCKET" || echo "未设置 SUB2API_PROBE_TEST_SOCKET，跳过探测、账号状态和迁移等数据库专项" >&2
	@test -n "$$PROMPT_AUDIT_TEST_POSTGRES_DSN" || echo "未设置 PROMPT_AUDIT_TEST_POSTGRES_DSN，跳过提示词审计 PostgreSQL 专项" >&2
	@test -n "$$PROMPT_AUDIT_TEST_REDIS_ADDR" || echo "未设置 PROMPT_AUDIT_TEST_REDIS_ADDR，跳过提示词审计 Redis 专项" >&2
	go test -tags=unit ./...

test-integration:
	go test -count=1 -tags=integration ./...

# 单测后补跑含 integration 构建标签的包，新建且未提交的测试也要包含。
test-integration-fast:
	@set -e; \
	files=$$(git grep --untracked -l -E '^//go:build[[:space:]].*integration' -- '*_test.go'); \
	packages=$$(printf '%s\n' "$$files" | sed 's|[^/]*$$||;s|^|./|' | sort -u); \
	test -n "$$packages"; \
	go test -count=1 -tags=integration $$packages

test-e2e:
	./scripts/e2e-test.sh

test-e2e-local:
	go test -tags=e2e -v -timeout=300s ./internal/integration/...
