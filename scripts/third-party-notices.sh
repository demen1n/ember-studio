#!/usr/bin/env bash
# Writes THIRD_PARTY_NOTICES.txt: the license texts of everything linked into
# the binary on any target OS (Go toolchain, Go modules) and of the frontend's
# runtime npm packages. Run from the repository root after `npm ci` in frontend.
set -euo pipefail

out=${1:-THIRD_PARTY_NOTICES.txt}
license_re='^(LICEN[CS]E|COPYING)(\.(md|txt))?$'

license_file() {
	local dir=$1 f
	f=$(ls "$dir" 2>/dev/null | grep -iE "$license_re" | sort | head -1 || true)
	[[ -n "$f" ]] && echo "$dir/$f"
}

entry() { # name, version, license file
	printf '%s\n%s %s\n%s\n\n' "================================================================================" "$1" "$2" "--------------------------------------------------------------------------------"
	if [[ -n "$3" ]]; then cat "$3"; else echo "(no license file in the package; see its package.json)"; fi
	printf '\n\n'
}

{
	cat <<'EOF'
Ember Studio includes the third-party software listed below. Each part is
distributed under its own license, reproduced here.

EOF

	goroot=$(go env GOROOT)
	golicense=$goroot/LICENSE
	[[ -f "$golicense" ]] || golicense=$goroot/../LICENSE # Homebrew keeps it one level up
	entry "Go standard library and runtime" "" "$golicense"

	mods=$(for os in darwin linux windows; do
		CGO_ENABLED=1 GOOS=$os go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}}{{end}}{{end}}' .
	done | sort -u)
	for m in $mods; do
		read -r path version dir < <(go list -m -f '{{.Path}} {{with .Replace}}{{.Path}}@{{.Version}}{{else}}{{.Version}}{{end}} {{with .Replace}}{{.Dir}}{{else}}{{.Dir}}{{end}}' "$m")
		f=$(license_file "$dir")
		[[ -n "$f" ]] || { echo "no license file for $path" >&2; exit 1; }
		entry "$path" "$version" "$f"
	done

	# Runtime npm packages (not dev): these end up in the bundled frontend.
	(cd frontend && node -e '
		const lock = require("./package-lock.json");
		for (const [key, p] of Object.entries(lock.packages)) {
			if (!key || p.dev || p.devOptional) continue;
			console.log(key.replace(/^node_modules\//, "") + " " + p.version);
		}' | sort) | while read -r name version; do
		f=$(license_file "frontend/node_modules/$name")
		entry "$name (npm)" "$version" "$f"
	done
} >"$out"

echo "wrote $out" >&2
