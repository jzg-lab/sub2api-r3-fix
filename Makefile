.PHONY: build build-backend build-frontend test test-backend test-frontend test-frontend-critical test-full test-e2e test-browser test-deploy

FRONTEND_CRITICAL_VITEST := \
	src/i18n/__tests__/localeKeyCompleteness.spec.ts \
	src/router/__tests__/guards.spec.ts \
	src/api/__tests__/client.spec.ts \
	src/api/__tests__/tokenRefresh.spec.ts \
	src/api/__tests__/keys.bulkUpdate.spec.ts \
	src/api/__tests__/modelPlaza.spec.ts \
	src/views/__tests__/ModelPlazaView.spec.ts \
	src/composables/__tests__/useModelWhitelist.spec.ts \
	src/components/account/__tests__/OpenAIReferralCell.spec.ts \
	src/components/account/__tests__/OpenAIReferralCell.transport.spec.ts \
	src/components/account/__tests__/OpenAIQuotaResetCell.spark_shadow.spec.ts \
	src/constants/__tests__/platforms.spec.ts \
	src/components/account/__tests__/credentialsBuilder.platformCatalog.spec.ts \
	src/components/account/__tests__/CNProviderQuotaCell.spec.ts \
	src/components/account/__tests__/CreateAccountModal.spec.ts \
	src/components/account/__tests__/EditAccountModal.spec.ts \
	src/components/account/__tests__/credentialsBuilder.spec.ts \
	src/components/account/__tests__/OpenCodeGoProtocolRulesEditor.spec.ts \
	src/components/keys/__tests__/BulkEditKeysModal.spec.ts \
	src/components/admin/user/__tests__/UserPlatformQuotaModal.spec.ts \
	src/views/user/__tests__/KeysView.spec.ts \
	src/api/__tests__/channelMonitorV2.spec.ts \
	src/views/auth/__tests__/AccountRecovery.spec.ts \
	src/views/auth/__tests__/LinuxDoCallbackView.spec.ts \
	src/views/auth/__tests__/WechatCallbackView.spec.ts \
	src/views/admin/__tests__/AdminCreditActions.spec.ts \
	src/views/user/__tests__/BatchImageGuideView.spec.ts \
	src/views/admin/orders/__tests__/AdminOrdersView.spec.ts \
	src/views/user/__tests__/UserOrdersView.actions.spec.ts \
	src/views/user/__tests__/PaymentView.spec.ts \
	src/views/user/__tests__/PaymentResultView.spec.ts \
	src/views/user/__tests__/ChannelStatusView.mode.spec.ts \
	src/components/user/profile/__tests__/ProfileInfoCard.spec.ts \
	src/components/user/profile/__tests__/ProfileIdentityBindingsSection.spec.ts \
	src/views/admin/__tests__/SettingsView.spec.ts \
	src/features/channel-monitor-v2/__tests__/RelayPulseMatrix.spec.ts \
	src/features/channel-monitor-v2/__tests__/FilterMultiSelect.spec.ts \
	src/features/channel-monitor-v2/__tests__/monitorFormat.spec.ts \
	src/features/channel-monitor-v2/__tests__/monitorZoom.spec.ts \
	src/components/admin/channel/__tests__/PricingEntryCard.modelDefaultPrice.spec.ts

# 一键编译前后端
build: build-backend build-frontend

# 编译后端（复用 backend/Makefile）
build-backend:
	@$(MAKE) -C backend build

# 编译前端（需要已安装依赖）
build-frontend:
	@pnpm --dir frontend run build

# 运行测试（后端 + 前端）
test: test-backend test-frontend

test-backend:
	@$(MAKE) -C backend test

test-frontend:
	@pnpm --dir frontend run lint:check
	@pnpm --dir frontend run typecheck
	@$(MAKE) test-frontend-critical

test-frontend-critical:
	@pnpm --dir frontend exec vitest run $(FRONTEND_CRITICAL_VITEST)

# Always provision disposable databases for the full suite and local E2E.
test-full test-e2e test-browser:
	@bash tools/test-with-services.sh $@

test-deploy:
	/bin/bash -n deploy/apple-container.sh
	/bin/bash deploy/tests/apple-container-test.sh
	/bin/sh deploy/tests/docker-compose-security-test.sh
	/bin/sh deploy/tests/docker-compose-gateway-env-test.sh
	/bin/sh deploy/tests/docker-runtime-resources-test.sh
	/bin/sh deploy/test-caddyfile-cache.sh
	python3 -m unittest discover -s deploy -p 'test_*.py'
	python3 -m unittest discover -s deploy/tests -p 'test_*.py'
	python3 -m unittest discover -s deploy/auth-browser/tests -p 'test_*.py'
	python3 -m unittest discover -s tools -p 'test_*.py'
	python3 -m unittest discover -s .github/release-tools -p 'test_*.py'
	node --test deploy/*.test.mjs deploy/auth-browser/tests/*.test.mjs deploy/codex-lb-cookie-pin/tools/*/*.test.mjs
