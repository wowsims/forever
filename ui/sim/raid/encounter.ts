import {
	AreaType,
	Encounter as EncounterProto,
	EncounterPlan,
	MobType,
	PresetEncounter,
	PresetTarget,
	Stat,
	Target as TargetProto,
} from '@generated/proto/common';

import { ENCOUNTER_DEFAULTS } from '../constants/encounter';
import { CURRENT_API_VERSION } from '../constants/other';
import { UnitMetadataList } from '../player/player';
import type { Database } from '../proto/database';
import { raidTargetProto } from '../proto/sim_tables_auto_gen';
import { Stats } from '../proto/stats';
import { targetMobType } from '../proto/target';
import { Sim } from '../sim';
import { batch } from '../state/batch';
import { EncounterSlice, patchSlice, SimStore } from '../state/sim_store';
import { arrayEquals } from '../utils/collections';

// A plan with an event in any lane, the test `newEncounterPlan` (sim/core/plan_runner.go) runs before it builds one.
export const planHasEvents = (plan: EncounterPlan | undefined): boolean => !!plan && !EncounterPlan.equals(plan, EncounterPlan.create());

// The plan points at targets by index. Following each old target object to its new position keeps a reorder
// intact, and a target replaced by a new object at the same index (a field edit, a preset) keeps its place. A
// target that is gone becomes -1 so validation flags it.
export const remapPlanTargets = (plan: EncounterPlan, oldTargets: ReadonlyArray<TargetProto>, newTargets: ReadonlyArray<TargetProto>): EncounterPlan => {
	const before = new Set(oldTargets);
	const after = new Set(newTargets);
	const remap = (index: number) => {
		const target = oldTargets[index];
		if (!target) return -1;
		if (after.has(target)) return newTargets.indexOf(target);
		const replacement = newTargets[index];
		return replacement && !before.has(replacement) ? index : -1;
	};
	// An empty PlanTargets means target 0, a position rather than an identity, so it stays as is.
	const next = EncounterPlan.clone(plan);
	next.downtimes.forEach(d => (d.targetIndex = remap(d.targetIndex)));
	next.tankSwaps.forEach(s => (s.targetIndex = remap(s.targetIndex)));
	next.enemyMoves.filter(m => !m.wave).forEach(m => (m.index = remap(m.index)));
	next.bossAbilities.forEach(a => (a.targetIndex = remap(a.targetIndex)));
	next.damageAmps.forEach(a => {
		if (a.targets) a.targets.targetIndices = a.targets.targetIndices.map(remap);
	});
	return EncounterPlan.equals(next, plan) ? plan : next;
};

// An encounter's area types are a set: duplicates and Unknown drop, and the order is the enum order.
const areaTypeSet = (areaTypes: ReadonlyArray<AreaType>): Array<AreaType> =>
	[...new Set(areaTypes)].filter(areaType => areaType != AreaType.AreaTypeUnknown).sort((a, b) => a - b);

export const TIMES_OF_DAY: ReadonlyArray<AreaType> = [AreaType.AreaTypeDay, AreaType.AreaTypeNight];

export const SEASONS: ReadonlyArray<AreaType> = [AreaType.AreaTypeSpring, AreaType.AreaTypeSummer, AreaType.AreaTypeAutumn, AreaType.AreaTypeWinter];

/** Whether the area is terrain, which a zone states. The time of day, the season and the water are settings of their own. */
export const isTerrain = (areaType: AreaType): boolean =>
	areaType !== AreaType.AreaTypeWater && !TIMES_OF_DAY.includes(areaType) && !SEASONS.includes(areaType);

/** Every area an effect can name that the encounter is in, as the sim reads it: the terrain, the time of day, the season and the water. */
export const encounterAreaTypes = ({
	areaTypes,
	timeOfDay,
	season,
	inWater,
}: Pick<EncounterSlice, 'areaTypes' | 'timeOfDay' | 'season' | 'inWater'>): Array<AreaType> =>
	areaTypeSet([...areaTypes, timeOfDay, season, ...(inWater ? [AreaType.AreaTypeWater] : [])]);

/** Each mob type among the targets once, in enum order. */
export const encounterMobTypes = ({ targets }: Pick<EncounterSlice, 'targets'>): Array<MobType> =>
	[...new Set(targets.map(targetMobType))].filter(mobType => mobType !== MobType.MobTypeUnknown).sort((a, b) => a - b);

