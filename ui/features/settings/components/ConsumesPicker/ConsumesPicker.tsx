import { iconEnumPickerShown, valuePicked } from '@features/inputs/components/ConnectedIconEnumPicker/utils';
import { OVERWRITTEN_PICKER_FIELDS } from '@features/settings/model/consumables';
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
import { ChoiceField } from '@ui-kit/ChoiceField';
import { FieldSection } from '@ui-kit/FieldSection';
import { Switch } from '@ui-kit/Switch';
import clsx from 'clsx';
import { type ReactNode, useMemo, useState, useSyncExternalStore } from 'react';

import { AddCategoryField, type Category, categoryOptions, CategoryRow, emptyCategories } from '../OptionRows/CategoryRow';
import { ChoiceRow } from '../OptionRows/ChoiceRow';
import { consumableStats } from '../OptionRows/consumable_stats';
import { coveredByBuffs } from '../OptionRows/covered';
import { NONE, OptionGrid, OptionSlot, SingleColumnContext, statDetail, withDetail } from '../OptionRows/OptionRow';
import { ToggleRow } from '../OptionRows/ToggleRow';
import { type ConsumeConfig, consumeConfigs, type ConsumeToggle } from './utils';

export interface ConsumesPickerProps {
	// Potions, explosives and the combat-only miscellany matter inside an encounter. A gear planner
	// never runs one and passes false.
	encounterConsumes?: boolean;
	/** Two columns, each option on a line of its own: the potions and the flask, elixirs and scrolls, then the rest. */
	split?: boolean;
}

type Row =
	| { kind: 'choice'; config: ConsumeConfig; label?: string }
	// `listed`: offered from the section's add list while it is off, so the row shows only while it is on.
	| { kind: 'toggle'; config: ConsumeToggle; listed?: boolean }
	| { kind: 'add-toggle'; toggles: ReadonlyArray<ConsumeToggle> }
	| { kind: 'category'; configs: ReadonlyArray<ConsumeConfig>; label: string }
	| { kind: 'add'; categories: ReadonlyArray<Category> };

// A row reads as hidden while it offers nothing: no slot shown, or every option covered by the raid buffs that are on.
// `added` holds the stats the add list put up, which show with nothing picked.
const rowState = (row: Row, player: Player<any>, added: ReadonlySet<string> = new Set()): 'hidden' | 'empty' | 'picked' => {
	switch (row.kind) {
		// A stat's field shows only while something is picked in it or the add list put it up; the add list offers the rest.
		case 'category': {
			if (!categoryOptions(player, row.configs).length) return 'hidden';
			if (row.configs.some(config => valuePicked(config, config.getValue(player)))) return 'picked';
			return added.has(row.label) ? 'empty' : 'hidden';
		}
		case 'add':
			return emptyCategories(player, row.categories).some(category => !added.has(category.label)) ? 'empty' : 'hidden';
		case 'add-toggle':
			return addable(row.toggles, player).length ? 'empty' : 'hidden';
		case 'choice': {
			if (!iconEnumPickerShown(row.config, player) || !categoryOptions(player, [row.config]).length) return 'hidden';
			return valuePicked(row.config, row.config.getValue(player)) ? 'picked' : 'empty';
		}
		case 'toggle': {
			const shown = row.config.actionId != null && (!row.config.showWhen || row.config.showWhen(player));
			const picked = valuePicked(row.config, row.config.getValue(player));
			if (!shown || (!picked && coveredByBuffs(player, row.config.consumable.id))) return 'hidden';
			return picked ? 'picked' : 'empty';
		}
	}
};

// The section's on/off consumables its add list offers: shown, off, and not covered by the raid buffs that are on.
const addable = (toggles: ReadonlyArray<ConsumeToggle>, player: Player<any>) =>
	toggles.filter(config => rowState({ kind: 'toggle', config }, player) === 'empty');

