import { useBulkMode } from '../../hooks/useBulkMode';
import { useBulkResults } from '../../hooks/useBulkResults';
import { BulkNobodyDiedNote } from '../BulkNobodyDiedNote';
import { BulkRankingList } from '../BulkRankingList';
import { BulkResultRow } from './BulkResultRow';

export interface BulkResultsProps {
	onActivateTab: (id: string) => void;
	/** Index of the finished encounter whose ranking to show. */
	selected: number;
}

export const BulkResults = ({ onActivateTab, selected }: BulkResultsProps) => {
	const { runMode } = useBulkMode();
	const results = useBulkResults();

	if (!results) return null;

	const shown = results[selected].results;
	return (
		<>
			<BulkNobodyDiedNote results={shown} />
			<BulkRankingList
				key={`${runMode}:${selected}`}
				chains={shown.chains}
				renderRow={result => <BulkResultRow result={result} results={shown} onActivateTab={onActivateTab} />}
			/>
		</>
	);
};
