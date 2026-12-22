import { iconEnumPickerShown, valuePicked } from '@features/inputs/components/ConnectedIconEnumPicker/utils';
import { consumableStats } from '@features/settings/model/consumable_stats';
import { coveredByBuffs, OVERWRITTEN_PICKER_FIELDS } from '@features/settings/model/consumables';
import i18n from '@i18n/config';
import { usePlayer, useSim } from '@sim/context/SimHostContext';
import { useActionIds } from '@sim/hooks/useActionIds';
import { useSimStore } from '@sim/hooks/useSimStore';
import { useStoreField } from '@sim/hooks/useStoreField';
import { useStoreSubscribe } from '@sim/hooks/useStoreSubscribe';
import type { Player } from '@sim/player/player';
import { Database } from '@sim/proto/database';
import { subscribeTooltips, tooltipsVersion } from '@sim/proto/tooltips';
import { CONSUMABLE_ORDER_FIELDS, consumableOrderOf, orderedByEp } from '@sim/settings/consumables';
import { FieldSection } from '@ui-kit/FieldSection';
import { Switch } from '@ui-kit/Switch';
import { type ReactNode, useMemo, useState, useSyncExternalStore } from 'react';

import { AddCategoryField, type Category, categoryOptions, CategoryRow } from '../OptionRows/CategoryRow';
import { ChoiceRow } from '../OptionRows/ChoiceRow';
import { AddSlot, OptionGrid, statDetail, withDetail } from '../OptionRows/OptionRow';
import { ToggleRow } from '../OptionRows/ToggleRow';
import { type ConsumeConfig, consumeConfigs, type ConsumeToggle } from './utils';

export interface ConsumesPickerProps {
	// Potions, explosives and the combat-only miscellany matter inside an encounter. A gear planner
	// never runs one and passes false.
	encounterConsumes?: boolean;
}

type Row =
	| { kind: 'choice'; config: ConsumeConfig; label?: string }
	// `listed`: offered from the section's add list while it is off, so the row shows only while it is on.
	| { kind: 'toggle'; config: ConsumeToggle; listed?: boolean }
	| { kind: 'add-toggle'; toggles: ReadonlyArray<ConsumeToggle> }
	| { kind: 'category'; configs: ReadonlyArray<ConsumeConfig>; label: string }
	| { kind: 'add'; categories: ReadonlyArray<Category> };

const isOn = (config: ConsumeToggle, player: Player<any>) => valuePicked(config, config.getValue(player));

// Whether an on/off consumable is offered: shown, and either on or adding something to the buffs and the picks that
// `covered` reads.
const toggleOffered = (config: ConsumeToggle, player: Player<any>, covered: ReturnType<typeof coveredByBuffs>) =>
	config.actionId != null && (!config.showWhen || config.showWhen(player)) && (isOn(config, player) || !covered(config.consumable.id));

// Whether a row offers anything. An add row lists only what the section's other rows offer, so those answer for it.
const offers = (row: Row, player: Player<any>, covered: ReturnType<typeof coveredByBuffs>): boolean => {
	switch (row.kind) {
		case 'choice':
			return iconEnumPickerShown(row.config, player);
		case 'category':
			return categoryOptions(player, row.configs).length > 0;
		case 'toggle':
			return toggleOffered(row.config, player, covered);
		case 'add':
		case 'add-toggle':
			return false;
	}
};

/** One list of a section's on/off consumables that are off. A pick turns it on, and its own row then shows it. */
const AddToggleField = ({ player, toggles }: { player: Player<any>; toggles: ReadonlyArray<ConsumeToggle> }) => {
	useStoreSubscribe(useStoreField(OVERWRITTEN_PICKER_FIELDS)!, () => ({}));
	const covered = coveredByBuffs(player);
	const offered = toggles.filter(config => !isOn(config, player) && toggleOffered(config, player, covered));
	const where = consumableOrderOf(player);
	const icons = useActionIds(offered.map(config => config.actionId ?? undefined));
	if (!offered.length) return null;
	return (
		<AddSlot
			label={i18n.t('settings_tab.consumables.add_consumable')}
			options={offered.map((config, index) => ({
				label: withDetail(config.label ?? icons[index]?.name ?? '', statDetail(consumableStats(config.consumable.id, where))),
				icon: icons[index],
			}))}
			onAdd={index => offered[index].setValue(player, true)}
		/>
	);
};

