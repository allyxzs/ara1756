.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1756-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1756 demo
grafico:
	./bin/ara1756 grafico assets/grafico.svg
serve:
	./bin/ara1756 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1756 grafico /tmp/ara1756-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1756-grafico-check.svg
	./bin/ara1756 demo > /dev/null
	./bin/ara1756 plan exemplo/skating.json > /dev/null
clean:
	rm -f bin/.ara1756-bin
