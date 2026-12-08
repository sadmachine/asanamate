### Changed

- **Quieter in the background.** While the terminal is unfocused, list
  reloads, Activity scans, and feeds pause, then catch up when you return.
  To keep them running at a slower pace, set `background_interval` under
  `[list]`, `[activity]`, or `[feed]`, such as `"10m"`. In tmux, turn on
  `set -g focus-events on`.