// What applying a preset sets. A preset's target and plan protos are owned by `sim.db` and shared by every encounter
// naming that preset, so they are clones. The zone is the first target's NPC zone when that zone has area types.
export const presetChanges = (
	db: Database | undefined,
	preset: PresetEncounter,
): Pick<EncounterProto, 'targets'> & Partial<Pick<EncounterProto, 'duration' | 'durationVariation' | 'plan' | 'zoneId' | 'areaTypes'>> => {
	const targets = preset.targets.map(presetTarget => (presetTarget.target ? TargetProto.clone(presetTarget.target) : TargetProto.create()));
	const zoneId = db?.getNpc(preset.targets[0]?.target?.id ?? 0)?.zoneId ?? 0;
	const areaTypes = zoneId ? db?.getZone(zoneId)?.areaTypes : undefined;
	return {
		targets,
		...(preset.duration ? { duration: preset.duration, durationVariation: preset.durationVariation } : {}),
		...(preset.plan ? { plan: EncounterPlan.clone(preset.plan) } : {}),
		...(areaTypes?.length ? { zoneId, areaTypes: areaTypeSet(areaTypes) } : {}),
	};
};

/** A copy of the preset target with the distance and the side of the one it replaces, which no preset gives. */
export const presetTargetAt = (preset: PresetTarget, replaced?: TargetProto): TargetProto => {
	const { standsAt, side } = replaced ?? TargetProto.create();
	return { ...TargetProto.clone(preset.target ?? TargetProto.create()), standsAt, side };
};

/** An edited copy of the target. */
export const editedTarget = (target: TargetProto, modify: (target: TargetProto) => void): TargetProto => {
	const clone = TargetProto.clone(target);
	// A saved target can hold fewer stats than there are, and a write past its end leaves a hole no JSON can hold.
	clone.stats = new Stats(clone.stats).asProtoArray();
	modify(clone);
	return clone;
};

// Manages all the settings for an Encounter. State lives in the Zustand
// store's `encounter` slice.
export class Encounter {
	readonly sim: Sim;
	private readonly store: SimStore;

	targetsMetadata: UnitMetadataList;

	constructor(sim: Sim) {
		this.sim = sim;
		this.store = sim.store;
		// Seed the default target (initialization, not a change).
		this.store.setState(s => ({ encounter: { ...s.encounter, targets: [Encounter.defaultTargetProto()] } }));
		this.targetsMetadata = new UnitMetadataList();
	}

	private get enc(): EncounterSlice {
		return this.store.getState().encounter;
	}

	private set(patch: Partial<EncounterSlice>) {
		patchSlice(this.store, 'encounter', patch);
	}

	// Read-only access. The returned protos are live objects — do NOT mutate
	// them. Route all writes through setTargets/modifyTarget so change events fire.
	get primaryTarget(): TargetProto {
		return this.enc.targets[0];
	}

	getTargets(): Array<TargetProto> {
		return this.enc.targets;
	}

	getTarget(index: number): TargetProto | undefined {
		return this.enc.targets[index];
	}

	setTargets(newTargets: Array<TargetProto>) {
		// Always notifies: a same-reference write is stored as a fresh array so
		// subscribers still see a change.
		const targets = newTargets === this.enc.targets ? newTargets.slice() : newTargets;
		this.set({ targets, plan: remapPlanTargets(this.enc.plan, this.enc.targets, targets) });
	}

	getPlan(): EncounterPlan {
		return this.enc.plan;
	}
	setPlan(plan: EncounterPlan) {
		if (EncounterPlan.equals(plan, this.enc.plan)) return;
		this.set({ plan: EncounterPlan.clone(plan) });
	}
	hasPlan(): boolean {
		return planHasEvents(this.enc.plan);
	}

	// Target mutation with a single change event. Replace-on-write: the callback
	// gets a clone, which then replaces the original in a new targets array.
	modifyTarget(index: number, modify: (target: TargetProto) => void) {
		const targets = this.enc.targets.slice();
		if (!targets[index]) {
			// Old behavior for a missing target: the write went to a throwaway
			// object and the change event still fired.
			this.set({ targets });
			return;
		}
		targets[index] = editedTarget(targets[index], modify);
		this.set({ targets });
	}

	getName(): string {
		return this.enc.name;
	}
	setName(name: string) {
		if (name == this.enc.name) return;
		this.set({ name });
	}

	// Whether the encounter is the My encounters entry of its name, which an import of the same name is not.
	isMyEncounter(): boolean {
		return this.enc.myEncounter;
	}
	setMyEncounter(myEncounter: boolean) {
		if (myEncounter == this.enc.myEncounter) return;
		this.set({ myEncounter });
	}

	getDurationVariation(): number {
		return this.enc.durationVariation;
	}
	setDurationVariation(newDuration: number) {
		if (newDuration == this.enc.durationVariation) return;
		this.set({ durationVariation: newDuration });
	}

	getDuration(): number {
		return this.enc.duration;
	}
	setDuration(newDuration: number) {
		if (newDuration == this.enc.duration) return;
		this.set({ duration: newDuration });
	}

