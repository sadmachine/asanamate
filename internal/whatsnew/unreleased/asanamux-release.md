### New

**Run background checks in asanamux.** Add a `check` step to a profile.
Exit 0 completes it and 1 waits a minute before retrying. Set `auto = true`
to start automatically and keep retrying through network errors, as in
the example Fuse release check.

### Changed

**Asanamux waits for merge requests to close.** Press `n` on the MR step
to open requests. The step stays running until the provider reports every
linked request closed or merged.