interface SectionProps {
	title: string;
	rows: ReadonlyArray<Row>;
	after?: ReactNode;
}

/**
 * A heading over the section's slots and then its on/off consumables, each kind in a grid. The section hides while none
 * of its rows offers anything; the rows stay mounted, as they zero a hidden pick.
 */
const Section = ({ title, rows, after }: SectionProps) => {
	const player = usePlayer();
	// The stats the add list put up, each shown as its own empty field until something, or None, is picked in it.
	const [added, setAdded] = useState<ReadonlySet<string>>(new Set());
	const setShown = (label: string, shown: boolean) =>
		setAdded(current => {
			const next = new Set(current);
			if (shown) next.add(label);
			else next.delete(label);
			return next;
		});
	// Read in the render body, as the EP order moves the rows without a notification of these fields.
	useStoreSubscribe(useStoreField(OVERWRITTEN_PICKER_FIELDS)!, () => ({}));
	const covered = coveredByBuffs(player);
	const offered = rows.map(row => offers(row, player, covered));
	// The spell tooltips name what a healthstone or a mana gem restores, and they load after the database.
	useSyncExternalStore(subscribeTooltips, tooltipsVersion);
	// The encounter's target and zone, which decide the stats a consumable gives only there.
	const where = useStoreSubscribe(useStoreField(CONSUMABLE_ORDER_FIELDS)!, () => consumableOrderOf(player));
	const render = (row: Row, index: number) => {
		switch (row.kind) {
			case 'category':
				return (
					<CategoryRow
						key={index}
						player={player}
						configs={row.configs}
						label={row.label}
						added={added.has(row.label)}
						onSettled={() => setShown(row.label, false)}
					/>
				);
			case 'add':
				return (
					<AddCategoryField
						key={index}
						player={player}
						categories={row.categories.filter(category => !added.has(category.label))}
						onAdd={category => setShown(category.label, true)}
					/>
				);
			case 'choice':
				return (
					<ChoiceRow key={index} player={player} config={row.config} label={row.label} detail={value => statDetail(consumableStats(value, where))} />
				);
			case 'add-toggle':
				return <AddToggleField key={index} player={player} toggles={row.toggles} />;
			case 'toggle':
				return (
					<ToggleRow
						// The EP order moves the rows, and a row keeps its consumable's value and stored pick.
						key={row.config.consumable.id}
						player={player}
						config={row.config}
						hideWhenOff={row.listed || !offered[index]}
						detail={statDetail(consumableStats(row.config.consumable.id, where))}
					/>
				);
		}
	};
	const slots = rows.flatMap((row, index) => (row.kind === 'toggle' ? [] : [render(row, index)]));
	const toggles = rows.flatMap((row, index) => (row.kind === 'toggle' ? [render(row, index)] : []));
	return (
		<div hidden={!offered.includes(true)} data-testid="consumes-section">
			<FieldSection title={title}>
				{slots.length > 0 && <OptionGrid>{slots}</OptionGrid>}
				{toggles.length > 0 && <OptionGrid rows>{toggles}</OptionGrid>}
				{after}
			</FieldSection>
		</div>
	);
};

/**
 * The elixir and scroll slots by the stat they give, in the order the elixirs list them: a field for each stat with a
 * pick, then one list that adds a pick to any other.
 */
const byStat = (configs: ReadonlyArray<ConsumeConfig>): Array<Row> => {
	const groups = new Map<string, Array<ConsumeConfig>>();
	for (const config of configs) {
		const label = config.tooltip || i18n.t('settings_tab.consumables.slots.elixir');
		const group = groups.get(label);
		if (group) group.push(config);
		else groups.set(label, [config]);
	}
	const categories = [...groups].map(([label, configs]) => ({ label, configs }));
	return [...categories.map((category): Row => ({ kind: 'category', ...category })), { kind: 'add', categories }];
};