/** One list of a section's on/off consumables that are off. A pick turns it on, and its own row then shows it. */
const AddToggleField = ({ player, toggles }: { player: Player<any>; toggles: ReadonlyArray<ConsumeToggle> }) => {
	const offered = addable(toggles, player);
	const where = consumableOrderOf(player);
	const icons = useActionIds(offered.map(config => config.actionId ?? undefined));
	if (!offered.length) return null;
	const label = i18n.t('settings_tab.consumables.add_consumable');
	return (
		<OptionSlot icon={undefined} active={false}>
			<ChoiceField<string>
				className="w-full"
				ariaLabel={label}
				value={NONE}
				placeholder={<span className="text-muted">{label}</span>}
				options={offered.map((config, index) => ({
					value: String(index),
					label: withDetail(config.label ?? icons[index]?.name ?? '', statDetail(consumableStats(config.consumable.id, where))),
					icon: icons[index],
				}))}
				onChange={next => offered[Number(next)].setValue(player, true)}
			/>
		</OptionSlot>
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
	// The stats the add list put up, each shown as its own empty field until a pick or None.
	const [added, setAdded] = useState<ReadonlySet<string>>(new Set());
	// The stat added last, whose list opens as its field shows.
	const [opening, setOpening] = useState<string>();
	const setShown = (label: string, shown: boolean) =>
		setAdded(current => {
			const next = new Set(current);
			if (shown) next.add(label);
			else next.delete(label);
			return next;
		});
	const states = useStoreSubscribe(useStoreField(OVERWRITTEN_PICKER_FIELDS)!, () => rows.map(row => rowState(row, player, added)).join(',')).split(',');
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
						onlyPicked={!added.has(row.label)}
						onCleared={() => setShown(row.label, false)}
						openOnShow={opening === row.label}
					/>
				);
			case 'add':
				return (
					<AddCategoryField
						key={index}
						player={player}
						categories={row.categories.filter(category => !added.has(category.label))}
						onAdd={category => {
							setOpening(category.label);
							setShown(category.label, true);
						}}
					/>
				);
			case 'choice':
				return (
					<ChoiceRow
						key={index}
						player={player}
						config={row.config}
						label={row.label}
						hideCovered
						detail={value => statDetail(consumableStats(value, where))}
					/>
				);
			case 'add-toggle':
				return <AddToggleField key={index} player={player} toggles={row.toggles} />;
			case 'toggle':
				return (
					<ToggleRow
						key={index}
						player={player}
						config={row.config}
						hideWhenOff={row.listed || states[index] === 'hidden'}
						detail={statDetail(consumableStats(row.config.consumable.id, where))}
					/>
				);
		}
	};
	const slots = rows.flatMap((row, index) => (row.kind === 'toggle' ? [] : [render(row, index)]));
	const toggles = rows.flatMap((row, index) => (row.kind === 'toggle' ? [render(row, index)] : []));
	return (
		<div hidden={!states.some(state => state !== 'hidden')} data-testid="consumes-section">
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
	const labels: Array<string> = [];
	const groups = new Map<string, Array<ConsumeConfig>>();
	for (const config of configs) {
		const label = config.tooltip || i18n.t('settings_tab.consumables.slots.elixir');
		if (!groups.has(label)) {
			groups.set(label, []);
			labels.push(label);
		}
		groups.get(label)!.push(config);
	}
	const categories = labels.map(label => ({ label, configs: groups.get(label)! }));
	return [...categories.map((category): Row => ({ kind: 'category', ...category })), { kind: 'add', categories }];
};

const useOrdered = (player: Player<any>, toggles: ReadonlyArray<ConsumeToggle>) => {
	const order = useStoreSubscribe(useStoreField(CONSUMABLE_ORDER_FIELDS)!, () => consumableOrderOf(player));
	return useMemo(() => orderedByEp(toggles, toggle => toggle.consumable, order), [toggles, order]);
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
 * Every consumable slot by section. A slot is a field whose list names each option, an on/off consumable a tile, and
 * one stat's elixirs and scrolls share a field (`CategoryRow`).
 */
export const ConsumesPicker = ({ encounterConsumes = true, split = false }: ConsumesPickerProps) => {
	const player = usePlayer() as Player<any>;
	const sim = useSim();
	const configs = useMemo(() => consumeConfigs(player, Database.getSync()), [player]);
	const showAllFood = useSimStore('filters').showAllFood;
	const explosiveExtras = useOrdered(player, configs.explosiveExtras);
	const holiday = useOrdered(player, configs.holiday);
	const miscOffensive = useOrdered(player, configs.miscOffensive);
	const miscDefensive = useOrdered(player, configs.miscDefensive);

	return (
		// Split, the potions and the flask, elixirs and scrolls make one column and the rest a second.
		<SingleColumnContext value={split}>
			<div className={clsx('grid gap-x-8 gap-y-4', split && 'grid-cols-2')} data-testid="consumes-picker">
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
						rows={[...configs.miscGroups.map(config => choice(config)), ...(encounterConsumes ? listed([...miscOffensive, ...miscDefensive]) : [])]}
					/>
				</div>
			</div>
		</SingleColumnContext>
	);
};
