import { BulkBuildBundle } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { BooleanPicker } from '@ui-kit/BooleanPicker';
import { Button } from '@ui-kit/Button';
import { ChoiceField } from '@ui-kit/ChoiceField';
import { Dialog } from '@ui-kit/Dialog';
import { Field } from '@ui-kit/Field';
import { Input } from '@ui-kit/FormControl';
import { useId, useRef, useState } from 'react';

import {
	bundleLabel,
	bundleNameTaken,
	type bundleOptions,
	type BundlePart,
	bundleRefs,
	type BundleRepair,
	CURRENT_REF,
	type MissingPart,
	refName,
} from '../../model/builds/bundles';
import { sameRef, type SavedRef } from '../../model/builds/saved_refs';

export interface BulkBundleDialogViewProps {
	open: boolean;
	onOpenChange(open: boolean): void;
	title: string;
	/** `placeholder` is the label the picks give the bundle, which it keeps while the name is empty. */
	name: { value: string; placeholder: string; taken: boolean; onChange(name: string): void };
	pickers: ReadonlyArray<{
		id: BundlePart;
		label: string;
		options: ReadonlyArray<{ value: SavedRef; label: string }>;
		value: SavedRef;
		onChange(ref: SavedRef): void;
		/** A pick no option holds: `placeholder` shows in its place, `invalid` marks it, and `help` says to pick another. */
		missing?: { placeholder: string; invalid: boolean; help?: string };
		/** The box under a replaced missing pick that repairs the other bundles missing it too. */
		replaceOthers?: { label: string; checked: boolean; onChange(checked: boolean): void };
	}>;
	canSave: boolean;
	onSave(): void;
}

export const BulkBundleDialogView = ({ open, onOpenChange, title, name, pickers, canSave, onSave }: BulkBundleDialogViewProps) => {
	const idPrefix = useId();
	const nameId = `${idPrefix}-name`;
	return (
		<Dialog
			open={open}
			onOpenChange={onOpenChange}
			size="md"
			title={title}
			testId="bulk-bundle-dialog"
			footer={
				<div className="flex gap-2">
					<Button variant="outline-cancel" onClick={() => onOpenChange(false)}>
						{i18n.t('common.cancel')}
					</Button>
					<Button variant="primary" disabled={!canSave} onClick={onSave} data-testid="bulk-bundle-save">
						{i18n.t('bulk_tab.builds.bundles.save')}
					</Button>
				</div>
			}>
			<div className="grid gap-4">
				<Field
					id={nameId}
					label={i18n.t('bulk_tab.builds.bundles.name')}
					description={name.taken ? i18n.t('bulk_tab.builds.bundles.name_taken') : undefined}>
					<Input
						id={nameId}
						type="text"
						placeholder={name.placeholder}
						aria-invalid={name.taken}
						value={name.value}
						onChange={event => name.onChange(event.target.value)}
						onKeyDown={event => {
							if (event.key === 'Enter' && canSave) onSave();
						}}
						data-testid="bulk-bundle-name"
					/>
				</Field>
				{pickers.map(picker => (
					<div key={picker.id} className="grid gap-2">
						<ChoiceField<SavedRef>
							id={`${idPrefix}-${picker.id}`}
							label={picker.label}
							options={picker.options}
							value={picker.value}
							equals={sameRef}
							placeholder={picker.missing?.placeholder}
							invalid={picker.missing?.invalid}
							description={picker.missing?.help}
							onChange={picker.onChange}
						/>
						{picker.replaceOthers && (
							<BooleanPicker
								id={`${idPrefix}-${picker.id}-others`}
								label={picker.replaceOthers.label}
								layout="inline"
								size="xs"
								value={picker.replaceOthers.checked}
								onChange={picker.replaceOthers.onChange}
							/>
						)}
					</div>
				))}
			</div>
		</Dialog>
	);
};

export interface BulkBundleDialogProps {
	open: boolean;
	/** Null for a new bundle. */
	bundle: BulkBuildBundle | null;
	options: ReturnType<typeof bundleOptions>;
	/** The labels the name may not take, the bundle's own left out. */
	takenLabels: readonly string[];
	/** The edited bundle's parts no entry holds, empty for a new bundle. */
	missing: readonly MissingPart[];
	/** For each missing part, how many other bundles miss the same ref. */
	othersMissing: Partial<Record<BundlePart, number>>;
	onSave(bundle: BulkBuildBundle, repairs: readonly BundleRepair[]): void;
	onClose(): void;
}

const PICKERS: ReadonlyArray<{ id: BundlePart; options: keyof BulkBundleDialogProps['options']; labelKey: string }> = [
	{ id: 'gearSet', options: 'gearSets', labelKey: 'gear_set' },
	{ id: 'talents', options: 'talents', labelKey: 'talents' },
	{ id: 'rotation', options: 'rotations', labelKey: 'rotation' },
	{ id: 'settings', options: 'settings', labelKey: 'settings' },
];

