import { AreaType, Encounter as EncounterProto, EncounterPlan, PresetEncounter, PresetTarget, Stat, Target as TargetProto } from '@generated/proto/common';

import { ENCOUNTER_DEFAULTS } from '../constants/encounter';
import { CURRENT_API_VERSION } from '../constants/other';
import { UnitMetadataList } from '../player/player';
import type { Database } from '../proto/database';
import { raidTargetProto } from '../proto/sim_tables_auto_gen';
import { Sim } from '../sim';
import { batch } from '../state/batch';
import { EncounterSlice, SimStore } from '../state/sim_store';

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
	const moved = (index: number) => remap(index) !== index;
	const touched =
		plan.downtimes.some(d => moved(d.targetIndex)) ||
		plan.tankSwaps.some(s => moved(s.targetIndex)) ||
		plan.bossAbilities.some(a => moved(a.targetIndex)) ||
		plan.damageAmps.some(a => a.targets?.targetIndices.some(moved));
	// An empty PlanTargets means target 0, a position rather than an identity, so it stays as is.
	if (!touched) return plan;

	const next = EncounterPlan.clone(plan);
	next.downtimes.forEach(d => (d.targetIndex = remap(d.targetIndex)));
	next.tankSwaps.forEach(s => (s.targetIndex = remap(s.targetIndex)));
	next.bossAbilities.forEach(a => (a.targetIndex = remap(a.targetIndex)));
	next.damageAmps.forEach(a => {
		if (a.targets) a.targets.targetIndices = a.targets.targetIndices.map(remap);
	});
	return next;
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

// What applying a preset sets. A preset's target and plan protos are owned by `sim.db` and shared by every encounter
// naming that preset, so they are clones, and a preset without a plan clears the current one. The zone is the first
// target's NPC zone when that zone has area types. A duration or variation of 0 keeps the current one.
export const presetChanges = (
	db: Database | undefined,
	preset: PresetEncounter,
): Pick<EncounterProto, 'targets'> & { plan: EncounterPlan } & Partial<Pick<EncounterProto, 'zoneId' | 'areaTypes' | 'duration' | 'durationVariation'>> => {
	const targets = preset.targets.map(presetTarget => (presetTarget.target ? TargetProto.clone(presetTarget.target) : TargetProto.create()));
	const plan = preset.plan ? EncounterPlan.clone(preset.plan) : EncounterPlan.create();
	const zoneId = db?.getNpc(preset.targets[0]?.target?.id ?? 0)?.zoneId ?? 0;
	const areaTypes = zoneId ? db?.getZone(zoneId)?.areaTypes : undefined;
	return {
		targets,
		plan,
		...(areaTypes?.length ? { zoneId, areaTypes: areaTypeSet(areaTypes) } : {}),
		...(preset.duration > 0 ? { duration: preset.duration } : {}),
		...(preset.durationVariation > 0 ? { durationVariation: preset.durationVariation } : {}),
	};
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
		this.store.setState(s => ({ encounter: { ...s.encounter, ...patch } }));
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
	// A fight with a plan: the plan holds an event in any lane, the test `newEncounterPlan` (sim/core/plan_runner.go)
	// runs before it builds one.
	hasPlan(): boolean {
		const d = this.enc.plan;
		return (
			d.downtimes.length + d.bossHealth.length + d.addWaves.length + d.moves.length + d.damageAmps.length + d.bossAbilities.length + d.tankSwaps.length >
			0
		);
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
		const clone = TargetProto.clone(targets[index]);
		modify(clone);
		targets[index] = clone;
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
		const sameSet = areaTypes.length == current.length && areaTypes.every((areaType, i) => areaType == current[i]);
		if (sameSet && zoneId == this.enc.zoneId) return;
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

	matchesPreset(preset: PresetEncounter): boolean {
		const targets = this.enc.targets;
		// A preset has no name, and one without a plan matches an empty one.
		return (
			!this.enc.name &&
			preset.targets.length == targets.length &&
			targets.every((t, i) => TargetProto.equals(t, preset.targets[i].target)) &&
			EncounterPlan.equals(this.enc.plan, preset.plan ?? EncounterPlan.create())
		);
	}

	applyPreset(preset: PresetEncounter) {
		// The preset's plan replaces the current one together with the targets.
		const { targets, plan, zoneId, areaTypes, duration, durationVariation } = presetChanges(this.sim.db, preset);
		this.set({ name: '', myEncounter: false, targets, plan });
		if (zoneId && areaTypes) this.setAreaTypes(areaTypes, zoneId);
		if (duration !== undefined) this.setDuration(duration);
		if (durationVariation !== undefined) this.setDurationVariation(durationVariation);
		const healingModel = preset.healingModel;
		if (healingModel) {
			for (const player of this.sim.raid.getActivePlayers()) {
				if (player.playerSpec.isTankSpec) player.setHealingModel(healingModel);
			}
		}
	}

	applyPresetTarget(preset: PresetTarget, index: number) {
		const targets = this.enc.targets.slice();
		targets[index] = preset.target ? TargetProto.clone(preset.target) : TargetProto.create();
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
