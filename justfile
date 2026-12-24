# Command Studio – local Go and Nuxt UI application.
set shell := ["bash", "-cu"]

# ----------------------------------------------------------------------------
# Information
# ----------------------------------------------------------------------------

# List all recipes by topic.
[group('Information')]
default:
    @just --list --unsorted

# Print the project version.
[group('Information')]
version:
    @cat VERSION

# ----------------------------------------------------------------------------
# Setup
# ----------------------------------------------------------------------------

# Resolve Go module dependencies and create missing go.sum checksums.
[group('Setup')]
bootstrap:
    go mod tidy

# Check the Go and Just toolchain.
[group('Setup')]
doctor:
    go version
    just --version
    just --dump --dump-format json > /dev/null
    go env GOOS GOARCH CGO_ENABLED CC

# Install the native executable into /usr/local/bin.
[group('Setup')]
install: build
    sudo mkdir -p /usr/local/bin
    sudo install -m 0755 dist/command-studio /usr/local/bin/command-studio
    sudo install -d -m 0700 -o "$(id -un)" /usr/local/var/command-studio
    @echo "Installed: /usr/local/bin/command-studio"

# Install the terminal-only executable alongside the desktop application.
[group('Setup')]
install-terminal: build-terminal
    sudo mkdir -p /usr/local/bin
    sudo install -m 0755 dist/command-studio-terminal /usr/local/bin/command-studio-terminal
    @echo "Installed: /usr/local/bin/command-studio-terminal"

# ----------------------------------------------------------------------------
# Development
# ----------------------------------------------------------------------------

# Pull the latest changes and run the core tests.
[group('Development')]
next:
    @git pull --ff-only
    @just test

# Validate the justfile and run Go checks without graphics dependencies.
[group('Development')]
ci: bootstrap check-source-tree
    just --dump --dump-format json > /dev/null
    go vet ./...
    go test ./...

# Compatibility alias for full web checks.
[group('Development')]
ci-desktop: ci build-web

