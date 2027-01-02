import { IndividualSimSettings } from '@generated/proto/ui';
import { addEventProcessor, type Event } from '@sentry/react';

// The errors of a worker whose sim runtime has exited.
const RUNTIME_STOPPED = /^(The sim runtime stopped|Worker \d+ stopped before answering|Go program has already exited)/;

// A sim that crashed in its worker is reported by the browser too, from the wasm or from the worker's script.
const isSimCrash = ({ tags, exception }: Event) =>
	tags?.component === 'sim' ||
	!!exception?.values?.some(
		({ value = '', stacktrace }) =>
			RUNTIME_STOPPED.test(value) || stacktrace?.frames?.some(({ filename = '' }) => filename.startsWith('wasm:') || filename.endsWith('/sim_worker.js')),
	);

// JSON the importer reads. The notes in the rotation and the names in the encounter are the user's own text. A number
// replaces each name, so a condition still finds its boss ability. The host gives every player the name `Player`.
const setupJson = (settings: IndividualSimSettings) => {
	const aliases = new Map<string, string>();
	const alias = (name: string) => {
		if (!aliases.has(name)) aliases.set(name, `Name ${aliases.size + 1}`);
		return aliases.get(name);
	};
	return JSON.stringify(IndividualSimSettings.toJson(settings), (key, value) => {
		if (key === 'notes') return undefined;
		if (key === 'abilityName') return alias(value);
		if (key === 'encounter') return JSON.parse(JSON.stringify(value, (key, value) => (key === 'name' ? alias(value) : value)));
		return value;
	});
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