type Picks = Record<BundlePart, SavedRef>;

// A ref no option holds stays, so a missing pick shows as missing. A bundle without the part starts at Current.
const startPick = (ref: SavedRef | undefined): SavedRef => ref ?? CURRENT_REF;

const holds = (options: ReadonlyArray<{ ref: SavedRef }>, ref: SavedRef): boolean => options.some(option => sameRef(option.ref, ref));

// A ref no option holds reads as its own name.
const optionLabel = (options: ReadonlyArray<{ ref: SavedRef; label: string }>, ref: SavedRef): string =>
	options.find(option => sameRef(option.ref, ref))?.label ?? refName(ref);

const bundleOf = (picks: Picks, name: string): BulkBuildBundle => BulkBuildBundle.create({ ...bundleRefs(picks), checked: true, name: name.trim() });

// Save stays off while every pick is Current, since that bundle is the Current bundle's row, while the name is another
// bundle's label, and while a missing pick has no replacement. An unavailable pick stays and never blocks it. Each ticked
// box repairs the other bundles missing the pick's original ref with the replacement.
export const BulkBundleDialog = ({ open, bundle, options, takenLabels, missing, othersMissing, onSave, onClose }: BulkBundleDialogProps) => {
	const [name, setName] = useState(bundle?.name ?? '');
	const [picks, setPicks] = useState<Picks>(() => ({
		gearSet: startPick(bundle?.gearSet),
		talents: startPick(bundle?.talents),
		rotation: startPick(bundle?.rotation),
		settings: startPick(bundle?.settings),
	}));
	const [declined, setDeclined] = useState<readonly BundlePart[]>([]);
	const nameTaken = bundleNameTaken(name, takenLabels);
	const startRefs = useRef(picks).current;
	const optionsOf = (id: BundlePart) => options[PICKERS.find(picker => picker.id === id)!.options];
	const kindOf = (id: BundlePart) => missing.find(part => part.part === id)?.kind;
	const blocked = (id: BundlePart) => kindOf(id) === 'missing' && !holds(optionsOf(id), picks[id]);
	const repairs: BundleRepair[] = PICKERS.flatMap(({ id }) =>
		kindOf(id) === 'missing' && holds(optionsOf(id), picks[id]) && (othersMissing[id] ?? 0) > 0 && !declined.includes(id)
			? [{ part: id, from: startRefs[id], to: picks[id] }]
			: [],
	);

	return (
		<BulkBundleDialogView
			open={open}
			onOpenChange={next => !next && onClose()}
			title={i18n.t(bundle ? 'bulk_tab.builds.bundles.dialog_edit' : 'bulk_tab.builds.bundles.dialog_new')}
			name={{
				value: name,
				placeholder: bundleLabel({
					gear: optionLabel(options.gearSets, picks.gearSet),
					talents: optionLabel(options.talents, picks.talents),
					rotation: optionLabel(options.rotations, picks.rotation),
					settings: optionLabel(options.settings, picks.settings),
				}),
				taken: nameTaken,
				onChange: setName,
			}}
			pickers={PICKERS.map(picker => {
				const kind = kindOf(picker.id);
				const unheld = !holds(options[picker.options], picks[picker.id]);
				const others = othersMissing[picker.id] ?? 0;
				return {
					id: picker.id,
					label: i18n.t(`bulk_tab.builds.parts.${picker.labelKey}`),
					options: options[picker.options].map(({ ref, label }) => ({ value: ref, label })),
					value: picks[picker.id],
					onChange: (ref: SavedRef) => setPicks(current => ({ ...current, [picker.id]: ref })),
					missing:
						kind === 'missing' && unheld
							? {
									placeholder: i18n.t('bulk_tab.builds.bundles.missing_pick', { name: refName(picks[picker.id]) }),
									invalid: true,
									help: i18n.t('bulk_tab.builds.bundles.missing_pick_help'),
								}
							: kind === 'unavailable' && unheld
								? { placeholder: i18n.t('bulk_tab.builds.bundles.unavailable_pick', { name: refName(picks[picker.id]) }), invalid: false }
								: undefined,
					replaceOthers:
						kind === 'missing' && !unheld && others > 0
							? {
									label: i18n.t('bulk_tab.builds.bundles.replace_others', { count: others, name: refName(startRefs[picker.id]) }),
									checked: !declined.includes(picker.id),
									onChange: (checked: boolean) =>
										setDeclined(current => (checked ? current.filter(id => id !== picker.id) : [...current, picker.id])),
								}
							: undefined,
				};
			})}
			canSave={!nameTaken && !PICKERS.some(({ id }) => blocked(id)) && Object.values(picks).some(ref => !sameRef(ref, CURRENT_REF))}
			onSave={() => {
				onSave(bundleOf(picks, name), repairs);
				onClose();
			}}
		/>
	);
};
