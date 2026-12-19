.PHONY: test snapshot docs docs-build

# vet, tests and vulnerability check (same as CI)
test:
	go vet ./...
	go test ./... -count=1
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

# build every archive, package and image goreleaser makes, without publishing
# (same as the CI snapshot job; needs goreleaser and Docker)
snapshot:
	goreleaser release --clean --snapshot --skip=publish

# serve the documentation with live reload at http://localhost:1313
# (needs Hugo extended and Go)
docs:
	hugo server --source docs

# build the documentation site into docs/public
docs-build:
	hugo --source docs --minify
