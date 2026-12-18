.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1612-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1612 demo
grafico:
	./bin/ara1612 grafico assets/grafico.svg
serve:
	./bin/ara1612 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1612 grafico /tmp/ara1612-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1612-grafico-check.svg
	./bin/ara1612 demo > /dev/null
	./bin/ara1612 calculate exemplo/input.json > /dev/null
clean:
	rm -f bin/.ara1612-bin
