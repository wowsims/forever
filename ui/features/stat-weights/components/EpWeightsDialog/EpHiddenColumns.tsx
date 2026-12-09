import { Button } from '@ui-kit/Button';

import { modalText } from './utils';

export interface EpHiddenColumnsProps {
	zeroRatioMetricNames: string[];
	columnsShown: boolean;
	onColumnsShownChange: (shown: boolean) => void;
}

export const EpHiddenColumns = ({ zeroRatioMetricNames, columnsShown, onColumnsShownChange }: EpHiddenColumnsProps) => (
	<p className="mb-2 text-muted">
		{!columnsShown && <>{modalText('formula.hidden_columns', { metric: zeroRatioMetricNames.join(' · ') })} </>}
		<Button variant="link" size="none" onClick={() => onColumnsShownChange(!columnsShown)}>
			{modalText(columnsShown ? 'formula.hide_columns' : 'formula.show_columns')}
		</Button>
	</p>
);
