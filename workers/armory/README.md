# Armory Worker

A Cloudflare Worker that looks up a character on the Blizzard Profile API for the sim's Armory importer. It holds
the app's Battle.net credentials, so the browser never sees them, and returns a trimmed character
(`ArmoryCharacter` in `src/character.ts`).

It serves WoW Forever characters, which have no realm: a character is found by its region and its first and last
name. Blizzard publishes no Forever documentation, so what follows comes from the live Armory and from what other
developers report on the [API forum](https://us.forums.blizzard.com/en/blizzard/c/api-discussion).

A name can be taken once on each ruleset, but the Profile API has no way to ask for one: `/character/<ruleset>/<name>`
answers 404 and a `ruleset` query parameter is ignored. It answers with one character, whose `ruleset` the summary
names, so the importer checks it against the ruleset the player picked. The rulesets in `dynamic-forever-<region>`
(`/data/wow/ruleset/index`) are 1 PvP, 2 Normal (PvE), 3 Roleplay and 15 Roleplay PvP; Hardcore is not among them.

## Setup

1. Create an API client at <https://develop.battle.net/access/clients>.
2. `cd workers/armory && npm install`
3. `cp .dev.vars.example .dev.vars` and fill in `BLIZZARD_CLIENT_ID` and `BLIZZARD_CLIENT_SECRET`. `.dev.vars` is
   git-ignored.
4. `npm run dev` serves the Worker on <http://localhost:8787>, which is where the sim's dev server looks for it.

## Deploy

Run these in `workers/armory`. `--name` names the Worker each command acts on, which `wrangler.jsonc` also sets. The
repo root has no wrangler config, so `wrangler deploy` there sets the whole sim site up as a new Cloudflare project:
it rewrites `package.json` and `vite.config.mts`, then builds and serves the site.

1. `npx wrangler login`
2. `npx wrangler secret put BLIZZARD_CLIENT_ID --name wowsims-armory` and
   `npx wrangler secret put BLIZZARD_CLIENT_SECRET --name wowsims-armory`.
3. `npx wrangler deploy --name wowsims-armory` serves it at `https://wowsims-armory.<account>.workers.dev`.
4. Set that URL as the repository variable `ARMORY_API_URL`. The sim's build reads it, and shows the Armory import
   only when it is set.

CORS allows www.wowsims.com, the Cloudflare Pages previews (`*.wowsims-forever.pages.dev`) and localhost.

## Request

```
GET /character/<region>/<name>
```

- `region`: `us`, `eu`, `kr` or `tw`.
- `name`: `First-Last` or `First Last`, e.g. `Lucenia-Stormsong`.

The Worker asks the Profile API for `/profile/wow/character/<first>-<last>` (lowercase) in the
`profile-forever-<region>` namespace, plus its `/equipment`, `/specializations` and `/professions`.

The Worker answers 400 for a malformed request, 404 when the character is not found, 502 when a Battle.net call
fails or returns no equipment, and 500 for any other error. A failed professions call leaves the professions empty.
A 200 is cacheable for five minutes.

The Profile API has no character until it reaches level 10 and logs out, and refreshes it at each log out. Players
report that a character can also stay hidden until its owner turns on Account Settings → Privacy → Community Sites
and Apps.

## Configuration

`vars` in `wrangler.jsonc` (override one locally in `.dev.vars`):

| Var                        | What it sets                                                     |
| -------------------------- | ---------------------------------------------------------------- |
| `PROFILE_NAMESPACE_PREFIX` | The Profile API namespace without its region: `profile-forever`. |

## Tests

The tests run in the repo's vitest suite (`npm run test:unit` at the root). `npm run type-check` here checks the
Worker against the Workers runtime types. The fixtures are a live Forever character, from the Armory.
