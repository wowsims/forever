import { healingTargetDummies } from '@features/encounter/model/target_dummies';
import { APLRotation, APLRotation_Type as APLRotationType } from '@generated/proto/apl';
import { Cooldowns, ItemSwap, Profession, Spec } from '@generated/proto/common';
import type { Player } from '@sim/player/player';
import { Stats } from '@sim/proto/stats';
import type { StatSweepSettings } from '@sim/settings/stat_sweep_settings';
import type { StatWeightActionSettings } from '@sim/settings/stat_weight_settings';
import type { IndividualSimHost } from '@sim/sim_host';
import type { IndividualSimUIConfig } from '@sim/spec_config';
import { batch } from '@sim/state/batch';
import { envelopeRefStat, REF_STAT_KINDS, type RefStats } from '@sim/state/serialization';

import { applyBuild } from './apply_build';

export type DefaultsHost<SpecType extends Spec> = IndividualSimHost<SpecType> & {
	readonly statWeightActionSettings: StatWeightActionSettings;
	readonly statSweepSettings: StatSweepSettings;
};

export function applyDefaultRotation<SpecType extends Spec>(player: Player<SpecType>, config: IndividualSimUIConfig<SpecType>) {
	batch(() => {
		const defaultRotationType = config.defaults.rotationType || APLRotationType.TypeAuto;

		// A TypeAPL spec ships its own priority list. Setting only the type would load
		// it with an empty APL, and nothing backfills it afterwards.
		if (defaultRotationType === APLRotationType.TypeAPL && config.defaults.aplRotation) {
			player.setAplRotation(APLRotation.create(config.defaults.aplRotation));
			return;
		}

		player.setAplRotation(
			APLRotation.create({
				type: defaultRotationType,
			}),
		);

		if (!config.defaults.simpleRotation) {
			return;
		}

		const defaultSimpleRotation = config.defaults.simpleRotation || player.specTypeFunctions.rotationCreate();
		player.setSimpleRotation(defaultSimpleRotation);
		player.setSimpleCooldowns(
			Cooldowns.create({
				hpPercentForDefensives: player.playerSpec.isTankSpec ? 0.4 : 0,
			}),
		);
	});
}

export function applyEmptyAplRotation<SpecType extends Spec>(player: Player<SpecType>) {
	batch(() => {
		player.setAplRotation(
			APLRotation.create({
				type: APLRotationType.TypeAPL,
			}),
		);
	});
}

/**
 * The EP reference stats a page starts with: those its defaults.siml names, else the spec's DPS and tank ones. Without
 * a tank one the EP dialog reads StatArmor.
 */
export const defaultRefStats = (config: IndividualSimUIConfig<any>): RefStats => {
	const file = config.defaults.settings;
	return {
		dpsRefStat: (file && envelopeRefStat(file, 'dpsRefStat')) ?? config.dpsRefStat,
		healRefStat: file && envelopeRefStat(file, 'healRefStat'),
		tankRefStat: (file && envelopeRefStat(file, 'tankRefStat')) ?? config.tankRefStat,
	};
};

