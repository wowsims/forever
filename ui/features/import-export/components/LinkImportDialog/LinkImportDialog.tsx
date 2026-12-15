import i18n from '@i18n/config';
import { SimSettingCategories } from '@sim/constants/sim_settings';
import type { LinkImportPrompt, PendingLinkImport } from '@sim/state/link_import_prompt';
import { BooleanPicker } from '@ui-kit/BooleanPicker';
import { Button } from '@ui-kit/Button';
import { Dialog } from '@ui-kit/Dialog';
import { useState, useSyncExternalStore } from 'react';

import { EXPORT_CATEGORY_OPTIONS } from '../../exporters/categories';

export interface LinkImportDialogProps {
	prompt: LinkImportPrompt;
}

// The exporter's options carry no UISettings entry, but a hand-written link can hold that category.
const labelOf = (category: SimSettingCategories) => {
	const option = EXPORT_CATEGORY_OPTIONS.find(candidate => candidate.category === category);
	if (option) return { label: option.label, tooltip: option.labelTooltip };
	if (category !== SimSettingCategories.UISettings) throw new Error(`No label for sim setting category ${category}`);
	return { label: i18n.t('import.link.ui_settings.label'), tooltip: i18n.t('import.link.ui_settings.tooltip') };
};

/** Asks which of the categories a held sim link would change to import. Closing it in any way cancels the link. */
export const LinkImportDialog = ({ prompt }: LinkImportDialogProps) => {
	const pending = useSyncExternalStore(prompt.subscribe, prompt.getPending);
	// The ticks belong to one offer, so a new offer starts from all ticked again.
	const [ticks, setTicks] = useState<{ offer: PendingLinkImport | null; selected: ReadonlySet<SimSettingCategories> }>({
		offer: null,
		selected: new Set(),
	});
	let selected = ticks.selected;
	if (pending && ticks.offer !== pending) {
		selected = new Set(pending.categories);
		setTicks({ offer: pending, selected });
	}

	// The answered offer keeps the list while the dialog fades out.
	const categories = (pending ?? ticks.offer)?.categories ?? [];
	const toggle = (category: SimSettingCategories, on: boolean) => {
		const next = new Set(selected);
		if (on) next.add(category);
		else next.delete(category);
		setTicks({ offer: pending, selected: next });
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
			<div className="grid grid-cols-4 gap-x-4 gap-y-1 max-md:grid-cols-3">
				{categories.map(category => {
					const { label, tooltip } = labelOf(category);
					return (
						<BooleanPicker
							key={category}
							id={`link-import-${category}`}
							label={label}
							labelTooltip={tooltip}
							layout="inline"
							size="xs"
							value={selected.has(category)}
							onChange={on => toggle(category, on)}
						/>
					);
				})}
			</div>
		</Dialog>
	);
};
