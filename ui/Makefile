.PHONY: check mutate mutate-all mutation-install image-check preview

# The ref make mutate compares with: fetch it first, or name another.
BASE ?= origin/master

check:
	npm ci --no-audit --no-fund
	npm run --silent typecheck
	npm run --silent lint
	node mutation/no-leftovers.ts
	npm run --silent test -- --reporter=agent
	npm audit
	npm run --silent build -- --logLevel warn
	npm run --silent e2e -- --reporter=dot

# Mutates the lines of src that your branch changes since its merge base with $(BASE), and the
# whole of each source file whose test changed. A survivor fails it (docs/standards/testing.md).
mutate: mutation-install
	node mutation/mutate.ts $(BASE)

# Mutates all of src, at each checkpoint.
mutate-all: mutation-install
	node mutation/mutate.ts --all

# Stryker lives in its own package so its known moderate advisories stay out of check's audit.
mutation-install:
	npm ci --no-audit --no-fund
	npm --prefix mutation ci --no-fund
	npm --prefix mutation audit --audit-level=high

# Builds and runs the image to test what it serves, so it needs Docker (DECISIONS.md, R17).
image-check:
	npm ci --no-audit --no-fund
	npm run --silent test:image -- --reporter=agent

# Builds the bake-off page into preview/dist (docs/standards/ui.md, Bake-offs).
preview:
	npm ci --no-audit --no-fund
	npm run --silent build:preview -- --logLevel warn
