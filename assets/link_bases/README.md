# Link bases

A share link carries a whole setup: gear, talents, rotation, consumables and encounter. Most of that is a preset the
site already holds, and a long link repeats it anyway, which makes a hunter link about 2,000 characters.

A short link is compressed against a base. A base is the presets of one spec page as the bytes a link carries them in,
one after the other. The link then spends characters only on what its setup does not share with a preset. The format
is in `ui/sim/state/sim_links.ts`, and `loader.go` here reads and writes it in Go.

- `<id>.bin` is a base. Its name is the Adler-32 of its bytes, which is how a link names the base it was made
  against.
- `index.json` names the newest base of each spec page. New links are written against it.

## Never delete or edit a base

A link can only be read with the exact base it was made against. Deleting or changing a `.bin` file breaks every link
made against it, for good. Old bases stay in this folder for as long as the site is up, and
`TestEveryBaseIsNamedByItsID` fails when one is edited.

## Refreshing

`make link-bases` writes a new base for each page whose presets changed and points `index.json` at it. Commit the new
files. It never touches an existing base.

A base does not have to be current. Against an older base, a link to a changed preset is longer by what changed, and
it reads the same. So a refresh is worth running after presets move a lot, and no gate asks for it.

A page with no preset files has no base, and its links stay long. A link is also written long when the short form
would not be shorter.
