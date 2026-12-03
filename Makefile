.PHONY: check installdeps

check:
	go build ./...

installdeps:
	go mod download
