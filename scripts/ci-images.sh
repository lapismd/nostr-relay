#!/bin/sh
set -eu

repo_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repo_root"

target="${1:-all}"
ci_image="${LAPIS_RELAY_CI_IMAGE:-lapis-relay-ci:local}"

build_image() {
	tag=$1
	shift
	echo "Building $tag"
	docker build --tag "$tag" "$@"
}

smoke_toolchain() {
	docker run --rm "$ci_image" \
		sh -ec 'go version && mdbook --version && docker --version && command -v git && command -v patch'
}

build_toolchain() {
	build_image "$ci_image" --file docker/Dockerfile.ci docker
	smoke_toolchain
}

build_fixtures() {
	# The lean relay has no sidecar fixture images. The target stays so CI
	# and local `just ci` keep one image-build entry point.
	echo "No extra fixture images"
}

case "$target" in
all)
	build_toolchain
	build_fixtures
	;;
toolchain)
	build_toolchain
	;;
fixtures)
	build_fixtures
	;;
*)
	echo "usage: $0 [all|toolchain|fixtures]" >&2
	exit 2
	;;
esac
