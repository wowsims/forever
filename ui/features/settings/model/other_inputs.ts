import { UnitReference } from '@generated/proto/common';
import i18n from '@i18n/config';
import { tankIndexOptions } from '@i18n/localization';
import { Player } from '@sim/player/player';
import { emptyUnitReference } from '@sim/proto/utils';

const INPUT_DELAY_FIELDS = ['reactionTime', 'reactionTimeMax', 'channelClipDelay', 'channelClipDelayMax'] as const;
// The healing-model inputs below are enabled only while the player is one of the
// raid's tanks, so they have to re-evaluate on a tank-assignment change as well as
// on their own value.
const HEALING_MODEL_FIELDS = ['healingModel', 'raid:tanks', 'ui:showHealingModel'] as const;

// A tank spec's page always shows the tank and healing model inputs. Any other page shows the tank inputs while the
// Sim settings show threat and tank options, and the healing model's while they show the healing model.
const showsTankInputs = (player: Player<any>) => player.getPlayerSpec().isTankSpec || player.sim.getShowThreatMetrics();
const showsHealingModel = (player: Player<any>) => player.getPlayerSpec().isTankSpec || player.sim.getShowHealingModel();

export const InputDelay = {
	id: 'input-delay',
	type: 'number' as const,
	label: i18n.t('settings_tab.other.input_delay.label'),
	labelTooltip: i18n.t('settings_tab.other.input_delay.tooltip'),
	storeField: INPUT_DELAY_FIELDS,
	getValue: (player: Player<any>) => player.getReactionTime(),
	setValue: (player: Player<any>, newValue: number) => {
		player.setReactionTime(newValue);
	},
};

export const InputDelayMax = {
	id: 'input-delay-max',
	type: 'number' as const,
	label: i18n.t('settings_tab.other.input_delay_max.label'),
	labelTooltip: i18n.t('settings_tab.other.input_delay_max.tooltip'),
	storeField: INPUT_DELAY_FIELDS,
	getValue: (player: Player<any>) => player.getReactionTimeMax(),
	setValue: (player: Player<any>, newValue: number) => {
		player.setReactionTimeMax(newValue);
	},
};

export const ChannelClipDelay = {
	id: 'channel-clip-delay',
	type: 'number' as const,
	label: i18n.t('settings_tab.other.channel_clip_delay.label'),
	labelTooltip: i18n.t('settings_tab.other.channel_clip_delay.tooltip'),
	storeField: INPUT_DELAY_FIELDS,
	getValue: (player: Player<any>) => player.getChannelClipDelay(),
	setValue: (player: Player<any>, newValue: number) => {
		player.setChannelClipDelay(newValue);
	},
};

export const ChannelClipDelayMax = {
	id: 'channel-clip-delay-max',
	type: 'number' as const,
	label: i18n.t('settings_tab.other.channel_clip_delay_max.label'),
	labelTooltip: i18n.t('settings_tab.other.channel_clip_delay_max.tooltip'),
	storeField: INPUT_DELAY_FIELDS,
	getValue: (player: Player<any>) => player.getChannelClipDelayMax(),
	setValue: (player: Player<any>, newValue: number) => {
		player.setChannelClipDelayMax(newValue);
	},
};

export const InFrontOfTarget = {
	id: 'in-front-of-target',
	type: 'boolean' as const,
	label: i18n.t('settings_tab.other.in_front_of_target.label'),
	labelTooltip: i18n.t('settings_tab.other.in_front_of_target.tooltip'),
	storeField: 'inFrontOfTarget' as const,
	getValue: (player: Player<any>) => player.getInFrontOfTarget(),
	setValue: (player: Player<any>, newValue: boolean) => {
		player.setInFrontOfTarget(newValue);
	},
};

export const DistanceFromTarget = {
	id: 'distance-from-target',
	type: 'number' as const,
	float: true,
	maxDecimalDigits: 2,
	positive: true,
	label: i18n.t('settings_tab.other.distance_from_target.label'),
	labelTooltip: i18n.t('settings_tab.other.distance_from_target.tooltip'),
	storeField: 'distanceFromTarget' as const,
	getValue: (player: Player<any>) => player.getDistanceFromTarget(),
	setValue: (player: Player<any>, newValue: number) => {
		player.setDistanceFromTarget(newValue);
	},
};

