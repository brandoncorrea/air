.PHONY: check image-check

check:
	npm ci --no-audit --no-fund
	npm run --silent typecheck
	npm run --silent lint
	npm run --silent test -- --reporter=agent
	npm audit
	npm run --silent build -- --logLevel warn
	npm run --silent e2e -- --reporter=dot

# Builds and runs the image to test what it serves, so it needs Docker (DECISIONS.md, R17).
image-check:
	npm ci --no-audit --no-fund
	npm run --silent test:image -- --reporter=agent
