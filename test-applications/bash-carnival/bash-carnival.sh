#!/usr/bin/env bash
set -euo pipefail

readonly PROGRAM_NAME="$(basename "$0")"

show_usage() {
    cat <<USAGE
Usage: $PROGRAM_NAME [name]

Print a tiny randomized carnival ticket.

Environment:
  FUN_SEED  Optional integer seed for repeatable output.
USAGE
}

fail() {
    printf 'error: %s\n' "$1" >&2
    exit 1
}

validate_seed() {
    local seed="$1"

    if [[ ! "$seed" =~ ^[0-9]+$ ]]; then
        fail "FUN_SEED must be a non-negative integer"
    fi
}

pick_one() {
    local -n options="$1"
    local index=$((RANDOM % ${#options[@]}))

    printf '%s\n' "${options[$index]}"
}

main() {
    if [[ "${1:-}" == "--help" || "${1:-}" == "-h" ]]; then
        show_usage
        return
    fi

    if (( $# > 1 )); then
        show_usage >&2
        exit 1
    fi

    if [[ -n "${FUN_SEED:-}" ]]; then
        validate_seed "$FUN_SEED"
        RANDOM="$FUN_SEED"
    fi

    local name="${1:-friend}"
    local -a attractions=(
        "moonlit bumper boats"
        "clockwork ring toss"
        "midnight mini golf"
        "pancake catapult"
        "laser limbo"
    )
    local -a snacks=(
        "cinnamon popcorn"
        "strawberry funnel cake"
        "sparkling lemonade"
        "chili pretzel bites"
        "blueberry cotton candy"
    )
    local -a challenges=(
        "invent a victory dance"
        "name the next roller coaster"
        "guess the mystery button"
        "trade jokes with the ticket booth"
        "win a staring contest with the prize shelf"
    )

    printf '==============================\n'
    printf '        BASH CARNIVAL\n'
    printf '==============================\n'
    printf 'Guest:      %s\n' "$name"
    printf 'Ride:       %s\n' "$(pick_one attractions)"
    printf 'Snack:      %s\n' "$(pick_one snacks)"
    printf 'Challenge:  %s\n' "$(pick_one challenges)"
    printf '==============================\n'
}

main "$@"