export const TankAssignment = {
	id: 'tank-assignment',
	type: 'enum' as const,
	label: i18n.t('settings_tab.other.tank_assignment.label'),
	labelTooltip: i18n.t('settings_tab.other.tank_assignment.tooltip'),
	values: tankIndexOptions(),
	storeField: ['raid:tanks', 'ui:showThreatMetrics'] as const,
	showWhen: (player: Player<any>) => player.sim.getShowThreatMetrics(),
	getValue: (player: Player<any>) => (player.getRaid()?.getTanks() || []).findIndex(tank => UnitReference.equals(tank, player.makeUnitReference())),
	setValue: (player: Player<any>, newValue: number) => {
		const newTanks = [];
		if (newValue != -1) {
			for (let i = 0; i < newValue; i++) {
				newTanks.push(emptyUnitReference());
			}
			newTanks.push(player.makeUnitReference());
		}
		player.getRaid()!.setTanks(newTanks);
	},
};

export const IncomingHps = {
	id: 'incoming-hps',
	type: 'number' as const,
	label: i18n.t('settings_tab.other.incoming_hps.label'),
	labelTooltip: i18n.t('settings_tab.other.incoming_hps.tooltip'),
	storeField: HEALING_MODEL_FIELDS,
	showWhen: showsHealingModel,
	getValue: (player: Player<any>) => player.getHealingModel().hps,
	setValue: (player: Player<any>, newValue: number) => {
		const healingModel = player.getHealingModel();
		healingModel.hps = newValue;
		player.setHealingModel(healingModel);
	},
	enableWhen: (player: Player<any>) => (player.getRaid()?.getTanks() || []).find(tank => UnitReference.equals(tank, player.makeUnitReference())) != null,
};

export const HealingCadence = {
	id: 'healing-cadence',
	type: 'number' as const,
	float: true,
	label: i18n.t('settings_tab.other.healing_cadence.label'),
	labelTooltip: i18n.t('settings_tab.other.healing_cadence.tooltip'),
	storeField: HEALING_MODEL_FIELDS,
	showWhen: showsHealingModel,
	getValue: (player: Player<any>) => player.getHealingModel().cadenceSeconds,
	setValue: (player: Player<any>, newValue: number) => {
		const healingModel = player.getHealingModel();
		healingModel.cadenceSeconds = newValue;
		player.setHealingModel(healingModel);
	},
	enableWhen: (player: Player<any>) => (player.getRaid()?.getTanks() || []).find(tank => UnitReference.equals(tank, player.makeUnitReference())) != null,
};

export const HealingCadenceVariation = {
	id: 'healing-cadence-variation',
	type: 'number' as const,
	float: true,
	label: i18n.t('settings_tab.other.healing_cadence_variation.label'),
	labelTooltip: i18n.t('settings_tab.other.healing_cadence_variation.tooltip'),
	storeField: HEALING_MODEL_FIELDS,
	showWhen: showsHealingModel,
	getValue: (player: Player<any>) => player.getHealingModel().cadenceVariation,
	setValue: (player: Player<any>, newValue: number) => {
		const healingModel = player.getHealingModel();
		healingModel.cadenceVariation = newValue;
		player.setHealingModel(healingModel);
	},
	enableWhen: (player: Player<any>) => (player.getRaid()?.getTanks() || []).find(tank => UnitReference.equals(tank, player.makeUnitReference())) != null,
};

export const AbsorbFrac = {
	id: 'healing-model-absorb-frac',
	type: 'number' as const,
	float: true,
	label: i18n.t('settings_tab.other.absorb_frac.label'),
	labelTooltip: i18n.t('settings_tab.other.absorb_frac.tooltip'),
	storeField: ['healingModel', 'ui:showHealingModel'] as const,
	showWhen: showsHealingModel,
	getValue: (player: Player<any>) => player.getHealingModel().absorbFrac * 100,
	setValue: (player: Player<any>, newValue: number) => {
		const healingModel = player.getHealingModel();
		healingModel.absorbFrac = newValue / 100;
		player.setHealingModel(healingModel);
	},
};

export const BurstWindow = {
	id: 'burst-window',
	type: 'number' as const,
	float: false,
	label: i18n.t('settings_tab.other.burst_window.label'),
	labelTooltip: i18n.t('settings_tab.other.burst_window.tooltip'),
	storeField: HEALING_MODEL_FIELDS,
	showWhen: showsHealingModel,
	getValue: (player: Player<any>) => player.getHealingModel().burstWindow,
	setValue: (player: Player<any>, newValue: number) => {
		const healingModel = player.getHealingModel();
		healingModel.burstWindow = newValue;
		player.setHealingModel(healingModel);
	},
	enableWhen: (player: Player<any>) => (player.getRaid()?.getTanks() || []).find(tank => UnitReference.equals(tank, player.makeUnitReference())) != null,
};

