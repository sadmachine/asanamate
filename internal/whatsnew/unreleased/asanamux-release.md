### New

**Run background checks in asanamux.** Add a `check` step to a profile.
Exit 0 completes it, 1 waits a minute before retrying, and other codes
mark it failed. See the Fuse release check in the example config.

### Changed

**Asanamux waits for merge requests to close.** Press `n` on the MR step
to open requests. The step stays running until the provider reports every
linked request closed or merged.
