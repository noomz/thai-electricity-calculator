.PHONY: help sync-data test test-go test-js fmt clean

help:
	@echo "Targets:"
	@echo "  sync-data   Copy canonical data/*.json into language sub-trees"
	@echo "  test        Run all language test suites"
	@echo "  test-go     Run Go tests"
	@echo "  test-js     Run JS tests"
	@echo "  fmt         Run language formatters"
	@echo "  clean       Remove build artefacts"

sync-data:
	cp data/*.json go/internal/data/
	cp data/*.json js/data/
	@echo "data synced → go/internal/data/, js/data/"

test: test-go test-js

test-go:
	cd go && go test ./...

test-js:
	cd js && node --test test/*.test.js

fmt:
	cd go && go fmt ./...

clean:
	rm -rf go/bin go/pkg js/node_modules dist build