export const InspirationUptime = {
	id: 'inspiration-uptime',
	type: 'number' as const,
	float: true,
	label: i18n.t('settings_tab.other.inspiration_uptime.label'),
	labelTooltip: i18n.t('settings_tab.other.inspiration_uptime.tooltip'),
	storeField: HEALING_MODEL_FIELDS,
	showWhen: showsHealingModel,
	getValue: (player: Player<any>) => player.getHealingModel().inspirationUptime * 100,
	setValue: (player: Player<any>, newValue: number) => {
		const healingModel = player.getHealingModel();
		healingModel.inspirationUptime = newValue / 100;
		player.setHealingModel(healingModel);
	},
	enableWhen: (player: Player<any>) => (player.getRaid()?.getTanks() || []).find(tank => UnitReference.equals(tank, player.makeUnitReference())) != null,
};

export const HpPercentForDefensives = {
	id: 'hp-percent-for-defensives',
	type: 'number' as const,
	float: true,
	label: i18n.t('settings_tab.other.hp_percent_for_defensives.label'),
	labelTooltip: i18n.t('settings_tab.other.hp_percent_for_defensives.tooltip'),
	storeField: ['rotation', 'ui:showThreatMetrics'] as const,
	showWhen: showsTankInputs,
	getValue: (player: Player<any>) => player.getSimpleCooldowns().hpPercentForDefensives * 100,
	setValue: (player: Player<any>, newValue: number) => {
		const cooldowns = player.getSimpleCooldowns();
		cooldowns.hpPercentForDefensives = newValue / 100;
		player.setSimpleCooldowns(cooldowns);
	},
};

// The Holy spell power of the paladin providing Retribution Aura as a party buff. Only a tank takes the
// hits, and the number means nothing without the aura, so it shows under both conditions.
export const RetributionAuraSpellPower = {
	id: 'retributionAuraSpellPower',
	type: 'number' as const,
	label: i18n.t('settings_tab.other.retribution_aura_spell_power.label'),
	labelTooltip: i18n.t('settings_tab.other.retribution_aura_spell_power.tooltip'),
	storeField: ['raid:partyBuffs', 'ui:showThreatMetrics'] as const,
	showWhen: (player: Player<any>) => showsTankInputs(player) && !!player.getParty()?.getBuffs().retributionAura,
	getValue: (player: Player<any>) => player.getParty()!.getBuffs().retributionAuraSpellPower,
	setValue: (player: Player<any>, newValue: number) => {
		const party = player.getParty()!;
		const buffs = party.getBuffs();
		buffs.retributionAuraSpellPower = newValue;
		party.setBuffs(buffs);
	},
};

// The Nature spell power of the druid providing Thorns as an individual buff. Only a tank takes the
// hits, and the number means nothing without Thorns, so it shows under both conditions.
export const ThornsSpellPower = {
	id: 'thornsSpellPower',
	type: 'number' as const,
	label: i18n.t('settings_tab.other.thorns_spell_power.label'),
	labelTooltip: i18n.t('settings_tab.other.thorns_spell_power.tooltip'),
	storeField: ['buffs', 'ui:showThreatMetrics'] as const,
	showWhen: (player: Player<any>) => showsTankInputs(player) && player.getBuffs().thorns,
	getValue: (player: Player<any>) => player.getBuffs().thornsSpellPower,
	setValue: (player: Player<any>, newValue: number) => {
		const buffs = player.getBuffs();
		buffs.thornsSpellPower = newValue;
		player.setBuffs(buffs);
	},
};

// The tank and healing model inputs a tank spec lists. applyDefaultConfigOptions adds the ones a page does not list,
// and each shows only where showsTankInputs or showsHealingModel says.
export const TANK_INPUTS = [
	RetributionAuraSpellPower,
	ThornsSpellPower,
	TankAssignment,
	HpPercentForDefensives,
	InspirationUptime,
	IncomingHps,
	HealingCadence,
	HealingCadenceVariation,
	AbsorbFrac,
	BurstWindow,
];
