.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1992-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1992 demo
grafico:
	./bin/ara1992 grafico assets/grafico.svg
serve:
	./bin/ara1992 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1992 grafico /tmp/ara1992-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1992-grafico-check.svg
	./bin/ara1992 demo > /dev/null
	./bin/ara1992 convert exemplo/convert.json > /dev/null
clean:
	rm -f bin/.ara1992-bin
