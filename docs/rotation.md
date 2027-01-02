# The rotation at a cast end

The rotation (the APL) picks what follows a hardcast at the cast end, before the cast's outcome applies.
A player with spell queueing commits to the next cast before the current one lands and only sees the
result afterwards. The sim does the same.

## The flow

```mermaid
flowchart TD
    A[A hardcast that holds the rotation ends] --> B[Pick: the rotation looks before the cast lands]
    B --> C{Is the first ready action a cast?}
    C -- yes --> D[Queue it for the cast end; the pick stops]
    C -- no --> E[Nothing queued]
    D --> F[The cast lands: hit roll, damage, procs, debuffs]
    E --> F
    F --> G[Cast-end pass, with the outcome visible]
    G --> H{A pick is queued?}
    H -- no --> I[Normal look: the first ready action goes]
    H -- yes --> J{A major cooldown is ready?}
    J -- none --> K[The pick goes off at once]
    J -- off the GCD --> L[The cooldown goes, then the pick]
    J -- on the GCD --> M[The cooldown takes the pick's place]
    K --> N[The pass goes on: explosives, actions off the GCD]
    L --> N
    M --> N
    I --> N
    N --> O[Next look at the GCD end or the next cast end]
```

A hardcast holds the rotation when it is the player's, longer than the GCD and not a channel. Pets,
enemies, channels, casts the GCD outlasts and interactive sims decide after the cast lands, at the GCD
end. A prepull cast ending at the pull picks at 0, before it lands.

The cast-end pass asks the entries that can be a major cooldown:

- Autocast Other Cooldowns.
- A Cast Spell or Channel Spell of a spell flagged as a major cooldown.
- A Schedule of a major cooldown.
- A Sequence whose next step is a major cooldown.
- A Strict Sequence whose first step is a major cooldown.
- A group reference holding any of these.

When none is ready, the queued pick goes off without a scan of the list. The pick itself never queues a major
cooldown: every major cooldown decides at the cast end, with the outcome visible.

The caster stands still until the cast has landed. If the first ready action is a walk, the pick queues nothing and the
walk starts in the cast-end pass. These actions are a walk:

- A Move or a Move Duration.
- A Schedule of a walk.
- A group reference whose first ready action is a walk.
- A Sequence or a Strict Sequence whose next step is a walk.

A line above the walk can still go first in the cast-end pass. If the pick queued a cast from a line above the walk and
that cast is ready at the cast end, the walk waits for it. A Strict Sequence that is already running reads no other
line, so its walk goes first.

A Sequence, Strict Sequence or Strict Multidot step queued by the pick lets a major cooldown go ahead
of it in the same way. If a Strict Sequence's next step is a ready major cooldown or a spell off the GCD,
the sequence keeps control through the pick. It casts that step in the cast-end pass.

A step of a Strict Sequence that casts nothing itself, such as a walk, goes at once, even while the GCD runs. A group
step runs one action, the first that is ready. With a spell on the GCD above a spell off it, the group runs the second
while the GCD runs, and the sequence goes on without the first.

A Strict Sequence ranks against the pick by its line in the priority list:

- Until the pick goes off, a Strict Sequence on the pick's line or below it is not ready. A pick due at the cast end
  and one queued for a cooldown that ends a moment later both hold it back.
- A Strict Sequence on a line above the pick starts in the cast-end pass, such as Presence of Mind with
  Arcane Wrath. Its later steps, on the GCD or off it, go before the pick. The pick is dropped, and the
  rotation picks again once the sequence is done.

## What the pick sees

The pick reads the running cast as landed as it was meant to:

| Read                                                                        | At the pick                                 |
| --------------------------------------------------------------------------- | ------------------------------------------- |
| The cast's own dot (`Dot Is Active`, `Dot Remaining Time`, Multidot)        | up, with a fresh duration from the cast end |
| The aura with the cast's own id (`Aura Is Active`, `Aura Remaining Time`)   | up; a stacking aura has one stack more      |
| The cast's cooldown and shared cooldown (`Spell Is Ready`, `Time To Ready`) | running from the cast end                   |
| `Current Mana`, `Current Mana %`                                            | after the cast's cost                       |
| `Spell Is Casting` of that spell                                            | true                                        |
| Everything that happened before the cast end                                | as it is                                    |
| A dot or aura that runs out at the cast end                                 | down                                        |

The pick does not see what the landing decides:

- The hit roll.
- The damage.
- A proc the landing triggers.
- A stack the landing adds to or takes from an aura with another id.
- A debuff with another id.

## Which lines need `Spell Is Casting`

`not(Spell Is Casting(X))` on a line means: decide this line after X lands. The pick at X's end sees
the guard false, so it queues nothing. Once X lands, a normal look runs at the same timestamp with the
outcome visible. The line decides then, at no cost in time. An APL check assumes the cast lands and
hits: the player cannot see a miss or a resist and queue again in the same tick.

If a line refreshes the cast's own dot, it needs no guard. `Cast Immolate if not(Dot Is Active(Immolate))`
and a Strict Multidot read the running Immolate as landed and wait.

If a line reads an aura with another id that the running cast's landing changes, guard it with
`not(Spell Is Casting(X))`. Without the guard, it re-queues the same spell:

| Line                                           | Why the guard                           |
| ---------------------------------------------- | --------------------------------------- |
| Searing Pain if Demonic Brand is down          | the brand is a proc of the landing      |
| Pyroblast at 3 Heating Up stacks               | the landing Pyroblast spends the stacks |
| Scorch at 4 Fire Vulnerability stacks          | the landing Scorch adds the fifth       |
| Arcane Blast when its buff is about to run out | the landing Arcane Blast refreshes it   |
| Starfire on the last Eclipse stack             | the landing Starfire spends it          |

If a line must re-queue the spell behind itself, leave it unguarded:

- A filler (Shadow Bolt after Shadow Bolt).
- Scorch while it builds the first four stacks.
- Arcane Blast while it builds its own stacks.

## Where this lives

- `sim/core/gcd.go`: `pickAtCastEnd` and `hardcastHoldsRotation`.
- `sim/core/spell_queueing.go`: the spell queued after the hardcast, `queuedSpellDue` and `castDueQueuedSpell`.
- `sim/core/apl.go`: the cast-end pass, `majorCooldownMayGo`, `isMajorCooldown` and `startsWalk`.
- `sim/core/apl_values_aura.go`: `readLanding`, the own dot and aura readings.
- `sim/core/spell.go`: `rotationTimeToReady`, the own cooldown reading.
- `sim/core/apl_values_spell.go`: `Spell Is Casting`.
