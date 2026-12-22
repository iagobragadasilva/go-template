#!/usr/bin/env bash
# Turns the template into a project: replaces the Go module path, the app name
# and the prefix of the environment variables everywhere.
#
#   ./scripts/rename.sh github.com/you/my-app
#
# The current values are read from the code, so it can be run again later.
set -euo pipefail

new_module="${1:?usage: rename.sh github.com/you/app}"
new_name="${new_module##*/}"
new_prefix="$(printf '%s' "$new_name" | tr '[:lower:]-' '[:upper:]_' | tr -cd 'A-Z0-9_')"

if ! [[ "$new_name" =~ ^[a-z][a-z0-9-]*$ ]]; then
	echo "the last part of the module must be lowercase letters, digits and dashes: $new_name" >&2
	exit 1
fi

cd "$(dirname "$0")/.."
old_module="$(sed -n 's/^module //p' go.mod)"
old_name="$(sed -n 's/^\tAppName = "\(.*\)"$/\1/p' internal/config/config.go)"
old_prefix="$(sed -n 's/^\tEnvPrefix = "\(.*\)"$/\1/p' internal/config/config.go)"
if [[ -z "$old_module" || -z "$old_name" || -z "$old_prefix" ]]; then
	echo "could not read the current names from go.mod and internal/config/config.go" >&2
	exit 1
fi

# Text files of the project, without dependencies or build output.
mapfile -t files < <(grep -rIl --exclude-dir={.git,node_modules,dist,.svelte-kit} \
	-e "$old_module" -e "$old_name" -e "$old_prefix" . || true)

for f in "${files[@]}"; do
	# The longest name first: the module path contains the app name.
	sed -i \
		-e "s|$old_module|$new_module|g" \
		-e "s|$old_name|$new_name|g" \
		-e "s|${old_prefix}_|${new_prefix}_|g" \
		-e "s|\"$old_prefix\"|\"$new_prefix\"|g" \
		"$f"
done

gofmt -w . >/dev/null
echo "module  $old_module -> $new_module"
echo "name    $old_name -> $new_name"
echo "env     ${old_prefix}_* -> ${new_prefix}_*"
echo "next: review with 'git diff', then 'make check'"
