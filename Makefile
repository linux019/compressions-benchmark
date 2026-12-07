.PHONY: bench

bench:
	CGO_ENABLED=1 go test -run '^$$' -bench . -benchtime 1s -benchmem .
