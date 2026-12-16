.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara836-bin .

test:
	go vet ./...
	go test ./... -count=1 -v

demo:
	./bin/ara836 demo

grafico:
	./bin/ara836 grafico assets/grafico.svg

serve:
	./bin/ara836 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara836 grafico /tmp/ara836-grafico-check.svg
	diff assets/grafico.svg /tmp/ara836-grafico-check.svg
	./bin/ara836 demo > /dev/null
	./bin/ara836 sprite exemplo/conjunto-demo.json /tmp/ara836-sprite.svg

clean:
	rm -f bin/.ara836-bin
