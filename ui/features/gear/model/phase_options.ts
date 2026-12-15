import { ContentPhase } from '@generated/proto/ui';
import i18n from '@i18n/config';

// The phases the database holds. An item or enchant shows while its phase is at most the one picked.
export const phaseOptions = () => [
	{ value: ContentPhase.ContentPhase1, label: i18n.t('common.phases.1') },
	{ value: ContentPhase.ContentPhaseUnknown, label: i18n.t('common.phases.unknown') },
];
