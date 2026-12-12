import {
	AreaType,
	Encounter as EncounterProto,
	MobType,
	PresetEncounter,
	PresetTarget,
	SpellSchool,
	Stat,
	Target as TargetProto,
	TargetInput,
} from '@generated/proto/common';

import { ENCOUNTER_DEFAULTS } from '../constants/encounter';
import * as Mechanics from '../constants/mechanics';
import { CURRENT_API_VERSION } from '../constants/other';
import { UnitMetadataList } from '../player/player';
import type { Database } from '../proto/database';
import { Stats } from '../proto/stats';
import { Sim } from '../sim';
import { batch } from '../state/batch';
import { EncounterSlice, SimStore } from '../state/sim_store';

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

// What applying a preset sets. A preset's target proto is owned by `sim.db` and shared by every encounter naming that
// preset, so the targets are clones. The zone is the first target's NPC zone when that zone has area types.
export const presetChanges = (
	db: Database | undefined,
	preset: PresetEncounter,
): Pick<EncounterProto, 'targets'> & Partial<Pick<EncounterProto, 'zoneId' | 'areaTypes'>> => {
	const targets = preset.targets.map(presetTarget => (presetTarget.target ? TargetProto.clone(presetTarget.target) : TargetProto.create()));
	const zoneId = db?.getNpc(preset.targets[0]?.target?.id ?? 0)?.zoneId ?? 0;
	const areaTypes = zoneId ? db?.getZone(zoneId)?.areaTypes : undefined;
	return areaTypes?.length ? { targets, zoneId, areaTypes: areaTypeSet(areaTypes) } : { targets };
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
		this.set({ targets: newTargets === this.enc.targets ? newTargets.slice() : newTargets });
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
		return preset.targets.length == targets.length && targets.every((t, i) => TargetProto.equals(t, preset.targets[i].target));
	}

	applyPreset(preset: PresetEncounter) {
		const { targets, zoneId, areaTypes } = presetChanges(this.sim.db, preset);
		this.set({ targets });
		if (zoneId && areaTypes) this.setAreaTypes(areaTypes, zoneId);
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
			apiVersion: CURRENT_API_VERSION,
		});
	}

	fromProto(proto: EncounterProto) {
		batch(() => {
			this.setDuration(proto.duration);
			this.setDurationVariation(proto.durationVariation);
			this.setExecuteProportion20(proto.executeProportion20);
			this.setExecuteProportion35(proto.executeProportion35);
			this.setAreaTypes(proto.areaTypes, proto.zoneId);
			this.setTimeOfDay(proto.timeOfDay);
			this.setSeason(proto.season);
			this.setInWater(proto.inWater);
			// Clone so edits in the Advanced Encounter picker cannot mutate the
			// saved entry's (or the config default's) own target protos.
			this.setTargets(proto.targets.map(t => TargetProto.clone(t)));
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
		// The database's Raid Target (sim/encounters/register_all.go) with BlockValue 54, the fallback when the database is missing.
		return TargetProto.create({
			id: 31146,
			name: 'Raid Target',
			level: Mechanics.BOSS_LEVEL,
			mobType: MobType.MobTypeUnknown,
			stats: Stats.fromMap({
				[Stat.StatArmor]: 3731,
				[Stat.StatAttackPower]: 450,
				[Stat.StatBlockValue]: 54,
				[Stat.StatHealth]: 1428900,
			}).asProtoArray(),
			minBaseDamage: 6780,
			damageSpread: 0.116,
			tankIndex: 0,
			swingSpeed: 3,
			suppressDodge: false,
			parryHaste: true,
			canCrush: true,
			dualWield: false,
			dualWieldPenalty: false,
			spellSchool: SpellSchool.SpellSchoolPhysical,
			targetInputs: new Array<TargetInput>(0),
		});
	}
}
