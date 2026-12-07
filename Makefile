BIN := bin/m82
TAGS := CEF150
ifeq ($(shell uname),Darwin)
export CGO_CFLAGS := -mmacosx-version-min=12.0
export CGO_LDFLAGS := -mmacosx-version-min=12.0
else
export CGO_ENABLED := 0
endif

.PHONY: build prod runtime icon app dist run test vet clean

build:
	go build -tags $(TAGS) -ldflags "-X main.keychain=mock" -o $(BIN) .

prod:
	go build -tags $(TAGS) -trimpath -ldflags "-s -w" -o $(BIN) .

runtime:
	./scripts/runtime.sh darwin arm64

icon:
	./scripts/icon-macos.sh $(ICON)

app: runtime prod
	./scripts/bundle-macos.sh

run: runtime build
	./scripts/bundle-macos.sh
	./bin/m82.app/Contents/MacOS/m82

test:
	go test -tags $(TAGS) ./internal/...

vet:
	go vet -tags $(TAGS) . ./internal/...

dist:
	./scripts/package.sh darwin arm64 $(or $(VERSION),0.0.0-dev)

clean:
	rm -rf bin dist
