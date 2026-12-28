# R-0031: An APL aura condition reads an aura only once it is active

- Skill: wowsims-core-mechanics
- Code: `sim/core/aura_helpers.go`
- Pull request: #638
- Evidence: not needed: a sim design choice

An APL aura condition reads an aura only once the aura is active. A ProcTrigger declares no pending aura. If a proc
must land in the same batch as its hit, set `TriggerImmediately`. Set it only with log proof.
