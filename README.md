# mautrix-whatsapp with one fix, for tuimessenger

A copy of [mautrix/whatsapp](https://github.com/mautrix/whatsapp) that [tuimessenger](https://github.com/whyyor/tuimessenger)
uses until the fix in `patches/` is upstream.

- `main`: the same as upstream's `main`.
- `tuimessenger/vX.Y.Z`: upstream's release plus `patches/`. This is what tuimessenger's `go.mod` points at.
- `sync` (this branch): the daily job that keeps the other two up to date. It opens an issue when it can't.
