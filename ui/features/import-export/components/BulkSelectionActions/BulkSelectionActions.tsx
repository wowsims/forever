import i18n from '@i18n/config';
import { useSimReady } from '@sim/hooks/useSimReady';
import { Button } from '@ui-kit/Button';
import { Icon } from '@ui-kit/Icon';
import { useState } from 'react';

import { BULK_SELECTION_EXPORTER } from '../../exporters';
import { exporterDialog } from '../Exporter/ExporterDialog';
import { JsonImporterDialog } from '../Importer';

// Module scope, because `exporterDialog` builds a component type: called in the render body it would build a new
// one each time and remount the open dialog.
const BulkSelectionExporterDialog = exporterDialog(BULK_SELECTION_EXPORTER);

type Open = 'export' | 'import' | null;

/** The batch tab's selection as a JSON file: written with only Batch ticked, or read in by the JSON importer. */
export const BulkSelectionActions = () => {
	// Both dialogs read the player, which is whole only once the sim is ready.
	const ready = useSimReady();
	const [open, setOpen] = useState<Open>(null);
	const openChange = (dialog: Open) => (next: boolean) => setOpen(next ? dialog : null);

	return (
		<div className="flex flex-wrap gap-2">
			<Button variant="field" data-testid="bulk-selection-export" disabled={!ready} onClick={() => setOpen('export')}>
				<Icon name="right-from-bracket" />
				{i18n.t('bulk_tab.actions.export_selection')}
			</Button>
			<Button variant="field" data-testid="bulk-selection-import" disabled={!ready} onClick={() => setOpen('import')}>
				<Icon name="download" />
				{i18n.t('bulk_tab.actions.import_selection')}
			</Button>
			<BulkSelectionExporterDialog open={open === 'export'} onOpenChange={openChange('export')} />
			<JsonImporterDialog open={open === 'import'} onOpenChange={openChange('import')} />
		</div>
	);
};
