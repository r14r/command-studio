# Command Studio – local Go and Nuxt UI application.
set shell := ["bash", "-cu"]

default:
    @just --list

next:
    @git pull --ff-only
    @just test

# Print the project version.
version:
    @cat VERSION

# Resolve Go module dependencies and create missing go.sum checksums.
bootstrap:
    go mod tidy

# Check the Go and Just toolchain.
doctor:
    go version
    just --version
    just --dump --dump-format json > /dev/null
    go env GOOS GOARCH CGO_ENABLED CC

# Validate the justfile and run Go checks without graphics dependencies.
ci: bootstrap check-source-tree check-repository
    just --dump --dump-format json > /dev/null
    go vet ./...
    go test ./...

# Build the web application.
build: build-web

# Compile the terminal-only application (no frontend build).
build-terminal: bootstrap
    mkdir -p dist
    go build -ldflags "-X main.buildVersion=$(cat VERSION)" -o dist/command-studio-terminal ./src/cmd/command-studio

# Run core tests without graphics dependencies.
test: bootstrap
    go test ./...

# Compatibility alias for core tests.
test-desktop: test

# Compatibility alias for full web checks.
ci-desktop: ci build-web

# Launch the embedded web Studio for a project.
studio root=".": build-web
    ./dist/command-studio serve --root {{quote(root)}}

# Launch the original terminal interface.
terminal root=".": build-terminal
    ./dist/command-studio-terminal terminal --root {{quote(root)}}

# Compatibility command matching the Adventskalender project.
studio-terminal root=".":
    just terminal {{quote(root)}}

# Install the native executable into /usr/local/bin.
install: build
    sudo mkdir -p /usr/local/bin
    sudo install -m 0755 dist/command-studio /usr/local/bin/command-studio
    sudo install -d -m 0700 -o "$(id -un)" /usr/local/var/command-studio
    @echo "Installed: /usr/local/bin/command-studio"

# Install the terminal-only executable alongside the desktop application.
install-terminal: build-terminal
    sudo mkdir -p /usr/local/bin
    sudo install -m 0755 dist/command-studio-terminal /usr/local/bin/command-studio-terminal
    @echo "Installed: /usr/local/bin/command-studio-terminal"

# Remove generated local binaries only.
clean:
    rm -rf dist src/webui/public

# Create external Studio configuration for a project.
migrate root=".": build-terminal
    ./dist/command-studio-terminal migrate --root {{quote(root)}}

# Synchronize the external Studio configuration.
studio-sync: build-terminal
    ./dist/command-studio-terminal sync

# Check the external Studio configuration.
studio-check: build-terminal
    ./dist/command-studio-terminal check

# Run integration tests with a real Just executable.
test-integration: bootstrap
    STUDIO_REQUIRE_JUST=1 go test -count=1 -run TestIntegration ./src/cmd/command-studio

# Build the web frontend and local Go server (no Fyne/CGO).
build-web: bootstrap
    @if test -L frontend/dist; then echo 'Removing stale frontend/dist symlink'; unlink frontend/dist; fi
    cd frontend && npm ci && npm test && npm run build
    rm -rf src/webui/public
    mkdir -p src/webui/public dist
    cp -R frontend/dist/. src/webui/public/
    CGO_ENABLED=0 go build -tags embedded_ui -ldflags "-X main.buildVersion=$(cat VERSION)" -o dist/command-studio ./src/cmd/command-studio

# Start the local web application.
web root="." port="8080": build-web
    ./dist/command-studio serve --root {{quote(root)}} --port {{port}}

# Install Jekyll documentation dependencies.
docs-bootstrap:
    cd docs && (bundle check || bundle install)

# Build the GitHub Pages documentation.
docs-build: docs-bootstrap
    cd docs && bundle exec jekyll build --strict_front_matter --destination _site
    cd docs && bundle exec ruby scripts/check-tables.rb

# Serve documentation locally.
docs-serve port="4000": docs-bootstrap
    cd docs && bundle exec jekyll serve --host 127.0.0.1 --port {{port}} --livereload --destination _site

# Generate real browser screenshots from isolated example projects.
docs-screenshots: build-web
    cd docs && npm ci
    node docs/scripts/screenshots.mjs

# Generate terminal GIF recordings from VHS tapes.
docs-vhs: build-web
    mkdir -p docs/assets/terminal
    just docs-vhs-record

