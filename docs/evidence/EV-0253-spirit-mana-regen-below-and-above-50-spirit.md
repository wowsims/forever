# EV-0253: Spirit mana regen is Spirit/4 a second up to 50 Spirit and 6.25 + Spirit/8 above

- Claim: Spirit regenerates Spirit/4 mana per second up to 50 Spirit (druid, hunter, mage, paladin, priest and shaman
  read) and 6.25 + Spirit/8 above 50 (priest, hunter, mage, druid and warlock read); both give 12.5 at 50 Spirit.
- Sources: Blizzard Profile API `statistics` and `equipment` endpoints, namespace `profile-forever-eu`, for twelve EU
  characters: seven of levels 10 to 19 below 50 Spirit, five of levels 18 to 60 above it
- Game build: 1.60.1; the full build and the hotfix not recorded (each value is the snapshot from the character's last
  log-out)
- Date: late November 2026, when the API was read
- Pull request: #1371 (the data is in issue #1215)

The API's `mana_regen` is mana per 5 s while not casting. None of these characters wears MP5 gear, which the `equipment`
reply shows, so `mana_regen` is Spirit regen alone. The API rounds the value down to a whole number (37.5 reads 37,
133.75 reads 133).

Below 50 Spirit, `mana_regen` is 1.25 × Spirit, Spirit/4 a second:

| Class   | Spirit | API `mana_regen` | 1.25 × Spirit | 5 × (6.25 + Spirit/8) |
| ------- | -----: | ---------------: | ------------: | --------------------: |
| Druid   |     37 |               46 |         46.25 |                  54.4 |
| Hunter  |     36 |               45 |         45.00 |                  53.8 |
| Mage    |     36 |               45 |         45.00 |                  53.8 |
| Paladin |     30 |               37 |         37.50 |                  50.0 |
| Paladin |     29 |               36 |         36.25 |                  49.4 |
| Priest  |     45 |               56 |         56.25 |                  59.4 |
| Shaman  |     44 |               55 |         55.00 |                  58.8 |

Above 50 Spirit, `mana_regen` is 5 × (6.25 + Spirit/8):

| Class   | Spirit | API `mana_regen` | 5 × (6.25 + Spirit/8) | 1.25 × Spirit |
| ------- | -----: | ---------------: | --------------------: | ------------: |
| Priest  |     54 |               65 |                  65.0 |          67.5 |
| Hunter  |     99 |               93 |                  93.1 |         123.8 |
| Mage    |    136 |              116 |                 116.3 |         170.0 |
| Druid   |    164 |              133 |                 133.8 |         205.0 |
| Warlock |    211 |              163 |                 163.1 |         263.8 |
