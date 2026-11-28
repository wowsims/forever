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
import { Trans } from 'react-i18next';

import { trackPageView } from '../../../../tracking/utils';
import { IMPORT_EXPORT_ICONS } from '../../icons';
import type { ArmoryRegion, ArmoryRuleset } from '../../importers/armory';
import { ARMORY_REGIONS, ARMORY_RULESETS, importArmoryCharacter, parseCharacterName } from '../../importers/armory';
import { toastImportError } from '../../importers/toast_import_error';
import { ImportExportTitle } from '../ImportExportIcon';
import type { ImporterDialogProps } from './types';

// The last region and ruleset looked up, so the next lookup only needs a name. A lookup saved before Forever dropped
// realms still carries one, which is ignored, and one saved before the ruleset picker has none.
const LAST_LOOKUP_KEY = 'armory-importer-last-lookup';

type LastLookup = { region: ArmoryRegion; ruleset?: ArmoryRuleset };

const parseLastLookup: LocalStorageParser<LastLookup> = value => {
	const saved = value as Partial<LastLookup> | null;
	if (!saved || !ARMORY_REGIONS.includes(saved.region as ArmoryRegion)) return undefined;
	const ruleset = ARMORY_RULESETS.find(option => option.key == saved.ruleset)?.key;
	return { region: saved.region as ArmoryRegion, ...(ruleset ? { ruleset } : {}) };
};

// WoW Forever's Armory, which opens on the reader's own region.
const ARMORY_URL = 'https://worldofwarcraft.blizzard.com/en-us/forever/armory';
const DESCRIPTION_LINKS = { armory: <Button href={ARMORY_URL} target="_blank" variant="unstyled" /> };

const REGION_OPTIONS = ARMORY_REGIONS.map(region => ({ value: region, label: region.toUpperCase() }));
const RULESET_OPTIONS = ARMORY_RULESETS.map(({ key, label }) => ({ value: key, label }));

export const ArmoryImporterDialog = ({ open, onOpenChange }: ImporterDialogProps) => {
	const host = useSimHost();
	const [lastLookup, setLastLookup] = useTypedLocalStorage<LastLookup>(LAST_LOOKUP_KEY, parseLastLookup);
	const [region, setRegion] = useState<ArmoryRegion>(lastLookup?.region ?? 'us');
	const [ruleset, setRuleset] = useState<ArmoryRuleset>(lastLookup?.ruleset ?? 'pve');
	const [name, setName] = useState('');
	const [loading, setLoading] = useState(false);
	const title = i18n.t('import.armory.title');

	useEffect(() => {
		if (!open) return;
		trackPageView(title, '/import/armory');
	}, [open, title]);

	// A pasted Armory page URL carries the region too, and a name as logs write it the ruleset.
	const onNameChange = (entered: string) => {
		const parsed = parseCharacterName(entered);
		if (parsed?.ruleset) setRuleset(parsed.ruleset);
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
			await importArmoryCharacter(host, { region, ruleset, name: parsed.name });
			setLastLookup({ region, ruleset });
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
			size="md"
			title={<ImportExportTitle title={title} icon={IMPORT_EXPORT_ICONS.armory} />}
			footer={
				<Button data-testid="import-button" className="w-48" onClick={runImport} loading={loading}>
					<Icon name="download" style="base" />
					{i18n.t('import.json.import_button')}
				</Button>
			}>
			<p>
				<Trans i18n={i18n} i18nKey="import.armory.description" components={DESCRIPTION_LINKS} />
			</p>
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
				<ChoiceField<ArmoryRuleset>
					id="armory-importer-ruleset"
					label={i18n.t('import.armory.ruleset')}
					options={RULESET_OPTIONS}
					value={ruleset}
					onChange={setRuleset}
					className="w-32 shrink-0"
					testId="armory-importer-ruleset"
				/>
				<StringField
					id="armory-importer-name"
					label={i18n.t('import.armory.name')}
					placeholder={i18n.t('import.armory.name_placeholder')}
					value={name}
					onChange={onNameChange}
					className="min-w-40 flex-1"
					testId="armory-importer-name"
				/>
			</div>
		</Dialog>
	);
};