# Record VHS tapes using an already built standalone binary.
docs-vhs-record:
    test -x dist/command-studio
    mkdir -p docs/assets/terminal
    for tape in docs/tapes/*.tape; do vhs "$tape" || exit 1; done

# Generate all media, then build the documentation.
docs-media: docs-screenshots docs-vhs docs-build

# Verify that the release serves assets with no external web directory.
test-standalone: build-web
    go test -tags embedded_ui ./src/webui -run TestEmbeddedFrontend -count=1

# Run frontend unit tests.
test-frontend:
    cd frontend && npm test

# Launch basic command and colored output examples.
demo-basic port="8080":
    just web examples {{quote(port)}}

# Launch sequential and parallel workflow examples.
demo-workflow port="8080":
    just web examples {{quote(port)}}

# Launch static and dynamic parameter examples.
demo-parameter port="8080":
    just web examples {{quote(port)}}

# Print a reusable ChatGPT prompt for generating project-specific Studio metadata.
prompt-studio:
    @go run ./src/cmd/command-studio --prompt

# Reject tracked symbolic links with absolute targets before packaging.
check-source-tree:
    @git ls-files -s | while IFS=$'\t' read -r metadata path; do if [[ "$metadata" == "120000 "* ]]; then target=$(git show ":$path") || exit 1; if [[ "$target" == /* ]]; then printf 'Absolute symlink in source tree: %s -> %s\n' "$path" "$target" >&2; exit 1; fi; fi; done

# Launch the installed AI administration interface.
admin:
    command-studio admin

# Inspect local AI runtime configuration.
ai-doctor:
    command-studio ai doctor

# Show downloaded and available models.
ai-models:
    command-studio ai models

# Launch mixed sequential and parallel command workflows.
demo-workflow-mixed port="8080":
    just web examples {{quote(port)}}

# Launch advanced multi-stage parallel workflow example.
demo-workflow-complex port="8080":
    just web examples {{quote(port)}}

# Build the experimental pure-Go LLM variant (Go 1.27+).
build-ai: build-web
    cp go.mod .embedded.mod
    cp go.sum .embedded.sum
    GOTOOLCHAIN=local go get -modfile=.embedded.mod github.com/townsendmerino/goinfer/decoder@v0.25.0 github.com/townsendmerino/goinfer/tokenizer@v0.25.0 github.com/townsendmerino/goinfer/chat@v0.25.0 github.com/townsendmerino/goinfer/constrain@v0.25.0
    CGO_ENABLED=0 GOTOOLCHAIN=local go build -modfile=.embedded.mod -tags embedded_ui,embedded_llm -ldflags "-X main.buildVersion=$(cat VERSION)" -o dist/command-studio ./src/cmd/command-studio

# Install the experimental pure-Go LLM variant.
install-ai: build-ai
    sudo install -d -m 0755 /usr/local/bin
    sudo install -m 0755 dist/command-studio /usr/local/bin/command-studio
    sudo install -d -m 0700 -o "$(id -un)" /usr/local/var/command-studio

# Check and test the experimental embedded provider.
test-ai: build-ai
    CGO_ENABLED=0 GOTOOLCHAIN=local go test -modfile=.embedded.mod -tags embedded_llm ./src/ai

# Launch all examples in one showcase project.
demo port="8080":
    just web examples {{quote(port)}}

# Show resolved shared model directories and their existence status.
shared-models-show:
    @go run ./src/cmd/shared-models show

# Create all missing shared model directories without sudo.
shared-models-init:
    @go run ./src/cmd/shared-models init

# Reject tracked runtime state and generated files.
check-repository:
    @bash scripts/check-repository.sh

# Format Go source files; run explicitly before reviewing the formatting diff.
format-go:
    @git ls-files -z '*.go' | xargs -0 gofmt -w

# Strict Go formatting gate (enable in mandatory CI after the baseline is clean).
format-go-check:
    @files="$(git ls-files -z '*.go' | xargs -0 gofmt -l)"; if [[ -n "$files" ]]; then printf '%s\n' "$files"; exit 1; fi

# Generate measurable baseline reports.
quality-baseline:
    @bash scripts/quality-baseline.sh

# Run race detection on hosts with a supported CGO toolchain.
test-race:
    CGO_ENABLED=1 go test -race ./...

# Frontend type-check baseline; does not modify package manifests.
typecheck-frontend:
    cd frontend && npm exec --yes --package=typescript@5.9.3 --package=vue-tsc@3.2.1 -- vue-tsc --noEmit

# Frontend formatting baseline; report only.
format-frontend-check:
    cd frontend && npm exec --yes --package=prettier@3.6.2 -- prettier --check 'src/**/*.{vue,ts,mjs}'

# Scan Go dependencies and source for reachable vulnerabilities.
test-security:
    go run golang.org/x/vuln/cmd/govulncheck@v1.1.4 ./...
    cd frontend && npm audit --audit-level=high

# Report duplicate code for subsequent consolidation.
check-duplicates:
    npm exec --yes --package=jscpd@4.0.5 -- jscpd --min-lines 8 --min-tokens 80 --reporters console src frontend/src

# Apply consistent formatting to frontend source files.
format-frontend:
    cd frontend && npm exec --yes --package=prettier@3.6.2 -- prettier --write 'src/**/*.{vue,ts,mjs}'
