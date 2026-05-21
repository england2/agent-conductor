#!/usr/bin/env bash
set -euo pipefail

rounds=3
delay_seconds=0.25

colors_enabled=false
if [[ -t 1 && "${NO_COLOR:-}" == "" ]]; then
  colors_enabled=true
fi

usage() {
  cat <<'USAGE'
Usage: bash-fun [--rounds N] [--no-delay] [--help]

Print a tiny randomized terminal celebration.

Options:
  --rounds N   Number of celebration rounds to print. Default: 3.
  --no-delay   Print immediately without sleeps.
  --help       Show this help text.
USAGE
}

fail() {
  echo "bash-fun: $1" >&2
  exit 1
}

parse_positive_integer() {
  local value="$1"

  if [[ ! "$value" =~ ^[1-9][0-9]*$ ]]; then
    fail "--rounds must be a positive integer"
  fi

  echo "$value"
}

parse_args() {
  while (($# > 0)); do
    case "$1" in
      --rounds)
        (($# >= 2)) || fail "--rounds needs a value"
        rounds="$(parse_positive_integer "$2")"
        shift 2
        ;;
      --no-delay)
        delay_seconds=0
        shift
        ;;
      --help)
        usage
        exit 0
        ;;
      *)
        fail "unknown option: $1"
        ;;
    esac
  done
}

paint() {
  local color_code="$1"
  local text="$2"

  if [[ "$colors_enabled" == true ]]; then
    printf '\033[%sm%s\033[0m' "$color_code" "$text"
  else
    printf '%s' "$text"
  fi
}

choose() {
  local -n choices="$1"
  local index=$((RANDOM % ${#choices[@]}))

  printf '%s' "${choices[$index]}"
}

pause() {
  if [[ "$delay_seconds" != 0 ]]; then
    sleep "$delay_seconds"
  fi
}

print_banner() {
  paint "1;36" "BASH FUN LAUNCHER"
  printf '\n'
  printf '%s\n' "================="
}

print_round() {
  local round_number="$1"
  local icons=("*" "+" "#" "@" "%")
  local actions=("sparkles" "wiggles" "launches" "boops" "dances")
  local subjects=("the terminal" "a tiny script" "the prompt" "stdout" "your shell")
  local endings=("with style" "in a loop" "without dependencies" "on purpose" "for science")

  local icon
  local action
  local subject
  local ending
  icon="$(choose icons)"
  action="$(choose actions)"
  subject="$(choose subjects)"
  ending="$(choose endings)"

  printf '['
  paint "1;33" "$icon"
  printf '] Round %d: %s %s %s\n' "$round_number" "$subject" "$action" "$ending"
}

print_finale() {
  local width=32
  local line=""

  for ((i = 0; i < width; i++)); do
    case $((RANDOM % 4)) in
      0) line+="*" ;;
      1) line+="+" ;;
      2) line+="#" ;;
      *) line+="." ;;
    esac
  done

  paint "1;35" "$line"
  printf '\n'
  paint "1;32" "Done. Bash had fun."
  printf '\n'
}

main() {
  parse_args "$@"
  print_banner

  for ((round = 1; round <= rounds; round++)); do
    print_round "$round"
    pause
  done

  print_finale
}

main "$@"
