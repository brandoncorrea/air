.PHONY: check

check:
	npm ci --no-audit --no-fund
	npm run --silent typecheck
	npm run --silent lint
	npm run --silent test -- --reporter=agent
	npm audit
	npm run --silent build -- --logLevel warn
