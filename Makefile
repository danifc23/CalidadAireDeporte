.PHONY: check installdeps

check:
	gofmt -e -l ./dominio >/dev/null

installdeps:
	go mod download