# Reject tracked symbolic links with absolute targets before packaging.
[group('Development')]
check-source-tree:
    @git ls-files -s | while IFS=$'\t' read -r metadata path; do if [[ "$metadata" == "120000 "* ]]; then target=$(git show ":$path") || exit 1; if [[ "$target" == /* ]]; then printf 'Absolute symlink in source tree: %s -> %s\n' "$path" "$target" >&2; exit 1; fi; fi; done

# Run core tests without graphics dependencies.
[group('Development')]
test: bootstrap
    go test ./...

# Compatibility alias for core tests.
[group('Development')]
test-desktop: test

# Run integration tests with a real Just executable.
[group('Development')]
test-integration: bootstrap
    STUDIO_REQUIRE_JUST=1 go test -count=1 -run TestIntegration ./src/cmd/command-studio

# Verify that the release serves assets with no external web directory.
[group('Development')]
test-standalone: build-web
    go test -tags embedded_ui ./src/webui -run TestEmbeddedFrontend -count=1

# Run frontend unit tests.
[group('Development')]
test-frontend:
    cd frontend && npm test

# ----------------------------------------------------------------------------
# Build
# ----------------------------------------------------------------------------

# Build the web application.
[group('Build')]
build: build-web

# Build the web frontend and local Go server (no Fyne/CGO).
[group('Build')]
build-web: bootstrap
    @if test -L frontend/dist; then echo 'Removing stale frontend/dist symlink'; unlink frontend/dist; fi
    cd frontend && if test -f package-lock.json; then npm ci; else npm install; fi && npm test && npm run build
    rm -rf src/webui/public
    mkdir -p src/webui/public dist
    cp -R frontend/dist/. src/webui/public/
    CGO_ENABLED=0 go build -tags embedded_ui -ldflags "-X main.buildVersion=$(cat VERSION)" -o dist/command-studio ./src/cmd/command-studio

# Compile the terminal-only application (no frontend build).
[group('Build')]
build-terminal: bootstrap
    mkdir -p dist
    go build -ldflags "-X main.buildVersion=$(cat VERSION)" -o dist/command-studio-terminal ./src/cmd/command-studio

# ----------------------------------------------------------------------------
# Application
# ----------------------------------------------------------------------------

# Launch the embedded web Studio for a project.
[group('Application')]
studio root=".": build-web
    ./dist/command-studio serve --root {{quote(root)}}

# Start the local web application.
[group('Application')]
web root="." port="8080": build-web
    ./dist/command-studio serve --root {{quote(root)}} --port {{port}}

# Launch the original terminal interface.
[group('Application')]
terminal root=".": build-terminal
    ./dist/command-studio-terminal terminal --root {{quote(root)}}

# Compatibility command matching the Adventskalender project.
[group('Application')]
studio-terminal root=".":
    just terminal {{quote(root)}}

# ----------------------------------------------------------------------------
# Configuration
# ----------------------------------------------------------------------------

# Create external Studio configuration for a project.
[group('Configuration')]
migrate root=".": build-terminal
    ./dist/command-studio-terminal migrate --root {{quote(root)}}

# Synchronize the external Studio configuration.
[group('Configuration')]
studio-sync: build-terminal
    ./dist/command-studio-terminal sync

# Check the external Studio configuration.
[group('Configuration')]
studio-check: build-terminal
    ./dist/command-studio-terminal check

# Print a reusable ChatGPT prompt for generating project-specific Studio metadata.
[group('Configuration')]
prompt-studio:
    @go run ./src/cmd/command-studio --prompt

# ----------------------------------------------------------------------------
# AI
# ----------------------------------------------------------------------------

# Launch the installed AI administration interface.
[group('AI')]
admin:
    command-studio admin

# Inspect local AI runtime configuration.
[group('AI')]
ai-doctor:
    command-studio ai doctor

# Show downloaded and available models.
[group('AI')]
ai-models:
    command-studio ai models

# Build the experimental pure-Go LLM variant (Go 1.27+).
[group('AI')]
build-ai: build-web
    cp go.mod .embedded.mod
    cp go.sum .embedded.sum
    GOTOOLCHAIN=local go get -modfile=.embedded.mod github.com/townsendmerino/goinfer/decoder@v0.25.0 github.com/townsendmerino/goinfer/tokenizer@v0.25.0 github.com/townsendmerino/goinfer/chat@v0.25.0 github.com/townsendmerino/goinfer/constrain@v0.25.0
    CGO_ENABLED=0 GOTOOLCHAIN=local go build -modfile=.embedded.mod -tags embedded_ui,embedded_llm -ldflags "-X main.buildVersion=$(cat VERSION)" -o dist/command-studio ./src/cmd/command-studio

# Install the experimental pure-Go LLM variant.
[group('AI')]
install-ai: build-ai
    sudo install -d -m 0755 /usr/local/bin
    sudo install -m 0755 dist/command-studio /usr/local/bin/command-studio
    sudo install -d -m 0700 -o "$(id -un)" /usr/local/var/command-studio

# Check and test the experimental embedded provider.
[group('AI')]
test-ai: build-ai
    CGO_ENABLED=0 GOTOOLCHAIN=local go test -modfile=.embedded.mod -tags embedded_llm ./src/ai

# Show resolved shared model directories and their existence status.
[group('AI')]
shared-models-show:
    @go run ./src/cmd/shared-models show

# Create all missing shared model directories without sudo.
[group('AI')]
shared-models-init:
    @go run ./src/cmd/shared-models init

# ----------------------------------------------------------------------------
# Jekyll
# ----------------------------------------------------------------------------

# Install Jekyll documentation dependencies.
[group('Jekyll')]
docs-bootstrap:
    cd docs && (bundle check || bundle install)

# Build the Jekyll site into docs/_site and check it.
[group('Jekyll')]
docs-build: docs-bootstrap
    cd docs && bundle exec jekyll build --strict_front_matter --destination _site
    cd docs && bundle exec ruby scripts/check-tables.rb

# Run the Jekyll site locally with live reload.
[group('Jekyll')]
docs-serve port="4000": docs-bootstrap
    cd docs && bundle exec jekyll serve --host 127.0.0.1 --port {{port}} --livereload --destination _site

# Remove the generated Jekyll site and caches.
[group('Jekyll')]
docs-clean: docs-bootstrap
    cd docs && bundle exec jekyll clean

# ----------------------------------------------------------------------------
# Documentation
# ----------------------------------------------------------------------------

# Generate real browser screenshots from isolated example projects.
[group('Documentation')]
docs-screenshots: build-web
    cd docs && npm install
    node docs/scripts/screenshots.mjs

# Record the showcase demos in the web UI using an already built binary.
[group('Documentation')]
docs-demos *names:
    test -x dist/command-studio
    cd docs && npm ci
    node docs/scripts/demos.mjs {{names}}

# Generate terminal GIF recordings from VHS tapes.
[group('Documentation')]
docs-vhs: build-web
    mkdir -p docs/assets/terminal
    just docs-vhs-record

# Record VHS tapes using an already built standalone binary.
[group('Documentation')]
docs-vhs-record:
    test -x dist/command-studio
    mkdir -p docs/assets/terminal
    printf '%s\n' docs/tapes/*.tape | xargs -n 1 -P 3 vhs --quiet

# Generate all media, then build the documentation.
[group('Documentation')]
docs-media: docs-screenshots docs-demos docs-vhs docs-build

# ----------------------------------------------------------------------------
# Demos
# ----------------------------------------------------------------------------

# Launch all examples in one showcase project.
[group('Demos')]
demo port="8080":
    just web examples {{quote(port)}}

# Launch basic command and colored output examples.
[group('Demos')]
demo-basic port="8080":
    just web examples {{quote(port)}}

# Launch static and dynamic parameter examples.
[group('Demos')]
demo-parameter port="8080":
    just web examples {{quote(port)}}

# Launch sequential and parallel workflow examples.
[group('Demos')]
demo-workflow port="8080":
    just web examples {{quote(port)}}

# Launch mixed sequential and parallel command workflows.
[group('Demos')]
demo-workflow-mixed port="8080":
    just web examples {{quote(port)}}

# Launch advanced multi-stage parallel workflow example.
[group('Demos')]
demo-workflow-complex port="8080":
    just web examples {{quote(port)}}

# ----------------------------------------------------------------------------
# Maintenance
# ----------------------------------------------------------------------------

# Remove generated local binaries only.
[group('Maintenance')]
clean:
    rm -rf dist src/webui/public
