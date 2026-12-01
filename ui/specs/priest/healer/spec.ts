import * as InputHelpers from '@features/inputs/input_helpers';
import * as BuffDebuffInputs from '@features/settings/model/buffs_debuffs';
import { HealingSettingsSection } from '@features/settings/model/healing_inputs';
import { APLRotation } from '@generated/proto/apl';
import { Debuffs } from '@generated/proto/buffs';
import { PseudoStat, Spec, Stat } from '@generated/proto/common';
import { PrayerOfHealingMode } from '@generated/proto/priest';
import i18n from '@i18n/config';
import { PlayerClasses } from '@sim/player/classes';
import { Player } from '@sim/player/player';
import { Stats, UnitStat } from '@sim/proto/stats';
import { defaultHealerIndividualBuffs, defaultHealerPartyBuffs, defaultHealerRaidBuffs } from '@sim/proto/utils';
import { defineSpec } from '@sim/spec_config';

import * as PriestInputs from '../shared/inputs';
import * as Presets from './presets';

const oneToFiveValues = [1, 2, 3, 4, 5].map(value => ({ name: String(value), value }));

export default defineSpec<Spec.SpecHealerPriest>({
	spec: Spec.SpecHealerPriest,
	enableHealing: true,
	className: 'healer-priest-sim-ui',
	cssScheme: PlayerClasses.getCssScheme(PlayerClasses.Priest),
	// knownIssues: ['Healing sim is Experimental, all results should be taken with a grain of salt', 'Downranking Penalty is not implemented yet'],

	// All stats for which EP should be calculated.
	epStats: [Stat.StatIntellect, Stat.StatSpirit, Stat.StatHealingPower, Stat.StatCritRating, Stat.StatHasteRating, Stat.StatMP5, Stat.StatMana],
	// Reference stat against which to calculate EP.
	epReferenceStat: Stat.StatHealingPower,
	// Which stats to display in the Character Stats section, at the bottom of the left-hand sidebar.
	displayStats: UnitStat.createDisplayStatArray(
		[Stat.StatHealth, Stat.StatMana, Stat.StatStamina, Stat.StatIntellect, Stat.StatSpirit, Stat.StatHealingPower, Stat.StatSpellDamage, Stat.StatMP5],
		[PseudoStat.PseudoStatSpellCritPercent, PseudoStat.PseudoStatSpellHastePercent],
	),
	modifyDisplayStats: player => ({
		talents: new Stats().addPseudoStat(PseudoStat.PseudoStatSpellCritPercent, player.getTalents().holySpecialization),
	}),

	defaults: {
		// Default equipped gear.
		gear: Presets.PreRaidGear.gear,
		// Default EP weights for sorting gear in the gear picker.
		epWeights: new Stats(),
		// Default consumes settings.
		consumables: Presets.DefaultConsumables,
		// Default talents.
		talents: Presets.HolyTalents.data,
		// Default spec-specific settings.
		specOptions: Presets.DefaultOptions,
		other: Presets.OtherDefaults,
		// Default raid/party buffs settings.
		raidBuffs: defaultHealerRaidBuffs(),
		partyBuffs: defaultHealerPartyBuffs(),
		individualBuffs: defaultHealerIndividualBuffs(),
		debuffs: Debuffs.create({}),
	},

	// IconInputs to include in the 'Player' section on the settings tab.
	playerIconInputs: [PriestInputs.ArmorInput()],
	// Buff and Debuff inputs to include/exclude, overriding the EP-based defaults.
	// Stamina is not an EP stat for healers, but the buff still belongs in the stats panel.
	includeBuffDebuffInputs: [BuffDebuffInputs.PowerWordFortitude],
	// These encounter buffs do not affect the healer's current spell model.
	excludeBuffDebuffInputs: [
		BuffDebuffInputs.Thorns,
		BuffDebuffInputs.PowerInfusion,
		BuffDebuffInputs.AtieshDruid,
		BuffDebuffInputs.AtieshMage,
		BuffDebuffInputs.AtieshPriest,
		BuffDebuffInputs.AtieshWarlock,
	],
	sections: [
		HealingSettingsSection,
		{
			id: 'healing-inputs',
			title: i18n.t('settings_tab.healing_inputs.title'),
			inputs: [
				InputHelpers.makeSpecOptionsEnumInput<Spec.SpecHealerPriest, number>({
					fieldName: 'holyNovaHealTargets',
					label: 'Holy Nova heal targets',
					labelTooltip: "Number of party members, including the priest, randomly selected to receive Holy Nova's heal.",
					getValue: player => player.getSpecOptions().holyNovaHealTargets || 5,
					values: oneToFiveValues,
					showWhen: player => player.getTalents().holyNova,
					storeField: ['specOptions', 'talentsString'] as const,
				}),
				InputHelpers.makeSpecOptionsEnumInput<Spec.SpecHealerPriest, PrayerOfHealingMode>({
					fieldName: 'prayerOfHealingMode',
					label: 'Prayer of Healing targets',
					labelTooltip: 'Randomly models movement by choosing between one and every member of the target party on each cast.',
					values: [
						{ name: 'Full party', value: PrayerOfHealingMode.FullParty },
						{ name: 'Dynamic', value: PrayerOfHealingMode.Dynamic },
					],
				}),
				InputHelpers.makeSpecOptionsEnumInput<Spec.SpecHealerPriest, number>({
					fieldName: 'prayerOfMendingJumps',
					label: 'Prayer of Mending heals',
					labelTooltip: 'Number of heals per cast, the first one included. Each heal spends one of the 5 charges.',
					getValue: player => player.getSpecOptions().prayerOfMendingJumps || 5,
					values: oneToFiveValues,
					showWhen: player => player.getTalents().prayerOfMending,
					storeField: ['specOptions', 'talentsString'] as const,
				}),
				InputHelpers.makeSpecOptionsNumberInput<Spec.SpecHealerPriest>({
					fieldName: 'prayerOfMendingFirstHealDelay',
					label: 'Prayer of Mending first heal (seconds)',
					labelTooltip: 'Time from the cast to the first heal.',
					getValue: player => player.getSpecOptions().prayerOfMendingFirstHealDelay || 0.87,
					float: true,
					positive: true,
					max: 5,
					maxDecimalDigits: 2,
					showWhen: player => player.getTalents().prayerOfMending,
					storeField: ['specOptions', 'talentsString'] as const,
				}),
				InputHelpers.makeSpecOptionsNumberInput<Spec.SpecHealerPriest>({
					fieldName: 'prayerOfMendingJumpDelay',
					label: 'Prayer of Mending jump delay (seconds)',
					labelTooltip: 'Time from one heal to the next.',
					getValue: player => player.getSpecOptions().prayerOfMendingJumpDelay || 1.55,
					float: true,
					positive: true,
					max: 5,
					maxDecimalDigits: 2,
					showWhen: player => player.getTalents().prayerOfMending,
					storeField: ['specOptions', 'talentsString'] as const,
				}),
			],
		},
	],
	otherInputs: { inputs: [] },
	encounterPicker: {
		// Whether to include 'Execute Duration (%)' in the 'Encounter' section of the settings tab.
		showExecuteProportion: false,
	},

	presets: {
		epWeights: [Presets.DiscRaidHealingEpWeights, Presets.DiscSingleTargetEpWeights, Presets.HolySingleTargetEpWeights, Presets.HolyRaidHealingEpWeights],
		// Preset talents that the user can quickly select.
		talents: [Presets.DiscTalents, Presets.HolyTalents],
		// Preset rotations that the user can quickly select.
		rotations: [Presets.ROTATION_DISC_DEFAULT, Presets.ROTATION_HOLY_DEFAULT],
		// Preset gear configurations that the user can quickly select.
		gear: [],
		// Preset builds that the user can quickly select.
		builds: [Presets.DiscTestingBuild, Presets.HolyTestingBuild],
	},

	autoRotation: (priest: Player<Spec.SpecHealerPriest>): APLRotation => {
		const [disc, holy] = priest.getTalentTreePoints();

		if (disc > holy) {
			return Presets.ROTATION_DISC_DEFAULT.rotation.rotation!;
		}
		return Presets.ROTATION_HOLY_DEFAULT.rotation.rotation!;
	},

	// The gear optimizer.
	reforge: {},
});
