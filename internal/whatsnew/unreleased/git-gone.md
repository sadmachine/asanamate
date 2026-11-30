### New

- **Find branches with deleted upstreams.** `git:gone` matches a ticket whose
  branch's configured upstream no longer exists locally. These branches no
  longer count as `git:unpushed` or make a clean ticket Active in the default
  state grouping. Try it: run `git fetch --prune` in the repo, then filter
  tickets with `/` and `git:gone`.
