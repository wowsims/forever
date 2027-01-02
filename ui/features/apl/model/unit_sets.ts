import { healingGroupSize } from '@features/encounter/model/target_dummies';
import { UnitReference, UnitReference_Type as UnitType } from '@generated/proto/common';
import { HealingSimSettings_Assignment as HealingAssignment } from '@generated/proto/ui';
import { Player } from '@sim/player/player';

export type UNIT_SET = 'aura_sources' | 'aura_sources_targets_first' | 'self_and_pets' | 'targets' | 'enemies' | 'any_target' | 'players';

/** The target dummy slots a healer's rotation offers as heal targets. Other specs get none. */
export const healTargetSlots = (player: Player<any>): Array<number> => (player.getPlayerSpec().isHealingSpec ? player.sim.raid.getTargetDummySlots() : []);

/** Raid healing files heal targets by group and offers a random friendly target. A dungeon group has no assignment to pick, so it never does. */
export const isRaidHealing = (player: Player<any>): boolean => {
	const settings = player.sim.raid.getHealingSettings();
	return healingGroupSize(settings) !== 5 && settings.assignment === HealingAssignment.RaidHealing;
};

const ownPetRefs = (player: Player<any>) =>
	player
		.getPetMetadatas()
		.asList()
		.map((_petMetadata, i) => UnitReference.create({ type: UnitType.Pet, index: i, owner: UnitReference.create({ type: UnitType.Self }) }));

const targetRefs = (player: Player<any>) =>
	player.sim.encounter.targetsMetadata.asList().map((_targetMetadata, i) => UnitReference.create({ type: UnitType.Target, index: i }));
const enemyRefs = (player: Player<any>) => [
	undefined,
	...targetRefs(player),
	UnitReference.create({ type: UnitType.PreviousTarget }),
	UnitReference.create({ type: UnitType.NextTarget }),
];
const healingTargetRefs = (player: Player<any>) => healTargetSlots(player).map(index => UnitReference.create({ type: UnitType.Player, index }));

export const unitSets: Record<
	UNIT_SET,
	{
		// Uses target icon by default instead of person icon. This should be set to true for inputs that default to CurrentTarget.
		targetUI?: boolean;
		// The empty choice reads every target, so it shows as Any Target and the current target is a choice of its own.
		emptyIsAny?: boolean;
		// Lists no heal target, so a raid healer gets no random one either.
		noHealTargets?: boolean;
		getUnits: (player: Player<any>) => Array<UnitReference | undefined>;
	}
> = {
	aura_sources: {
		getUnits: player => {
			return [
				undefined,
				ownPetRefs(player),
				UnitReference.create({ type: UnitType.CurrentTarget }),
				UnitReference.create({ type: UnitType.PreviousTarget }),
				UnitReference.create({ type: UnitType.NextTarget }),
				player.sim.raid
					.getActivePlayers()
					.filter(filter => filter != player)
					.map(mapPlayer => UnitReference.create({ type: UnitType.Player, index: mapPlayer.getRaidIndex() })),
				healingTargetRefs(player),
				targetRefs(player),
			].flat();
		},
	},
	aura_sources_targets_first: {
		targetUI: true,
		getUnits: player => {
			return [undefined, targetRefs(player), UnitReference.create({ type: UnitType.Self }), ownPetRefs(player), healingTargetRefs(player)].flat();
		},
	},
	// Lists every own pet. The sim drops a value read from a pet without that resource, so a bare action condition counts as always true and an And or Or loses that branch.
	self_and_pets: {
		noHealTargets: true,
		getUnits: player => {
			return [undefined, ownPetRefs(player)].flat();
		},
	},
	targets: {
		targetUI: true,
		getUnits: player => [...enemyRefs(player), ...healingTargetRefs(player)],
	},
	// For a field that takes an enemy only.
	enemies: {
		targetUI: true,
		noHealTargets: true,
		getUnits: enemyRefs,
	},
	any_target: {
		targetUI: true,
		emptyIsAny: true,
		noHealTargets: true,
		getUnits: player => {
			const [empty, ...enemies] = enemyRefs(player);
			return [empty, UnitReference.create({ type: UnitType.CurrentTarget }), ...enemies];
		},
	},
	players: {
		targetUI: true,
		getUnits: player => {
			return [
				undefined,
				player.sim.raid.getActivePlayers().map(player => UnitReference.create({ type: UnitType.Player, index: player.getRaidIndex() })),
				healingTargetRefs(player),
			].flat();
		},
	},
};
