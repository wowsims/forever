import type { TypedIconEnumPickerConfig } from '@features/inputs/input_helpers';
import {
	consumableFilterScope,
	type ConsumableRelevance,
	type ConsumeToggle,
	countsWithTheElixirs,
	EXPLOSIVE_PICKER_FIELDS,
	groupGrantingTheSame,
	inDisplayOrder,
	makeConsumableGroupInput,
	makeConsumableInput,
	makeIdListInput,
	OVERWRITTEN_PICKER_FIELDS,
	overwrittenTooltips,
	stunImmuneOf,
} from '@features/settings/model/consumables';
import { DragonbreathChili } from '@features/settings/model/consumables_auto_gen';
import { shownStatsReader, type StatFilterScope } from '@features/stat-filters/model/stat_filters';
import { Class, ConsumableType, ItemSlot, PotionClass } from '@generated/proto/common';
import type { Consumable } from '@generated/proto/db';
import i18n from '@i18n/config';
import type { Player } from '@sim/player/player';
import type { Database } from '@sim/proto/database';
import type { EquippedItem } from '@sim/proto/equipped_item';
import { type StatSets, statSetsOf } from '@sim/proto/stats';
import { ConsumableSlot, consumableSlot, explosiveUsedBeside, handTakesImbue, relevanceFor } from '@sim/settings/consumables';
import { memoLast } from '@sim/utils/misc';

export type { ConsumeToggle };
export type ConsumeConfig = TypedIconEnumPickerConfig<Player<any>, number>;

export interface ConsumeConfigs {
	// One pick per potion class, each offering the potions of that class.
	offensivePotion: ConsumeConfig;
	defensivePotion: ConsumeConfig;
	resourcePotion: ConsumeConfig;
	conjured: ConsumeConfig;
	flask: ConsumeConfig;
	// One pick per exclusive group holding an elixir, in the order the spec's character stats panel shows the group's stat.
	// The Jujus are offered in the first whose shared stat they grant, one pick with its elixirs here, though the sim
	// keeps no such group.
	elixirs: Array<ConsumeConfig>;
	// One pick per exclusive group holding a scroll and no elixir, in the order of the groups' keys.
	scrolls: Array<ConsumeConfig>;
	// Those holding a food, picked beside the food (Rum), and those holding none (Zanza).
	foodGroups: Array<ConsumeConfig>;
	miscGroups: Array<ConsumeConfig>;
	food: ConsumeConfig;
	// A food that stacks with the food pick, offered to the specs that hit in melee, hunters among them.
	dragonbreathChili?: ConsumeToggle;
	// A world event's consumables: one pick per exclusive group holding one, and the rest each on its own.
	holidayGroups: Array<ConsumeConfig>;
	holiday: Array<ConsumeToggle>;
	explosive: ConsumeConfig;
	explosiveExtras: Array<ConsumeToggle>;
	mhImbue: ConsumeConfig;
	ohImbue: ConsumeConfig;
	mhWeaponImbue: ConsumeConfig;
	ohWeaponImbue: ConsumeConfig;
	// The swap weapons' picks, offered while item swap is on and the swap set holds a weapon in the hand.
	swapMhImbue: ConsumeConfig;
	swapOhImbue: ConsumeConfig;
	swapMhWeaponImbue: ConsumeConfig;
	swapOhWeaponImbue: ConsumeConfig;
	// The rest, split as the generator classes them: defensive where it is only that, offensive otherwise.
	miscOffensive: Array<ConsumeToggle>;
	miscDefensive: Array<ConsumeToggle>;
}

const defensiveOnly = (consumable: Consumable): boolean =>
	consumable.potionClasses.includes(PotionClass.PotionClassDefensive) && !consumable.potionClasses.includes(PotionClass.PotionClassOffensive);

type GroupRow = 'elixirs' | 'scrolls' | 'holiday' | 'food' | 'miscellaneous';