// `host` rather than its parts: this runs from the persistence load queued on the first
// `waitForInit()`, by which time the constructor has set `reforger`. Capturing `reforger` up front
// would silently skip the reforge defaults.
export function applyIndividualDefaults<SpecType extends Spec>(host: DefaultsHost<SpecType>) {
	const { player, sim, individualConfig: config } = host;
	batch(() => {
		const tankSpec = player.getPlayerSpec().isTankSpec;
		const healingSpec = player.getPlayerSpec().isHealingSpec;

		player.applySharedDefaults();
		player.setRace(config.defaults.other?.race || player.getPlayerClass().races[0]);
		player.setGear(sim.db.lookupEquipmentSpec(config.defaults.gear));
		const { itemSwap } = config.defaults;
		player.itemSwapSettings.setItemSwapSettings(!!itemSwap, sim.db.lookupItemSwap(itemSwap ?? ItemSwap.create()));
		player.setConsumes(config.defaults.consumables);
		applyDefaultRotation(player, config);
		player.setTalentsString(config.defaults.talents.talentsString);
		player.setSpecOptions(config.defaults.specOptions);
		player.setBuffs(config.defaults.individualBuffs);
		player.getParty()!.setBuffs(config.defaults.partyBuffs);
		player.getRaid()!.setBuffs(config.defaults.raidBuffs);
		player.setEpWeights(config.defaults.epWeights);
		const refStats = defaultRefStats(config);
		for (const kind of REF_STAT_KINDS) player.setRefStat(kind, refStats[kind]);

		const defaultRatios = player.getDefaultEpRatios(tankSpec, healingSpec);
		player.setEpRatios(defaultRatios);
		player.setProfession1(config.defaults.other?.profession1 || Profession.Engineering);

		if (config.defaults.other?.profession2 === undefined) {
			player.setProfession2(Profession.ProfessionUnknown);
		} else {
			player.setProfession2(config.defaults.other.profession2);
		}

		player.setDistanceFromTarget(config.defaults.other?.distanceFromTarget || 0);
		player.setChannelClipDelay(config.defaults.other?.channelClipDelay || 0);
		player.setChannelClipDelayMax(config.defaults.other?.channelClipDelayMax || 0);
		// A stated reaction without a top stays fixed, as the sim reads it. None stated keeps the shared 150 to 350 ms.
		if (config.defaults.other?.reactionTime) {
			player.setReactionTime(config.defaults.other.reactionTime);
			player.setReactionTimeMax(config.defaults.other.reactionTimeMax || 0);
		}
		// A spec whose defaults come from defaults.siml states where it stands, its dummies and its tanks there.
		const fromFile = !!config.defaults.settings;
		if (fromFile) player.setInFrontOfTarget(!!config.defaults.other?.inFrontOfTarget);

		host.reforger?.applyDefaults();

		// defaults.siml writes the count in raid_buffs:, and leaves 0 out. A healer's count follows its healing assignment.
		if (healingSpec) {
			sim.raid.setTargetDummies(healingTargetDummies(sim.raid.getHealingSettings()));
		} else {
			sim.raid.setTargetDummies(fromFile ? config.defaults.settings!.targetDummies : 0);
		}
		if (config.defaults.encounter?.encounter) {
			sim.encounter.fromProto(config.defaults.encounter.encounter);
		} else {
			sim.encounter.applyDefaults();
		}
		if (config.defaults.other?.healingModel) {
			player.setHealingModel(config.defaults.other.healingModel);
		}
		sim.raid.setDebuffs(config.defaults.debuffs);
		sim.applyDefaults(tankSpec, healingSpec);

		if (config.defaults.other?.iterationCount) {
			sim.setIterations(config.defaults.other!.iterationCount!);
		}

		if (fromFile) {
			sim.raid.setTanks(config.defaults.other?.tanks ?? []);
		} else if (tankSpec) {
			sim.raid.setTanks([player.makeUnitReference()]);
		} else {
			sim.raid.setTanks([]);
		}

		host.statWeightActionSettings.applyDefaults();
		host.statSweepSettings.applyDefaults();

		applyFileDefaults(host);

		if (config.defaultBuild) {
			applyBuild(config.defaultBuild, host);
		}
	});
}

// What the spec's defaults.siml sets that has no field of its own in `defaults`.
function applyFileDefaults<SpecType extends Spec>({ player, reforger, individualConfig: config }: DefaultsHost<SpecType>) {
	const settings = config.defaults.settings;
	if (!settings) {
		return;
	}
	const file = settings.player;
	if (file?.cooldowns) player.setSimpleCooldowns(file.cooldowns);
	if (file?.bonusStats) player.setBonusStats(Stats.fromProto(file.bonusStats));
	if (settings.epRatios.length) player.setEpRatios(settings.epRatios);
	if (settings.reforgeSettings) reforger?.applyPresetSettings(settings.reforgeSettings);
}
