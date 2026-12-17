.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1388-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1388 demo
grafico:
	./bin/ara1388 grafico assets/grafico.svg
serve:
	./bin/ara1388 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1388 grafico grafico-check.svg
	diff assets/grafico.svg grafico-check.svg
	rm -f grafico-check.svg
	./bin/ara1388 demo > /dev/null
	./bin/ara1388 explore exemplo/marcos.json > /dev/null
clean:
	rm -f bin/.ara1388-bin
