version := `git describe --tags --always --dirty 2>/dev/null || echo dev`
prefix := env_var_or_default("PREFIX", env_var("HOME") + "/.local")

build:
    go build -ldflags "-X github.com/carlosprados/mdlive/cmd.Version={{version}}" -o mdlive .

check:
    test -z "$(gofmt -l .)" || (gofmt -l . && exit 1)
    go vet ./...
    go test ./...

install: build
    install -Dm755 mdlive {{prefix}}/bin/mdlive
    @echo "installed {{prefix}}/bin/mdlive ({{version}})"
