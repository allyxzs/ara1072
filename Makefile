.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1072-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1072 demo
grafico:
	./bin/ara1072 grafico assets/grafico.svg
serve:
	./bin/ara1072 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1072 grafico /tmp/ara1072-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1072-grafico-check.svg
	./bin/ara1072 demo > /dev/null
	./bin/ara1072 atlas exemplo/trechos.json > /dev/null
clean:
	rm -f bin/.ara1072-bin
