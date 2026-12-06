# EV-0099: A Sinister Strike leaves Riposte usable

- Claim: a Sinister Strike does not spend Riposte's window; only Riposte's own cast does.
- Sources: observed in game; nothing else recorded
- Game build: not recorded
- Date: not recorded
- Pull request: #802

The pull request states that row 5302 carries one charge, used by any melee ability, which the sim does not model. It
also states that in game a Sinister Strike leaves Riposte usable. Revenge and Mongoose Bite read the same row and share
the gap. No count or log is recorded.
