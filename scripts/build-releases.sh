#!/usr/bin/env bash

set -Eeuo pipefail

usage() {
    cat <<'EOF'
Usage: scripts/build-releases.sh [options]

Build a versioned release of the real bot or the demo from the main branch.

Options:
  --app bot|demo           Program to build (default: bot).
  --release-dir PATH       Use PATH instead of the default for the program.
  --bump update|upgrade    update increments patch; upgrade increments minor.
  --yes                    Skip the final confirmation.
  --dry-run                Show the resolved release plan without building.
  -h, --help               Show this help.
EOF
}

fail() {
    printf 'Error: %s\n' "$*" >&2
    exit 1
}

app=bot
release_root=
bump=
assume_yes=false
dry_run=false

while (($# > 0)); do
    case "$1" in
        --app)
            (($# >= 2)) || fail "--app requires bot or demo"
            app=$2
            shift 2
            ;;
        --release-dir)
            (($# >= 2)) || fail "--release-dir requires a path"
            release_root=$2
            shift 2
            ;;
        --bump)
            (($# >= 2)) || fail "--bump requires update or upgrade"
            bump=$2
            shift 2
            ;;
        --yes)
            assume_yes=true
            shift
            ;;
        --dry-run)
            dry_run=true
            shift
            ;;
        -h|--help)
            usage
            exit 0
            ;;
        *)
            fail "unknown option: $1"
            ;;
    esac
done

[[ -z "$bump" || "$bump" == update || "$bump" == upgrade ]] ||
    fail "--bump must be update or upgrade"

script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
source_root=$(git -C "$script_dir" rev-parse --show-toplevel 2>/dev/null) ||
    fail "the script must run from a Git worktree"
branch=$(git -C "$source_root" branch --show-current)
source_parent=$(dirname -- "$source_root")

if [[ "$(basename -- "$source_parent")" == sources ]]; then
    workspace_root=$(cd -- "$source_parent/.." && pwd -P)
else
    workspace_root=$source_root/.runtime
fi

[[ "$branch" == main ]] ||
    fail "unsupported branch '$branch'; both programs are built from main"

case "$app" in
    bot)
        app_name=main
        entrypoint=./cmd/bot
        binary_name=group-subscription-bot
        default_release_root=$workspace_root/releases
        ;;
    demo)
        app_name=demo
        entrypoint=./cmd/demo
        binary_name=group-subscription-bot-demo
        default_release_root=$workspace_root/demo
        ;;
    *)
        fail "--app must be bot or demo"
        ;;
esac

if [[ -z "$release_root" ]]; then
    if [[ -t 0 ]]; then
        printf 'Default release directory: %s\n' "$default_release_root"
        read -r -p "Press Enter to use it, or type another path: " release_root
    fi
    release_root=${release_root:-$default_release_root}
fi

release_root=$(realpath -m -- "$release_root")

current_version=
if [[ -d "$release_root" ]]; then
    current_version=$(
        find "$release_root" -mindepth 1 -maxdepth 1 -type d -printf '%f\n' |
            sed -nE '/^v-[0-9]+\.[0-9]+\.[0-9]+$/p' |
            sort -V |
            tail -n 1
    )
fi

if [[ -z "$current_version" ]]; then
    next_version=v-1.0.0
    bump=initial
else
    [[ "$current_version" =~ ^v-([0-9]+)\.([0-9]+)\.([0-9]+)$ ]] ||
        fail "cannot parse current version '$current_version'"

    major=${BASH_REMATCH[1]}
    minor=${BASH_REMATCH[2]}
    patch=${BASH_REMATCH[3]}

    if [[ -z "$bump" ]]; then
        if [[ ! -t 0 ]]; then
            fail "current version is $current_version; pass --bump update or --bump upgrade"
        fi

        printf 'Current version: %s\n' "$current_version"
        while [[ "$bump" != update && "$bump" != upgrade ]]; do
            read -r -p "Release change [update/upgrade]: " bump
        done
    fi

    case "$bump" in
        update)
            next_version="v-$major.$minor.$((patch + 1))"
            ;;
        upgrade)
            next_version="v-$major.$((minor + 1)).0"
            ;;
    esac
fi

release_dir=$release_root/$next_version
latest_link=$release_root/latest

[[ ! -e "$release_dir" && ! -L "$release_dir" ]] ||
    fail "release already exists: $release_dir"
if [[ -e "$latest_link" && ! -L "$latest_link" ]]; then
    fail "'$latest_link' exists and is not a symbolic link"
fi

commit=$(git -C "$source_root" rev-parse HEAD)
source_state=clean
if [[ -n "$(git -C "$source_root" status --short)" ]]; then
    source_state=dirty
fi

printf '\nBranch:          %s\n' "$branch"
printf 'Application:     %s\n' "$app_name"
printf 'Source:          %s\n' "$source_root"
printf 'Entrypoint:      %s\n' "$entrypoint"
printf 'Source state:    %s\n' "$source_state"
printf 'Current version: %s\n' "${current_version:-none}"
printf 'Next version:    %s (%s)\n' "$next_version" "$bump"
printf 'Release:         %s\n\n' "$release_dir"

if "$dry_run"; then
    exit 0
fi

if ! "$assume_yes"; then
    [[ -t 0 ]] || fail "confirmation requires a terminal; pass --yes"
    read -r -p "Run tests and build this release? [y/N]: " confirm
    [[ "$confirm" == y || "$confirm" == Y ]] || {
        printf 'Cancelled.\n'
        exit 0
    }
fi

mkdir -p -- "$release_root"

build_tmp=
latest_tmp=
cleanup() {
    if [[ -n "$build_tmp" && -d "$build_tmp" ]]; then
        rm -rf -- "$build_tmp"
    fi
    if [[ -n "$latest_tmp" && -L "$latest_tmp" ]]; then
        rm -- "$latest_tmp"
    fi
}
trap cleanup EXIT

printf 'Running tests...\n'
(
    cd -- "$source_root"
    go test ./...
)

build_tmp=$(mktemp -d -- "$release_root/.${next_version}.tmp.XXXXXX")

printf 'Building %s...\n' "$binary_name"
(
    cd -- "$source_root"
    CGO_ENABLED=0 go build \
        -buildvcs=false \
        -trimpath \
        -ldflags="-s -w" \
        -o "$build_tmp/$binary_name" \
        "$entrypoint"
)

cat >"$build_tmp/RELEASE" <<EOF
VERSION=$next_version
BRANCH=$branch
COMMIT=$commit
SOURCE_STATE=$source_state
BUILT_AT=$(date -u +%Y-%m-%dT%H:%M:%SZ)
BINARY=$binary_name
EOF

chmod 0755 -- "$build_tmp/$binary_name"
chmod 0755 -- "$build_tmp"
mv -- "$build_tmp" "$release_dir"
build_tmp=

latest_tmp=$release_root/.latest.$$
ln -s -- "$next_version" "$latest_tmp"
mv -Tf -- "$latest_tmp" "$latest_link"
latest_tmp=

printf '\nCreated: %s\n' "$release_dir"
printf 'Latest:  %s -> %s\n' "$latest_link" "$next_version"
