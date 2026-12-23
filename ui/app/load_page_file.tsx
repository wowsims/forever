import { BUILD_INFO } from '@sim/constants/build_info';
import { createRoot } from 'react-dom/client';

import { MissingPageFile } from '../shared/MissingPageFile';
import { REACT_ROOT_OPTIONS, reportMissingPageFile } from '../tracking/sentry';
import { mayReloadOnce } from './reload_once';

// The build this tab last reloaded for because of a missing file, kept across the reload.
const RELOADED_FOR_KEY = 'forever_reloaded_for_missing_file';

/**
 * Loads a file the page cannot start without. A page of an older build asks for files the host may have deleted, and for
 * a short while after a deploy the host answers with the new page before it has all of its files. The first failure
 * reloads the page. After that the page shows a message, and this answers undefined.
 */
export const loadPageFile = async <T,>(load: () => Promise<T>): Promise<T | undefined> => {
	try {
		return await load();
	} catch (error) {
		if (mayReloadOnce(RELOADED_FOR_KEY, BUILD_INFO.commit)) {
			location.reload();
			return undefined;
		}
		console.error(error);
		reportMissingPageFile(error);
		createRoot(document.getElementById('root')!, REACT_ROOT_OPTIONS).render(<MissingPageFile />);
		return undefined;
	}
};
