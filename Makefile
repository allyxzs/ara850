.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara850-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara850 demo

grafico:
	./bin/ara850 grafico assets/grafico.svg

serve:
	./bin/ara850 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara850 grafico $${TMPDIR:-/tmp}/ara850-grafico-check.svg
	diff assets/grafico.svg $${TMPDIR:-/tmp}/ara850-grafico-check.svg
	./bin/ara850 demo > /dev/null
	./bin/ara850 pauta exemplo/pauta.json > /dev/null

clean:
	rm -f bin/.ara850-bin
