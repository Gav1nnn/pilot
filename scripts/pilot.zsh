# shellcheck shell=bash

pilot-open() {
  local target
  target="$(pilot open "$@")" || return
  cd "$target" || return
}
