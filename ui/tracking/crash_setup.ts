import { IndividualSimSettings } from '@generated/proto/ui';
import { addEventProcessor, type Event } from '@sentry/react';

// A sim that crashed in its worker is reported by the browser too, from the wasm or from the worker's script.
const isSimCrash = ({ tags, exception }: Event) =>
	tags?.component === 'sim' ||
	!!exception?.values?.some(({ stacktrace }) =>
		stacktrace?.frames?.some(({ filename = '' }) => filename.startsWith('wasm:') || filename.endsWith('/sim_worker.js')),
	);

// JSON the importer reads. The character's name and the notes in the rotation are the user's own text.
const setupJson = (settings: IndividualSimSettings) => {
	if (settings.player) settings.player.name = '';
	return JSON.stringify(IndividualSimSettings.toJson(settings), (key, value) => (key === 'notes' ? undefined : value));
};

/** Attaches the page's setup to each sim crash it reports. In the binary its server attaches the request instead. */
export const attachSetupToCrashes = (readSetup: () => IndividualSimSettings) =>
	addEventProcessor((event, hint) => {
		if (!isSimCrash(event)) return event;
		try {
			const setup = { filename: 'setup.json', contentType: 'application/json', data: setupJson(readSetup()) };
			hint.attachments = [...(hint.attachments ?? []), setup];
		} catch {
			// An error here would drop the report.
		}
		return event;
	});