	getExecuteProportion20(): number {
		return this.enc.executeProportion20;
	}
	setExecuteProportion20(newExecuteProportion20: number) {
		if (newExecuteProportion20 == this.enc.executeProportion20) return;
		this.set({ executeProportion20: newExecuteProportion20 });
	}
	getExecuteProportion35(): number {
		return this.enc.executeProportion35;
	}
	setExecuteProportion35(newExecuteProportion35: number) {
		if (newExecuteProportion35 == this.enc.executeProportion35) return;
		this.set({ executeProportion35: newExecuteProportion35 });
	}

	getAreaTypes(): Array<AreaType> {
		return this.enc.areaTypes;
	}
	setAreaTypes(newAreaTypes: Array<AreaType>, zoneId = 0) {
		const areaTypes = areaTypeSet(newAreaTypes);
		const current = this.enc.areaTypes;
		if (arrayEquals(areaTypes, current) && zoneId == this.enc.zoneId) return;
		this.set({ areaTypes, zoneId });
	}

	getZoneId(): number {
		return this.enc.zoneId;
	}
	// An unknown zone (0 is Custom) keeps the set and clears the zone.
	setZone(zoneId: number) {
		const zone = zoneId ? this.sim.db.getZone(zoneId) : null;
		this.setAreaTypes(zone ? zone.areaTypes : this.enc.areaTypes, zone ? zoneId : 0);
	}

	getTimeOfDay(): AreaType {
		return this.enc.timeOfDay;
	}
	setTimeOfDay(timeOfDay: AreaType) {
		if (timeOfDay == this.enc.timeOfDay) return;
		this.set({ timeOfDay });
	}

	getSeason(): AreaType {
		return this.enc.season;
	}
	setSeason(season: AreaType) {
		if (season == this.enc.season) return;
		this.set({ season });
	}

	getInWater(): boolean {
		return this.enc.inWater;
	}
	setInWater(inWater: boolean) {
		if (inWater == this.enc.inWater) return;
		this.set({ inWater });
	}

	applyPresetTarget(preset: PresetTarget, index: number) {
		const targets = this.enc.targets.slice();
		targets[index] = presetTargetAt(preset, targets[index]);
		this.set({ targets });
	}

	toProto(): EncounterProto {
		const enc = this.enc;
		return EncounterProto.create({
			name: enc.name,
			myEncounter: enc.myEncounter,
			duration: enc.duration,
			durationVariation: enc.durationVariation,
			executeProportion20: enc.executeProportion20,
			executeProportion35: enc.executeProportion35,
			areaTypes: enc.areaTypes,
			zoneId: enc.zoneId,
			timeOfDay: enc.timeOfDay,
			season: enc.season,
			inWater: enc.inWater,
			targets: enc.targets,
			plan: this.hasPlan() ? enc.plan : undefined,
			apiVersion: CURRENT_API_VERSION,
		});
	}

	fromProto(proto: EncounterProto) {
		batch(() => {
			this.setName(proto.name);
			this.setMyEncounter(proto.myEncounter);
			this.setDuration(proto.duration);
			this.setDurationVariation(proto.durationVariation);
			this.setExecuteProportion20(proto.executeProportion20);
			this.setExecuteProportion35(proto.executeProportion35);
			this.setAreaTypes(proto.areaTypes, proto.zoneId);
			this.setTimeOfDay(proto.timeOfDay);
			this.setSeason(proto.season);
			this.setInWater(proto.inWater);
			// Clone so the planner's target edits cannot mutate the
			// saved entry's (or the config default's) own target protos.
			this.setTargets(proto.targets.map(t => TargetProto.clone(t)));
			// After the targets, whose reindexing would otherwise rewrite the loaded plan.
			this.setPlan(proto.plan ?? EncounterPlan.create());
		});
	}

	applyDefaults() {
		this.fromProto(Encounter.defaultEncounterProto());
	}

	static defaultEncounterProto(numTargets = 1): EncounterProto {
		return EncounterProto.create({
			...ENCOUNTER_DEFAULTS,
			targets: Array.from({ length: numTargets }, () => Encounter.defaultTargetProto()),
			// Hyjal Summit, where the Natural flasks' zone bonus works, with its areas.
			zoneId: 16597,
			areaTypes: [AreaType.AreaTypeForestGrassland, AreaType.AreaTypeMountainous],
			apiVersion: CURRENT_API_VERSION,
		});
	}

	static defaultTargetProto(): TargetProto {
		// The database's Raid Target with BlockValue 54, the fallback when the database is missing.
		const target = raidTargetProto();
		target.stats[Stat.StatBlockValue] = 54;
		return target;
	}
}
