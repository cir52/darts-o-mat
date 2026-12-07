#!/usr/bin/env bash
# Sets the vendorHash in flake.nix to the hash of the Go modules in go.sum.
# Run it after go.sum changed, e.g. after updating dependencies.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

# Builds only the Go modules: with an outdated hash Nix stops and names the right one.
if output=$(nix build .#darts-o-cam.goModules --no-link 2>&1); then
	echo "vendorHash is up to date."
	exit 0
fi

old_hash=$(sed -n 's/^ *vendorHash = "\(sha256-[^"]*\)";$/\1/p' flake.nix)
new_hash=$(echo "$output" | sed -n 's/^ *got: *\(sha256-[^ ]*\)$/\1/p')

if [ -z "$old_hash" ] || [ -z "$new_hash" ]; then
	echo "$output" >&2
	echo "Couldn't find the vendorHash in flake.nix or the new hash in the output above." >&2
	exit 1
fi

sed "s|$old_hash|$new_hash|" flake.nix > flake.nix.new
mv flake.nix.new flake.nix
echo "vendorHash updated: $old_hash -> $new_hash"
