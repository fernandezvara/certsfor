.PHONY: test docs docs-build

# vet, tests and vulnerability check (same as CI)
test:
	go vet ./...
	go test ./... -count=1
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

# serve the documentation with live reload at http://localhost:1313
# (needs Hugo extended and Go)
docs:
	hugo server --source docs

# build the documentation site into docs/public
docs-build:
	hugo --source docs --minify
