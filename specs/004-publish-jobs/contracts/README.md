# Contracts of 004-publish-jobs

- `messages/`: the locale bundles `en.yaml` (default) and `pt-BR.yaml`, one
  flat map of message keys to text. Accented text lives only here (R-018).
  A parity test in `internal/architecture` fails when a key is in one bundle
  and not in the other, and a scan fails when an accented letter appears
  outside a `contracts/messages/` folder.
- Command names (R-018): a command is a path of stable ids joined by dots,
  such as `vacant`, `vacant.setup` or `vacant.setup.locale`; the ids are the
  `en` names, never translated. A command, subcommand or option has two
  keys, `command.name.<path>` and `command.description.<path>`. A choice has
  one key, `command.choice.<path of the option>.<value>`, where the value is
  the stable value the interaction carries (`en`, `pt-BR`, a catalog
  value). A later command adds keys under its own path, for example
  `command.name.notify` or `command.name.vacant.roles.setup`, and needs no
  change to the tests, which read every key with these prefixes. The names
  have 1 to 32 characters, no upper case letter and no space, and no accent
  in `pt-BR`; descriptions and choice names have 1 to 100 characters. The
  sibling names of one parent differ in each locale.
- `tag-emoji.yaml`: the standard emoji of each forum tag, from the bundle key
  of the tag to its code point written in ASCII (`U+1F529`). It does not
  depend on the locale (R-008).
