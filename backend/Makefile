.PHONY: build generate test test-unit test-integration test-integration-fast test-e2e test-e2e-local test-e2e-live test-extended test-cookie-pin test-browser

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

test-e2e test-e2e-local:
	go test -tags=e2e -count=1 -v -timeout=6m ./internal/integration

test-browser:
	go test -tags=e2e,browser -count=1 -v -timeout=6m -run '^TestBrowser$$' ./internal/integration

# Opt-in only. This can consume paid model quota.
test-e2e-live:
	go test -tags=e2e_live -count=1 -v -timeout=45m ./internal/integration

test-extended: test-cookie-pin
	go test -tags=mcp_go_client_oauth -count=1 -run '^TestMCPOAuthOfficialGoSDKInteroperability$$' ./internal/server/routes
	SOAK_DURATION=2s SOAK_PACE_MS=15ms SOAK_OUT= go test -tags=soak -count=1 -run '^TestSoakCanaryCodexSession$$' ./internal/service
	command -v nginx
	go test -race -count=1 -run '^TestLiveHandoffThroughNginx$$' ./internal/server

test-cookie-pin:
	@set -eu; tmp=$$(mktemp -d /tmp/sub2api-pin.XXXXXXXX); trap 'rm -rf "$$tmp"' EXIT; \
	(cd ../deploy/codex-lb-cookie-pin && go test -count=1 ./... && \
		go build -trimpath -o "$$tmp/cookiepin" ./cmd/cookiepin && \
		go run ./tools/testhost -plugin "$$tmp/cookiepin" -mock); \
	SUB2API_TEST_EVIDENCE_BINARY="$$tmp/cookiepin" \
	SUB2API_TEST_RESCUE_PLUGIN_BINARY="$$tmp/cookiepin" \
	SUB2API_TEST_HEALTH_PLUGIN_BINARY="$$tmp/cookiepin" \
	go test -count=1 -v ./internal/service -run '^Test(PluginHealthNativeStreamSurvivesTimeout|PluginRescuePauseLocalRuntime|PluginEvidenceCandidateProcess)$$'
