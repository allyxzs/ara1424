.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1424-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1424 demo
grafico:
	./bin/ara1424 grafico assets/grafico.svg
serve:
	./bin/ara1424 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1424 grafico /tmp/ara1424-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1424-grafico-check.svg
	./bin/ara1424 demo > /dev/null
	./bin/ara1424 assist exemplo/assist.json > /dev/null
clean:
	rm -f bin/.ara1424-bin
