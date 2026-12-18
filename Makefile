.PHONY: test docs docs-serve

# all the Go tests
test:
	go vet ./...
	go test ./... -count=1

# build the documentation site into docs/public (needs Hugo extended and Go)
docs:
	hugo --source docs --minify

# serve the documentation with live reload at http://localhost:1313
docs-serve:
	hugo server --source docs
