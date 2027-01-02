import { PrecisionMetric } from '@generated/proto/api';
import i18n from '@i18n/config';
import type { BulkResults, TopGearResult } from '@sim/bulk/types';
import { InlineToast } from '@ui-kit/Toast';

const { PrecisionMetricCod: DEATH } = PrecisionMetric;

export interface BulkNobodyDiedNoteProps {
	results: Pick<BulkResults, 'metric' | 'scoreWeights' | 'originalGearResults' | 'chains'>;
}

const t = (key: string) => i18n.t(`bulk_tab.results.nobody_died.${key}`);

/** Whether the chance of death is all the run read of how well the player survives. */
const restsOnDeaths = ({ metric, scoreWeights: weights }: BulkNobodyDiedNoteProps['results']) =>
	metric === DEATH || (!!weights && weights.cod > 0 && !weights.dtps && !weights.tmi);

const chanceOfDeath = (row: TopGearResult, metric: PrecisionMetric) =>
	metric === DEATH ? row.dpsMetrics.avg : row.otherMetrics?.find(other => other.metric === DEATH)?.distribution?.avg;

/** Over a run whose order rests on the chance of death where every row reads 0%. */
export const BulkNobodyDiedNote = ({ results }: BulkNobodyDiedNoteProps) =>
	restsOnDeaths(results) &&
	[results.originalGearResults, ...results.chains.flat()].every(row => chanceOfDeath(row, results.metric) === 0) && (
		<InlineToast
			variant="warning"
			canClose={false}
			testId="bulk-nobody-died"
			className="mb-4"
			title={t('title')}
			body={t(results.scoreWeights ? 'body_score' : 'body')}
		/>
	);
