.PHONY: check installdeps test

check:
	gofmt -e -l ./dominio >/dev/null

installdeps:
	go mod download

test:
	go test ./...
