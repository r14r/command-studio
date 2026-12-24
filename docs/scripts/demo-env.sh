# Source this from a tape (inside Hide) to get an isolated demo shell.
# Usage: source docs/scripts/demo-env.sh [EXAMPLE_DIR]
# Everything lives in a temporary directory, so recordings never modify the
# repository and never show the home directory or model paths of the recorder.
demo_src="$PWD/${1:-examples/basic}"
demo_bin="$PWD/dist/command-studio"
[ -x "$demo_bin" ] || { echo "Missing dist/command-studio; run just build" >&2; return 1; }
demo_tmp="$(mktemp -d)"
trap 'rm -rf -- "$demo_tmp"' EXIT
mkdir -p "$demo_tmp/bin" "$demo_tmp/home" "$demo_tmp/var/command-studio" "$demo_tmp/project"
cp "$demo_bin" "$demo_tmp/bin/"
cp -R "$demo_src/." "$demo_tmp/project/"
rm -rf -- "$demo_tmp/project/.studio"
for demo_var in $(env | sed -n 's/^\(DIR_MODELS_[A-Z_]*\)=.*/\1/p'); do unset "$demo_var"; done
export HOME="$demo_tmp/home" PATH="$demo_tmp/bin:$PATH" PS1='\[\e[35m\]$\[\e[0m\] '
cd "$demo_tmp/project" || return 1
