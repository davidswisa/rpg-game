
ifeq ($(OS),Windows_NT)
	BIN := bin/go-game.exe
else
	BIN := bin/go-game
endif

# include environment variable
ifeq ($(MAKECMDGOALS), run)
$(info ************  RUN ************)
include ./hack/env/default.env
export
else ifeq ($(MAKECMDGOALS), test)
$(info ************  TEST ************)
include ./hack/env/unit.env
export
endif

build:
	rm -f $(BIN)
	go build -o $(BIN) .

run: build
	./$(BIN)

wasm:
	GOOS=js GOARCH=wasm go build -o web/go-game.wasm .
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" web/wasm_exec.js

test:
	go test -v ./...

tidy:
	go mod tidy

