BIN := bin/m82
TAGS := CEF150
export CGO_CFLAGS := -mmacosx-version-min=11.0
export CGO_LDFLAGS := -mmacosx-version-min=11.0

.PHONY: build prod runtime icon app run test vet clean

build:
	go build -tags $(TAGS) -ldflags "-X main.keychain=mock" -o $(BIN) .

prod:
	go build -tags $(TAGS) -trimpath -ldflags "-s -w" -o $(BIN) .

runtime:
	./scripts/runtime-macos.sh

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

clean:
	rm -rf bin
