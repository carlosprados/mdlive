version := `git describe --tags --always --dirty 2>/dev/null || echo dev`
prefix := env_var_or_default("PREFIX", env_var("HOME") + "/.local")

build:
    go build -ldflags "-X github.com/carlosprados/mdlive/cmd.Version={{version}}" -o mdlive .

check:
    test -z "$(gofmt -l .)" || (gofmt -l . && exit 1)
    go vet ./...
    go test ./...

# The binary into $PREFIX/bin (default ~/.local/bin), and the agent skill
# from that same binary, so the two never drift apart.
install: build
    install -Dm755 mdlive {{prefix}}/bin/mdlive
    {{prefix}}/bin/mdlive skill install --force
    @echo "installed {{prefix}}/bin/mdlive ({{version}})"

# The owner's machine: ~/Dropbox/Charlie/bin, synced to his other machines.
# Run after every release, from the tagged commit.
install-charlie:
    PREFIX=$HOME/Dropbox/Charlie just install

# Re-fetch the vendored libraries from npm at the versions in
# internal/assets/assets.go, and rewrite their checksums.
vendor:
    #!/usr/bin/env bash
    set -euo pipefail
    v=internal/assets/vendor; t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
    for spec in vega@6.4.0:vega vega-lite@6.4.3:vega-lite vega-embed@7.4.0:vega-embed mermaid@12.3.0:mermaid; do
        pkg=${spec%%:*}; name=${spec##*:}; ver=${pkg##*@}
        (cd "$t" && npm pack "$pkg" --silent >/dev/null && mkdir "$name" && tar xzf "$name-$ver.tgz" -C "$name")
        dist=build; [ "$name" = mermaid ] && dist=dist
        cp "$t/$name/package/$dist/$name.min.js" "$v/$name-$ver.min.js"
        cp "$t/$name/package/LICENSE" "$v/licenses/$name.txt"
    done
    # VanJS ships only as an ES module: wrapped into a classic script that
    # sets window.van, it inlines and runs from file:// like the others.
    (cd "$t" && npm pack vanjs-core@1.6.2 --silent >/dev/null && mkdir van && tar xzf vanjs-core-1.6.2.tgz -C van)
    { echo '(() => {'; sed 's/^export default {/window.van = {/' "$t/van/package/src/van.js"; echo '})();'; } > "$v/van-1.6.2.js"
    cp "$t/van/package/LICENSE" "$v/licenses/van.txt"
    (cd "$t" && npm pack plotly.js-gl3d-dist-min@4.3.0 --silent >/dev/null && mkdir plotly && tar xzf plotly.js-gl3d-dist-min-4.3.0.tgz -C plotly)
    cp "$t/plotly/package/plotly-gl3d.min.js" "$v/plotly-gl3d-4.3.0.min.js"
    cp "$t/plotly/package/LICENSE" "$v/licenses/plotly.txt"
    (cd "$v" && sha256sum *.js > SHA256SUMS && cat SHA256SUMS)

# Every page in testdata/traps must fail, with the message its first line
# expects; the fixtures in testdata must build clean, and themed.md with the
# test theme in testdata/theme.
traps: build
    #!/usr/bin/env bash
    set -uo pipefail
    fail=0
    for f in testdata/*.md examples/*/*.md; do
        if ! out=$(./mdlive build "$f" --brand none -o /dev/null 2>&1); then
            echo "FAIL $f did not build:"; echo "$out"; fail=1
        else
            echo "ok   $f builds clean"
        fi
    done
    # The site theme mdlive's own tests dress pages in, dark and light.
    if ! out=$(./mdlive build testdata/themed.md --brand none --theme testdata/theme -o /dev/null 2>&1); then
        echo "FAIL testdata/themed.md did not build with testdata/theme:"; echo "$out"; fail=1
    else
        echo "ok   testdata/themed.md builds clean with testdata/theme"
    fi
    for f in testdata/traps/*.md; do
        want=$(sed -n 's/^<!-- expect: \(.*\) -->$/\1/p' "$f" | head -1)
        if out=$(./mdlive build "$f" --brand none -o /dev/null 2>&1); then
            echo "FAIL $f built; it must stop"; fail=1
        elif ! grep -qF -- "$want" <<<"$out"; then
            echo "FAIL $f stopped without \"$want\":"; echo "$out"; fail=1
        else
            echo "ok   $f stops: $want"
        fi
    done
    exit $fail
