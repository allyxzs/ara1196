.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1196-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1196 demo
grafico:
	./bin/ara1196 grafico assets/grafico.svg
serve:
	./bin/ara1196 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1196 grafico /tmp/ara1196-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1196-grafico-check.svg
	./bin/ara1196 demo > /dev/null
	./bin/ara1196 guide exemplo/guia.json > /dev/null
clean:
	rm -f bin/.ara1196-bin
