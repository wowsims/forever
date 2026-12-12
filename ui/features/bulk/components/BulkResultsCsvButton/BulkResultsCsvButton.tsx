import i18n from '@i18n/config';
import { Button } from '@ui-kit/Button';
import { Input } from '@ui-kit/FormControl';
import { Icon } from '@ui-kit/Icon';
import { downloadString } from '@ui-kit/utils/dom';
import { useState } from 'react';

import { useBulkResults } from '../../hooks/useBulkResults';
import { BULK_RESULTS_CSV_FILE_NAME, bulkResultsCsv } from '../../model/results/results_csv';

export interface BulkResultsCsvButtonViewProps {
	fileName: string;
	onFileNameChange: (fileName: string) => void;
	onExport: () => void;
}

export const BulkResultsCsvButtonView = ({ fileName, onFileNameChange, onExport }: BulkResultsCsvButtonViewProps) => (
	<>
		<Input
			type="text"
			size="sm"
			className="min-w-0 flex-1"
			aria-label={i18n.t('bulk_tab.results.export_file_name')}
			placeholder={i18n.t('bulk_tab.results.export_file_name')}
			value={fileName}
			onChange={event => onFileNameChange(event.target.value)}
		/>
		<Button variant="outline-primary" size="sm" className="self-start" data-testid="bulk-results-export-csv" onClick={onExport}>
			<Icon name="download" />
			{i18n.t('bulk_tab.results.export_csv')}
		</Button>
	</>
);

// Exports every finished encounter of the shown mode's last run. It renders nothing before a run has finished one.
export const BulkResultsCsvButton = () => {
	const results = useBulkResults();
	const [fileName, setFileName] = useState('');
	if (!results) return null;
	const exportFileName = fileName.trim() || BULK_RESULTS_CSV_FILE_NAME;
	const csvFileName = /\.csv$/i.test(exportFileName) ? exportFileName : `${exportFileName}.csv`;
	return (
		<BulkResultsCsvButtonView
			fileName={fileName}
			onFileNameChange={setFileName}
			onExport={() => downloadString(bulkResultsCsv(results), csvFileName, 'text/csv')}
		/>
	);
};
