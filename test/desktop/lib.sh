# Shared by prepare and the checks. Sourced with $m set to the machine.
kind=${NIWA_RECIPE:-$m} # a copy of a machine has another name
magenta=ff00ff green=00ff00 blue=0000ff cyan=00ffff

fail() { echo "$1"; exit 1; }

start_neru() {
  niwa app "$m" neru launch --config /opt/neru/hotkeys.toml
  niwa run --wait 10 "$m" neru status > /dev/null 2>&1 || { niwa log "$m" | head -c 600; fail "neru did not start"; }
}

open_page() {
  niwa open "$m" page.html
  sees $magenta || fail "the page did not open"
}

# Waits up to 5 seconds for a colour, and prints where it is.
sees() { # COLOUR [MONITOR]
  for _ in $(seq 25); do niwa find "$m" "$1" --monitor "${2:-1}" 2> /dev/null && return; sleep 0.2; done
  return 1
}

# The label that Neru gives to the button. Browsers keep adding elements after a page
# loads, so three answers in a row must agree.
hint() {
  local now last= same=0
  for _ in $(seq 25); do
    niwa run "$m" neru query cursor > /dev/null 2>&1 || true # tells Neru which monitor is in use
    now=$(niwa run "$m" neru query hints --json 2> /dev/null | jq -c '[.hints[]? | select(.title == "mark")][0] // empty' || true)
    [ -n "$now" ] && [ "$now" = "$last" ] && same=$((same + 1)) || same=0
    [ $same = 2 ] && echo "$now" && return
    last=$now; sleep 0.5
  done
  return 1
}

# Compares the hint of the button with where the button is on the screen.
on_target() { # MONITOR
  local at button
  button=$(sees $magenta "$1") || fail "the button is not on monitor $1"
  at=$(niwa monitors "$m" | sed -n "$1p")
  hint=$(hint) || fail "the button has no hint"
  echo "$(jq -r '"\(.x) \(.y) \(.width)"' <<< "$hint") $button ${at:-0 0 0 0 1}" | awk '
    function far(a, b) { return a - b > 3 || b - a > 3 }
    { s = $12; x = $8 + $4 / s; y = $9 + $5 / s; w = $6 / s
      printf "the hint is at %d,%d and %d wide, the button at %d,%d and %d wide\n", $1, $2, $3, x, y, w
      exit far($1, x) || far($2, y) || far($3, w) }'
}
