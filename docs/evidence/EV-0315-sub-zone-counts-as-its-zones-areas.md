# EV-0315: A sub-zone counts as the areas of the zone it lies in

- Claim: A sub-zone counts in game as its own areas and as the areas of every zone it lies in, so an effect that needs
  an area holds there when only the parent zone lists that area.
- Sources: a screenshot and a VOD of one Hyjal Summit raid, posted on the pull request by the player who wore the
  trinket (https://www.youtube.com/watch?v=TsGubu8AUyM)
- Game build: not recorded
- Date: posted 2026-12-18; the raid's date is not recorded
- Pull request: #1686

## Method

Wear Cleansed Vilebranch Medallion (270275), which grants Authority only in Forest and Grassland areas. Fight the boss
that stands in The Undergrove (16805). The game files give The Undergrove Swamp, Haunted and Cavernous, and its parent
zone Hyjal Summit (16597) Forest and Grassland and Mountainous. Watch whether Authority is up.

## Findings

- The Undergrove: Authority is up at the boss, so the sub-zone counts as Forest and Grassland, an area only Hyjal Summit
  lists.
- Hyjal Summit: the VOD shows Authority up for the whole raid while the trinket was worn.