const choice = (config: ConsumeConfig, label?: string): Row => ({ kind: 'choice', config, label: label ?? config.tooltip });
const toggle = (config: ConsumeToggle): Row => ({ kind: 'toggle', config });
// A long run of rarely picked consumables: a row for each one that is on, and one list that adds the rest.
const listed = (toggles: ReadonlyArray<ConsumeToggle>): Array<Row> => [
	...toggles.map((config): Row => ({ kind: 'toggle', config, listed: true })),
	{ kind: 'add-toggle', toggles },
];
const slot = (key: string) => i18n.t(`settings_tab.consumables.slots.${key}`);
const title = (key: string) => i18n.t(`settings_tab.consumables.${key}.title`);

/**
 * Every consumable slot by section. A slot is a field whose list names each option, an on/off consumable a row, and
 * one stat's elixirs and scrolls share a field (`CategoryRow`).
 */
export const ConsumesPicker = ({ encounterConsumes = true }: ConsumesPickerProps) => {
	const player = usePlayer() as Player<any>;
	const sim = useSim();
	const configs = useMemo(() => consumeConfigs(player, Database.getSync()), [player]);
	const showAllFood = useSimStore('filters').showAllFood;
	const order = useStoreSubscribe(useStoreField(CONSUMABLE_ORDER_FIELDS)!, () => consumableOrderOf(player));
	const { explosiveExtras, holiday, miscellaneous } = useMemo(() => {
		const ordered = (toggles: ReadonlyArray<ConsumeToggle>) => orderedByEp(toggles, toggle => toggle.consumable, order);
		return {
			explosiveExtras: ordered(configs.explosiveExtras),
			holiday: ordered(configs.holiday),
			miscellaneous: [...ordered(configs.miscOffensive), ...ordered(configs.miscDefensive)],
		};
	}, [configs, order]);

	return (
		// Wide enough, the potions and the flask, elixirs and scrolls make one column and the rest a second. The width is in
		// px, as a rem is smaller below `fhd`, and `OptionGrid` reads the same one.
		<div className="@container/consumes" data-testid="consumes-picker">
			<div className="grid gap-x-8 gap-y-4 @min-[512px]/consumes:grid-cols-2">
				<div className="flex min-w-0 flex-col gap-4">
					{encounterConsumes && (
						<Section
							title={title('potions')}
							rows={[
								choice(configs.offensivePotion),
								choice(configs.defensivePotion),
								choice(configs.resourcePotion),
								choice(configs.conjured, slot('conjured')),
							]}
						/>
					)}
					<Section
						title={i18n.t('settings_tab.consumables.elixirs_and_scrolls')}
						rows={[choice(configs.flask, slot('flask')), ...byStat([...configs.elixirs, ...configs.scrolls])]}
					/>
				</div>
				<div className="flex min-w-0 flex-col gap-4">
					<Section
						title={title('food')}
						rows={[
							choice(configs.food, slot('food')),
							...(configs.dragonbreathChili ? [toggle(configs.dragonbreathChili)] : []),
							...configs.foodGroups.map(config => choice(config)),
						]}
						after={
							<div className="flex justify-end">
								<Switch
									size="sm"
									label={i18n.t('settings_tab.consumables.filters.show_all_food')}
									value={showAllFood}
									onChange={next => sim.setFilters({ ...sim.getFilters(), showAllFood: next })}
								/>
							</div>
						}
					/>
					{encounterConsumes && (
						<Section title={title('engineering')} rows={[choice(configs.explosive, slot('explosive')), ...explosiveExtras.map(toggle)]} />
					)}
					<Section title={title('imbue')} rows={[choice(configs.mhImbue, slot('main_hand')), choice(configs.ohImbue, slot('off_hand'))]} />
					<Section
						title={title('weaponImbue')}
						rows={[choice(configs.mhWeaponImbue, slot('main_hand')), choice(configs.ohWeaponImbue, slot('off_hand'))]}
					/>
					<Section title={title('holiday')} rows={[...configs.holidayGroups.map(config => choice(config)), ...holiday.map(toggle)]} />
					<Section
						title={title('miscellaneous')}
						rows={[...configs.miscGroups.map(config => choice(config)), ...(encounterConsumes ? listed(miscellaneous) : [])]}
					/>
				</div>
			</div>
		</div>
	);
};
