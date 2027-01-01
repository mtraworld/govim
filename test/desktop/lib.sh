# Shared by prepare and the checks. Sourced with $m set to the machine.
kind=${NIWA_RECIPE:-$m} # a copy of a machine has another name
neru=neru; [ "$kind" != macos ] || neru=/opt/neru/macos/neru # /opt/neru/neru is for Linux
magenta=ff00ff green=00ff00 blue=0000ff cyan=00ffff purple=800080 teal=008080 # page.html
yellow=ffff00 orange=ff8000 # config.toml

fail() { echo "$1"; exit 1; }

start_neru() {
  niwa app "$m" $neru launch --config /opt/neru/config.toml
  niwa run --wait 10 "$m" $neru status > /dev/null 2>&1 || { niwa log "$m" | head -c 600; fail "neru did not start"; }
}

open_page() {
  niwa open "$m" page.html
  sees $magenta 1 60 > /dev/null || fail "the page did not open" # a busy machine starts Firefox slowly
}

# The page gets the keys and the pointer.
click_page() {
  local page; page=$(sees $purple) || fail "the page is not on the screen"
  niwa click "$m" $(awk '{ printf "%d %d", $1 + $3 / 2, $2 + $4 / 2 }' <<< "$page")
}

# Waits until a colour is on the screen and stands still, and prints its box.
sees() { niwa find "$m" "$1" --monitor "${2:-1}" --wait "${3:-10}" 2> /dev/null; } # COLOUR [MONITOR] [SECONDS]

# Keeps the focus on the window while the pointer moves to another monitor.
focus_stays() {
  case $kind in
    sway | swayfx) niwa run "$m" swaymsg focus_follows_mouse no > /dev/null ;;
    scroll) niwa run "$m" scrollmsg focus_follows_mouse no > /dev/null ;;
    hyprland) niwa run "$m" hyprctl eval 'hl.config({ input = { follow_mouse = 0 } })' > /dev/null ;;
  esac
}

pointer() { niwa run "$m" $neru query cursor --json | jq -c '[.x, .y]'; }

gone() { # COLOUR [MONITOR]
  for _ in $(seq 25); do niwa find "$m" "$1" --monitor "${2:-1}" > /dev/null 2>&1 || return 0; sleep 0.2; done
  return 1
}

# The label that Neru gives to the button. Browsers keep adding elements after a page
# loads, which changes the labels, so three answers in a row must agree.
label() { # [QUERY-FLAG...]
  local now last= same=0
  for _ in $(seq 25); do
    now=$(niwa run "$m" $neru query hints "$@" --json 2> /dev/null | jq -r '[.hints[]? | select(.title == "target")][0].label // empty | ascii_downcase' || true)
    [ -n "$now" ] && [ "$now" = "$last" ] && same=$((same + 1)) || same=0
    [ $same = 2 ] && echo "$now" && return
    last=$now; sleep 0.5
  done
  return 1
}

# Shows the label of the button, in the middle of it, and clicks the button with it.
click_hint() { # [MONITOR]
  local at=${1:-1} button label drawn
  sees $magenta "$at" > /dev/null || fail "the button is not on monitor $at"
  label=$(label --text target) || fail "the button has no hint"
  niwa key "$m" ctrl+shift+m
  drawn=$(sees $yellow "$at") || fail "no label on monitor $at"
  button=$(sees $magenta "$at") # not before, since Hyprland animates a new window
  echo "the label is at $drawn, the button at $button"
  awk '{ x = ($1 + $3 / 2) - ($5 + $7 / 2); y = ($2 + $4 / 2) - ($6 + $8 / 2); exit x * x + y * y > 25 }' <<< "$drawn $button" ||
    fail "the label is not in the middle of the button"
  only_on "$at" $yellow
  niwa type "$m" "$label"; sleep 0.5
  niwa key "$m" shift+l
  sees $green "$at" > /dev/null || fail "typed $label and Shift+L, but the button was not clicked"
}

# Reaches the button with the keys of the recursive grid, and clicks it.
click_grid() { # [MONITOR]
  local at=${1:-1} button keys k
  button=$(sees $magenta "$at") || fail "the button is not on monitor $at"
  keys=$(echo "$button $(niwa monitors "$m" | sed -n "${at}p")" | awk '{
    x = ($1 + $3 / 2) / $9 / $7; y = ($2 + $4 / 2) / $9 / $8 # where the button is, from 0 to 1
    for (i = 0; i < 4; i++) { x *= 3; y *= 3; c = int(x); r = int(y); x -= c; y -= r; printf "%s ", substr("rtyfghvbn", r * 3 + c + 1, 1) } }')
  niwa key "$m" ctrl+shift+c
  grid_fills "$at"
  for k in $keys; do niwa key "$m" "$k"; sleep 0.2; done
  niwa key "$m" shift+l
  sees $green "$at" > /dev/null || fail "typed $keys and Shift+L, but the button was not clicked"
}

# The open grid must reach every edge of the monitor, and stay off the other one.
grid_fills() { # [MONITOR]
  local at=${1:-1} grid size
  grid=$(sees $orange "$at") || fail "no grid on monitor $at"
  size=$(niwa monitors "$m" | sed -n "${at}p" | awk '{ printf "%.0f %.0f", $3 * $5, $4 * $5 }')
  echo "the grid is at $grid, monitor $at has $size pixels"
  # GNOME blends the last pixel with the page at some scales.
  awk '{ exit $1 > 2 || $2 > 2 || $1 + $3 < $5 - 2 || $2 + $4 < $6 - 2 }' <<< "$grid $size" || fail "the grid does not fill monitor $at"
  only_on "$at" $orange
}

# With two monitors, a colour must not show on the other one.
only_on() { # MONITOR COLOUR
  [ "$(niwa monitors "$m" | wc -l)" -eq 1 ] || gone "$2" $((3 - $1)) || fail "$2 shows on monitor $((3 - $1)) too"
}
