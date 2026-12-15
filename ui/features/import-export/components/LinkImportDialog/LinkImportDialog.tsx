import i18n from '@i18n/config';
import { SimSettingCategories } from '@sim/constants/sim_settings';
import type { LinkImportPrompt, PendingLinkImport } from '@sim/state/link_import_prompt';
import { Button } from '@ui-kit/Button';
import { Dialog } from '@ui-kit/Dialog';
import { useState, useSyncExternalStore } from 'react';

import { EXPORT_CATEGORY_OPTIONS } from '../../exporters/categories';
import { CategoryPickerGrid, type CategoryPickerOption } from '../CategoryPickerGrid';

export interface LinkImportDialogProps {
	prompt: LinkImportPrompt;
}

type Categories = PendingLinkImport['categories'];

// The exporter's options carry no UISettings entry, but a hand-written link can hold that category.
const optionOf = (category: SimSettingCategories): CategoryPickerOption => {
	const option = EXPORT_CATEGORY_OPTIONS.find(candidate => candidate.category === category);
	if (option) return option;
	if (category !== SimSettingCategories.UISettings) throw new Error(`No label for sim setting category ${category}`);
	return { category, label: i18n.t('import.link.ui_settings.label'), labelTooltip: i18n.t('import.link.ui_settings.tooltip') };
};

/** Asks which of the categories a held sim link would change to import. Closing it in any way cancels the link. */
export const LinkImportDialog = ({ prompt }: LinkImportDialogProps) => {
	const pending = useSyncExternalStore(prompt.subscribe, prompt.getPending);
	// The ticks belong to one offer's list, so a new offer starts from all ticked again. Only the list is kept, not the
	// answered offer with its settings.
	const [ticks, setTicks] = useState<{ categories: Categories; selected: ReadonlySet<SimSettingCategories> }>({
		categories: [],
		selected: new Set(),
	});
	let selected = ticks.selected;
	if (pending && ticks.categories !== pending.categories) {
		selected = new Set(pending.categories);
		setTicks({ categories: pending.categories, selected });
	}

	// The answered offer's list stays while the dialog fades out.
	const categories = pending?.categories ?? ticks.categories;
	const toggle = (category: SimSettingCategories, on: boolean) => {
		const next = new Set(selected);
		if (on) next.add(category);
		else next.delete(category);
		setTicks({ categories, selected: next });
	};

	return (
		<Dialog
			open={pending != null}
			onOpenChange={open => {
				if (!open) pending?.resolve(null);
			}}
			testId="link-import-dialog"
			size="md"
			title={i18n.t('import.link.title')}
			footer={
				<>
					<Button variant="outline-cancel" onClick={() => pending?.resolve(null)}>
						{i18n.t('import.link.cancel_button')}
					</Button>
					<Button
						variant="primary"
						className="ml-2"
						disabled={selected.size === 0}
						onClick={() => pending?.resolve(categories.filter(category => selected.has(category)))}>
						{i18n.t('import.link.import_button')}
					</Button>
				</>
			}>
			<p>{i18n.t('import.link.description')}</p>
			<CategoryPickerGrid
				options={categories.map(optionOf)}
				idPrefix="link-import-"
				size="xs"
				isTicked={category => selected.has(category)}
				onChange={toggle}
			/>
		</Dialog>
	);
};
