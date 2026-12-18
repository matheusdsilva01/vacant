# Contracts of 004-publish-jobs

- `messages/`: the locale bundles `en.yaml` (default) and `pt-BR.yaml`, one
  flat map of message keys to text. Accented text lives only here (R-018).
  A parity test in `internal/architecture` fails when a key is in one bundle
  and not in the other, and a scan fails when an accented letter appears
  outside a `contracts/messages/` folder.
- `tag-emoji.yaml`: the standard emoji of each forum tag, from the bundle key
  of the tag to its code point written in ASCII (`U+1F529`). It does not
  depend on the locale (R-008).
