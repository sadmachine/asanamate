### Changed

- **Agent status rests in the background.** While the terminal is unfocused,
  or its tmux pane is hidden or not active, asanamate stops running
  `agents.command` and animating the spinner, then catches up when you
  return. To keep checking at a slower pace, set `background_interval` under
  `[agents]`, such as `"1m"`. In tmux, turn on `set -g focus-events on`.