// The shown stats of the consumables slot, read from the store's filters on each call. The same object
// comes back while the slot holds the same stats, so relevance stays cached.
const shownConsumableStats = (player: Player<any>, scope: StatFilterScope): (() => StatSets) => {
	const readShown = shownStatsReader('consumables', scope);
	const setsOf = memoLast<StatSets>();
	return () => {
		const shown = readShown(player.sim.store.getState().sim.filters);
		return setsOf([shown], () => statSetsOf(shown));
	};
};

// One set per player and database, so every picker of the player shares the relevance cache and the order memos.
const configsByPlayer = new WeakMap<Player<any>, { db: Database; configs: ConsumeConfigs }>();

export const consumeConfigs = (player: Player<any>, db: Database): ConsumeConfigs => {
	const cached = configsByPlayer.get(player);
	if (cached?.db === db) return cached.configs;
	const configs = buildConsumeConfigs(player, db);
	configsByPlayer.set(player, { db, configs });
	return configs;
};

const buildConsumeConfigs = (player: Player<any>, db: Database): ConsumeConfigs => {
	const all = db.getConsumables();
	const relevance: ConsumableRelevance = {
		relevant: relevanceFor(all, db, shownConsumableStats(player, consumableFilterScope(player, db))),
	};
	const bySlot = new Map<ConsumableSlot, Array<Consumable>>();
	const byGroup = new Map<string, Array<Consumable>>();
	const add = <K>(map: Map<K, Array<Consumable>>, key: K, consumable: Consumable) => {
		const list = map.get(key);
		if (list) list.push(consumable);
		else map.set(key, [consumable]);
	};
	const holiday: Array<Consumable> = [];
	let chili: Consumable | undefined;
	for (const consumable of all) {
		if (consumable.groupKey) add(byGroup, consumable.groupKey, consumable);
		else if (consumable.holiday) holiday.push(consumable);
		else if (consumable.id === DragonbreathChili.id) chili = consumable;
		else add(bySlot, consumableSlot(consumable), consumable);
	}
	const inSlot = (slot: ConsumableSlot) => bySlot.get(slot) ?? [];
	const input = (slot: ConsumableSlot, options: Parameters<typeof makeConsumableInput>[2], consumables = inSlot(slot)) =>
		makeConsumableInput(consumables, relevance, options);

	const groups = [...byGroup.keys()].sort((a, b) => a.localeCompare(b, 'en', { numeric: true })).map(key => byGroup.get(key)!);
	const holds = (group: Array<Consumable>, type: ConsumableType) => group.some(consumable => consumable.type === type);
	const rowOf = (group: Array<Consumable>): GroupRow =>
		holds(group, ConsumableType.ConsumableTypeElixir)
			? 'elixirs'
			: holds(group, ConsumableType.ConsumableTypeScroll)
				? 'scrolls'
				: group.some(consumable => consumable.holiday)
					? 'holiday'
					: holds(group, ConsumableType.ConsumableTypeFood)
						? 'food'
						: 'miscellaneous';
	const groupsIn = (row: GroupRow) => groups.filter(group => rowOf(group) === row);
	const groupInput = (group: Array<Consumable>) => makeConsumableGroupInput(group, relevance, group[0].groupName);
	const groupInputs = (row: GroupRow) => groupsIn(row).map(groupInput);
	const elixirGroups = inDisplayOrder(groupsIn('elixirs'), player.getSpecConfig().displayStats ?? []);
	const elixirPicks = elixirGroups.map(group => [...group]);
	const miscellaneous: Array<Consumable> = [];
	// A consumable that counts with the elixirs is offered in the elixir pick of its stat, and stays a toggle when no elixir group shares one.
	for (const consumable of inSlot(ConsumableSlot.Extra)) {
		const index = consumable.countsWithElixirs ? groupGrantingTheSame(consumable, elixirGroups) : -1;
		(index >= 0 ? elixirPicks[index] : miscellaneous).push(consumable);
	}
	const overwritten = overwrittenTooltips(all.filter(countsWithTheElixirs));
	const badged = (group: Array<Consumable>): ConsumeConfig => ({
		...groupInput(group),
		storeField: OVERWRITTEN_PICKER_FIELDS,
		overwritten: overwritten.pick,
	});
	// A miscellaneous consumable whose stats count with the elixirs' carries their badge, and follows the raid buffs too.
	const miscToggle = (consumable: Consumable): ConsumeToggle => {
		const toggle = makeIdListInput(consumable, relevance);
		return countsWithTheElixirs(consumable) ? { ...toggle, storeField: OVERWRITTEN_PICKER_FIELDS, ...overwritten.toggle(consumable) } : toggle;
	};
	const explosives = inSlot(ConsumableSlot.Explosive);
	const fitsHandOf = (itemIn: (p: Player<any>, slot: ItemSlot) => EquippedItem | null) => (slot: ItemSlot) => (consumable: Consumable, p: Player<any>) =>
		handTakesImbue(consumable, itemIn(p, slot)?.item);
	const fitsWeaponIn = fitsHandOf((p, slot) => p.getEquippedItem(slot));
	const fitsSwapWeaponIn = fitsHandOf((p, slot) => p.itemSwapSettings.getItem(slot));
	const swapOn = (p: Player<any>) => p.itemSwapSettings.getEnableItemSwap();
	// A hunter weaves melee swings between shots.
	const hitsInMelee = (_: Consumable, p: Player<any>) =>
		p.getPlayerSpec().isMeleeDpsSpec || p.getPlayerSpec().isTankSpec || p.getClass() === Class.ClassHunter;
	// The potion already picked stays offered, so a pick outside the class can still be seen and cleared.
	const ofPotionClass =
		(potionClass: PotionClass, field: 'offensivePotId' | 'defensivePotId' | 'resourcePotId') => (consumable: Consumable, p: Player<any>) =>
			consumable.potionClasses.includes(potionClass) || p.getConsumes()[field] === consumable.id;

	return {
		offensivePotion: input(ConsumableSlot.Potion, {
			consumesFieldName: 'offensivePotId',
			tooltip: i18n.t('settings_tab.consumables.potions.offensive'),
			includeIf: ofPotionClass(PotionClass.PotionClassOffensive, 'offensivePotId'),
		}),
		defensivePotion: input(ConsumableSlot.Potion, {
			consumesFieldName: 'defensivePotId',
			tooltip: i18n.t('settings_tab.consumables.potions.defensive'),
			includeIf: ofPotionClass(PotionClass.PotionClassDefensive, 'defensivePotId'),
		}),
		resourcePotion: input(ConsumableSlot.Potion, {
			consumesFieldName: 'resourcePotId',
			tooltip: i18n.t('settings_tab.consumables.potions.resource'),
			includeIf: ofPotionClass(PotionClass.PotionClassResource, 'resourcePotId'),
		}),
		conjured: input(ConsumableSlot.Conjured, { consumesFieldName: 'conjuredId' }),
		flask: input(ConsumableSlot.Flask, { consumesFieldName: 'flaskId' }),
		elixirs: elixirPicks.map(badged),
		scrolls: groupsIn('scrolls').map(badged),
		foodGroups: groupInputs('food'),
		miscGroups: groupInputs('miscellaneous'),
		food: input(ConsumableSlot.Food, {
			consumesFieldName: 'foodId',
			hideOutclassedWhen: p => !p.sim.store.getState().sim.filters.showAllFood,
		}),
		// Its worth is damage, which no stat the filter shows speaks to.
		dragonbreathChili: chili && makeIdListInput(chili, { relevant: () => true }, hitsInMelee),
		holidayGroups: groupInputs('holiday'),
		holiday: holiday.map(consumable => makeIdListInput(consumable, relevance)),
		explosive: {
			...input(
				ConsumableSlot.Explosive,
				{ consumesFieldName: 'explosiveId', tooltip: i18n.t('settings_tab.consumables.engineering.explosives') },
				explosives.filter(consumable => !explosiveUsedBeside(consumable)),
			),
			storeField: EXPLOSIVE_PICKER_FIELDS,
			overwritten: (p, id) => stunImmuneOf(db.getConsumable(id), p),
		},
		explosiveExtras: explosives.filter(explosiveUsedBeside).map(consumable => {
			const toggle = makeIdListInput(consumable, relevance);
			return consumable.stun ? { ...toggle, storeField: EXPLOSIVE_PICKER_FIELDS, overwritten: (p: Player<any>) => stunImmuneOf(consumable, p) } : toggle;
		}),
		mhImbue: input(ConsumableSlot.Imbue, {
			consumesFieldName: 'mhImbueId',
			tooltip: i18n.t('settings_tab.consumables.imbue.mhImbue'),
			includeIf: fitsWeaponIn(ItemSlot.ItemSlotMainHand),
		}),
		ohImbue: input(ConsumableSlot.Imbue, {
			consumesFieldName: 'ohImbueId',
			tooltip: i18n.t('settings_tab.consumables.imbue.ohImbue'),
			includeIf: fitsWeaponIn(ItemSlot.ItemSlotOffHand),
		}),
		swapMhImbue: input(ConsumableSlot.Imbue, {
			consumesFieldName: 'swapMhImbueId',
			tooltip: i18n.t('settings_tab.consumables.imbue.swapMhImbue'),
			includeIf: fitsSwapWeaponIn(ItemSlot.ItemSlotMainHand),
			showWhen: swapOn,
		}),
		swapOhImbue: input(ConsumableSlot.Imbue, {
			consumesFieldName: 'swapOhImbueId',
			tooltip: i18n.t('settings_tab.consumables.imbue.swapOhImbue'),
			includeIf: fitsSwapWeaponIn(ItemSlot.ItemSlotOffHand),
			showWhen: swapOn,
		}),
		mhWeaponImbue: input(ConsumableSlot.WeaponImbue, {
			consumesFieldName: 'mhWeaponImbueId',
			tooltip: i18n.t('settings_tab.consumables.weaponImbue.mhWeaponImbue'),
			includeIf: fitsWeaponIn(ItemSlot.ItemSlotMainHand),
		}),
		ohWeaponImbue: input(ConsumableSlot.WeaponImbue, {
			consumesFieldName: 'ohWeaponImbueId',
			tooltip: i18n.t('settings_tab.consumables.weaponImbue.ohWeaponImbue'),
			includeIf: fitsWeaponIn(ItemSlot.ItemSlotOffHand),
		}),
		swapMhWeaponImbue: input(ConsumableSlot.WeaponImbue, {
			consumesFieldName: 'swapMhWeaponImbueId',
			tooltip: i18n.t('settings_tab.consumables.weaponImbue.swapMhWeaponImbue'),
			includeIf: fitsSwapWeaponIn(ItemSlot.ItemSlotMainHand),
			showWhen: swapOn,
		}),
		swapOhWeaponImbue: input(ConsumableSlot.WeaponImbue, {
			consumesFieldName: 'swapOhWeaponImbueId',
			tooltip: i18n.t('settings_tab.consumables.weaponImbue.swapOhWeaponImbue'),
			includeIf: fitsSwapWeaponIn(ItemSlot.ItemSlotOffHand),
			showWhen: swapOn,
		}),
		miscOffensive: miscellaneous.filter(consumable => !defensiveOnly(consumable)).map(miscToggle),
		miscDefensive: miscellaneous.filter(defensiveOnly).map(miscToggle),
	};
};

/** What `ConsumesPicker` lists, in its order. A gear planner lists none of the consumables that only matter in a fight. */
export const consumableOptions = (configs: ConsumeConfigs, gearPlanner: boolean): Array<ConsumeConfig | ConsumeToggle> => {
	const inFight = (options: Array<ConsumeConfig | ConsumeToggle>) => (gearPlanner ? [] : options);
	return [
		...inFight([configs.offensivePotion, configs.defensivePotion, configs.resourcePotion, configs.conjured]),
		configs.flask,
		...configs.elixirs,
		...configs.scrolls,
		configs.food,
		...(configs.dragonbreathChili ? [configs.dragonbreathChili] : []),
		...configs.foodGroups,
		...inFight([configs.explosive, ...configs.explosiveExtras]),
		configs.mhImbue,
		configs.ohImbue,
		configs.mhWeaponImbue,
		configs.ohWeaponImbue,
		...configs.holidayGroups,
		...configs.holiday,
		...configs.miscGroups,
		...inFight([...configs.miscOffensive, ...configs.miscDefensive]),
	];
};
