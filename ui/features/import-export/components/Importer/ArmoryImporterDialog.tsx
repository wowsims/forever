import i18n from '@i18n/config';
import { useSimHost } from '@sim/context/SimHostContext';
import { Button } from '@ui-kit/Button';
import { ChoiceField } from '@ui-kit/ChoiceField';
import { Dialog } from '@ui-kit/Dialog';
import type { LocalStorageParser } from '@ui-kit/hooks/useTypedLocalStorage';
import { useTypedLocalStorage } from '@ui-kit/hooks/useTypedLocalStorage';
import { Icon } from '@ui-kit/Icon';
import { StringField } from '@ui-kit/TextField';
import { toastManager } from '@ui-kit/Toast';
import { useEffect, useState } from 'react';

import { trackPageView } from '../../../../tracking/utils';
import type { ArmoryRegion } from '../../importers/armory';
import { ARMORY_REGIONS, importArmoryCharacter, parseCharacterName } from '../../importers/armory';
import { toastImportError } from '../../importers/toast_import_error';
import type { ImporterDialogProps } from './types';

// The last region looked up, so the next lookup only needs a name. A lookup saved before Forever dropped realms
// still carries one, which is ignored.
const LAST_LOOKUP_KEY = 'armory-importer-last-lookup';

type LastLookup = { region: ArmoryRegion };

const parseLastLookup: LocalStorageParser<LastLookup> = value => {
	const saved = value as Partial<LastLookup> | null;
	return saved && ARMORY_REGIONS.includes(saved.region as ArmoryRegion) ? { region: saved.region as ArmoryRegion } : undefined;
};

const REGION_OPTIONS = ARMORY_REGIONS.map(region => ({ value: region, label: region.toUpperCase() }));

export const ArmoryImporterDialog = ({ open, onOpenChange }: ImporterDialogProps) => {
	const host = useSimHost();
	const [lastLookup, setLastLookup] = useTypedLocalStorage<LastLookup>(LAST_LOOKUP_KEY, parseLastLookup);
	const [region, setRegion] = useState<ArmoryRegion>(lastLookup?.region ?? 'us');
	const [name, setName] = useState('');
	const [loading, setLoading] = useState(false);
	const title = i18n.t('import.armory.title');

	useEffect(() => {
		if (!open) return;
		trackPageView(title, '/import/armory');
	}, [open, title]);

	// A pasted Armory page URL carries the region too.
	const onNameChange = (entered: string) => {
		const parsed = parseCharacterName(entered);
		if (parsed?.region) {
			setRegion(parsed.region);
			setName(parsed.name.replace('-', ' '));
		} else {
			setName(entered);
		}
	};

	const runImport = async () => {
		const parsed = parseCharacterName(name);
		if (!parsed) {
			toastManager.add({ variant: 'error', body: i18n.t('import.armory.errors.missing_fields') });
			return;
		}
		setLoading(true);
		try {
			await importArmoryCharacter(host, { region, name: parsed.name });
			setLastLookup({ region });
			onOpenChange(false);
		} catch (error) {
			toastImportError(error);
		} finally {
			setLoading(false);
		}
	};

	return (
		<Dialog
			open={open}
			onOpenChange={onOpenChange}
			testId="armory-importer"
			title={title}
			footer={
				<Button data-testid="import-button" className="w-48" onClick={runImport} loading={loading}>
					<Icon name="download" style="base" />
					{i18n.t('import.json.import_button')}
				</Button>
			}>
			<p>{i18n.t('import.armory.description')}</p>
			<div className="flex flex-wrap items-end gap-2">
				<ChoiceField<ArmoryRegion>
					id="armory-importer-region"
					label={i18n.t('import.armory.region')}
					options={REGION_OPTIONS}
					value={region}
					onChange={setRegion}
					className="w-28 shrink-0"
					testId="armory-importer-region"
				/>
				<StringField
					id="armory-importer-name"
					label={i18n.t('import.armory.name')}
					placeholder="Lucenia Stormsong"
					value={name}
					onChange={onNameChange}
					className="min-w-40 flex-1"
					testId="armory-importer-name"
				/>
			</div>
		</Dialog>
	);
};
