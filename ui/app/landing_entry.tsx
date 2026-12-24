import '../tracking/sentry_init';
import '../shared/page_boot';

import { updateLandingPageMetadata } from '@i18n/localization';
import { loadLocalIcons } from '@sim/proto/wowhead';
import { PortalContainerContext } from '@ui-kit/hooks/usePortalContainer';
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';

import { REACT_ROOT_OPTIONS } from '../tracking/sentry';
import { startHoliday } from './holiday/holiday';
import { LandingPage } from './landing/LandingPage';

updateLandingPageMetadata();
startHoliday();

const rootElem = document.getElementById('root');
if (!rootElem) throw new Error('No #root element on the page; ui/index.html should provide it.');

void loadLocalIcons().then(() =>
	createRoot(rootElem, REACT_ROOT_OPTIONS).render(
		<StrictMode>
			<PortalContainerContext value={rootElem}>
				<LandingPage />
			</PortalContainerContext>
		</StrictMode>,
	),
);
