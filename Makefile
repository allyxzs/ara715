.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara715-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara715 demo

grafico:
	./bin/ara715 grafico assets/grafico.svg

serve:
	./bin/ara715 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara715 grafico /tmp/ara715-grafico-check.svg
	diff assets/grafico.svg /tmp/ara715-grafico-check.svg
	./bin/ara715 demo > /dev/null
	./bin/ara715 analisar exemplo/app.log > /dev/null

clean:
	rm -f bin/.ara715-bin
