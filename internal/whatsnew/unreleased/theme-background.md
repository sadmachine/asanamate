### Changed

- **Themes draw their own background.** Presets now set their background and text color while asanamate runs, so light themes look light in a dark terminal, and panes without focus get a darker shade. Your installed preset files are kept as they are: to get the backgrounds, delete them from `~/.config/asanamate/themes` and rerun `install-themes.sh`. To keep your terminal's background, press `s`, then `b`.
