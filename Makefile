.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara291-bin .

test:
	go vet ./...
	go test ./... -count=1 -v

demo:
	./bin/ara291 demo

grafico:
	./bin/ara291 grafico assets/grafico.svg

serve:
	./bin/ara291 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara291 grafico /tmp/ara291-grafico-check.svg
	diff assets/grafico.svg /tmp/ara291-grafico-check.svg
	./bin/ara291 demo > /dev/null
	./bin/ara291 analisar exemplo/uso.json > /dev/null

clean:
	rm -f bin/.ara291-bin
