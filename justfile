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

# Re-fetch the vendored libraries from npm at the versions in
# internal/assets/assets.go, and rewrite their checksums.
vendor:
    #!/usr/bin/env bash
    set -euo pipefail
    v=internal/assets/vendor; t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
    for spec in vega@6.4.0:vega vega-lite@6.4.3:vega-lite vega-embed@7.4.0:vega-embed; do
        pkg=${spec%%:*}; name=${spec##*:}; ver=${pkg##*@}
        (cd "$t" && npm pack "$pkg" --silent >/dev/null && mkdir "$name" && tar xzf "$name-$ver.tgz" -C "$name")
        cp "$t/$name/package/build/$name.min.js" "$v/$name-$ver.min.js"
        cp "$t/$name/package/LICENSE" "$v/licenses/$name.txt"
    done
    (cd "$v" && sha256sum *.js > SHA256SUMS && cat SHA256SUMS)
