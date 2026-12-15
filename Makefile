.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara529-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara529 demo

grafico:
	./bin/ara529 grafico assets/grafico.svg

serve:
	./bin/ara529 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara529 grafico /tmp/ara529-grafico-check.svg
	diff assets/grafico.svg /tmp/ara529-grafico-check.svg
	./bin/ara529 demo > /dev/null
	./bin/ara529 analisar exemplo/treino-exemplo.json > /dev/null

clean:
	rm -f bin/.ara529-bin
