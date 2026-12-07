// URL-hash link parsing for individual sim settings, extracted from
// IndividualLinkImporter so domain code (reforge_cache) can use it without
// depending on the view layer.
import { IndividualSimSettings } from '@generated/proto/ui';

import { SIM_CATEGORY_OF_KEY, SimSettingCategories } from '../constants/sim_settings';
import { getEnumValues } from '../utils/collections';

export const LINK_CATEGORY_PARAM = 'i';
export const LINK_DEFAULT_CATEGORIES = getEnumValues(SimSettingCategories).filter(c => c != SimSettingCategories.UISettings) as Array<SimSettingCategories>;

export interface UrlParseData {
	settings: IndividualSimSettings;
	categories: Array<SimSettingCategories>;
}

// Structural subset of `Location` / `URL` / `Env['location']`.
export interface UrlLocation {
	readonly hash: string;
	readonly search: string;
}

// Bytes per `String.fromCharCode` call, far below the engines' argument limits.
const CHAR_CODE_CHUNK = 0x8000;

// A long link's hash is the settings' binary form as zlib-wrapped deflate (the 'deflate' format, not 'deflate-raw'),
// then standard base64. `wowsimcli decodelink` reads the same.
export async function encodeLinkHash(bytes: Uint8Array): Promise<string> {
	// `slice()` types the bytes as ArrayBuffer-backed, which a BlobPart needs.
	const deflatedStream = new Blob([bytes.slice()]).stream().pipeThrough(new CompressionStream('deflate'));
	const deflated = new Uint8Array(await new Response(deflatedStream).arrayBuffer());
	let binary = '';
	for (let i = 0; i < deflated.length; i += CHAR_CODE_CHUNK) {
		binary += String.fromCharCode(...deflated.subarray(i, i + CHAR_CODE_CHUNK));
	}
	return btoa(binary);
}

export async function decodeLinkHash(hash: string): Promise<Uint8Array> {
	if (hash.startsWith(SHORT_LINK_MARKER)) {
		return decodeShortLinkHash(hash);
	}
	const binary = atob(hash);
	const bytes = new Uint8Array(binary.length);
	for (let i = 0; i < bytes.length; i++) {
		bytes[i] = binary.charCodeAt(i);
	}
	const inflated = new Blob([bytes]).stream().pipeThrough(new DecompressionStream('deflate'));
	return new Uint8Array(await new Response(inflated).arrayBuffer());
}

// What a short link's hash opens with. A long link's hash is base64 of a zlib stream, which opens with "e".
const SHORT_LINK_MARKER = '~';
const LINK_BASES_URL = '/forever/assets/link_bases';

// A short link's hash is the marker, then base64url of the settings' binary form as a zlib stream with a preset
// dictionary (RFC 1950). The dictionary is a base: a spec page's presets as the bytes a link carries them in, so the
// stream spends bytes only on what the settings do not share with a preset. The stream names its base by Adler-32,
// which is the base's file name under assets/link_bases, and that folder's README.md says why no base is ever
// deleted. `wowsimcli decodelink` reads the same.
//
// Null when the page at `pagePath` (which ends in `/<class>/<spec>/`) has no base or it does not load. The caller
// then keeps the long link.
export async function encodeShortLinkHash(bytes: Uint8Array, pagePath: string): Promise<string | null> {
	try {
		// The newest base of each spec page, by `<class>/<spec>`.
		const index: Record<string, string> = await (await fetch(`${LINK_BASES_URL}/index.json`)).json();
		const id = Object.entries(index).find(([page]) => pagePath.endsWith(`/${page}/`))?.[1];
		if (!id) {
			return null;
		}
		const base = await loadLinkBase(id);
		// Destructured from the import itself, so the bundler keeps only what is named.
		const { zlibSync } = await import('fflate');
		const stream = zlibSync(bytes, { level: 9, dictionary: base });
		let binary = '';
		for (let i = 0; i < stream.length; i += CHAR_CODE_CHUNK) {
			binary += String.fromCharCode(...stream.subarray(i, i + CHAR_CODE_CHUNK));
		}
		return SHORT_LINK_MARKER + btoa(binary).replaceAll('+', '-').replaceAll('/', '_').replace(/=+$/, '');
	} catch {
		return null;
	}
}

async function decodeShortLinkHash(hash: string): Promise<Uint8Array> {
	const binary = atob(hash.slice(SHORT_LINK_MARKER.length).replaceAll('-', '+').replaceAll('_', '/'));
	const stream = new Uint8Array(binary.length);
	for (let i = 0; i < stream.length; i++) {
		stream[i] = binary.charCodeAt(i);
	}
	// CMF, FLG, the base's Adler-32 when FLG has the FDICT bit, the deflate data, then the settings' Adler-32.
	if (stream.length < 10 || !(stream[1] & 0x20)) {
		throw new Error('The short link names no base.');
	}
	const view = new DataView(stream.buffer);
	const base = await loadLinkBase(view.getUint32(2).toString(16).padStart(8, '0'));
	const { unzlibSync } = await import('fflate');
	const bytes = unzlibSync(stream, { dictionary: base });
	// fflate does not check it, and a link cut short in a chat message would otherwise load as other settings.
	if (adler32(bytes) !== view.getUint32(stream.length - 4)) {
		throw new Error('The short link is damaged.');
	}
	return bytes;
}

// A base never changes, so one read serves the page.
const linkBases = new Map<string, Promise<Uint8Array>>();

function loadLinkBase(id: string): Promise<Uint8Array> {
	let base = linkBases.get(id);
	if (!base) {
		base = fetch(`${LINK_BASES_URL}/${id}.bin`).then(async response => {
			const bytes = new Uint8Array(await response.arrayBuffer());
			// The site answers a path it does not hold with its front page, so the status says nothing.
			if (adler32(bytes).toString(16).padStart(8, '0') !== id) {
				throw new Error(`The link was made against base ${id}, which this site does not hold.`);
			}
			return bytes;
		});
		linkBases.set(id, base);
		base.catch(() => linkBases.delete(id));
	}
	return base;
}

function adler32(bytes: Uint8Array): number {
	let a = 1;
	let b = 0;
	for (const byte of bytes) {
		a = (a + byte) % 65521;
		b = (b + a) % 65521;
	}
	return ((b << 16) | a) >>> 0;
}

// `loc` is any location-shaped source: `sim.env.location`, `window.location`
// or a parsed `URL`.
export async function tryParseUrlLocation(loc: UrlLocation): Promise<UrlParseData | null> {
	let hash = loc.hash;
	if (hash.length <= 1) {
		return null;
	}

	// Remove leading '#'
	hash = hash.substring(1);
	const settings = IndividualSimSettings.fromBinary(await decodeLinkHash(hash));

	let exportCategories = LINK_DEFAULT_CATEGORIES;
	const urlParams = new URLSearchParams(loc.search);
	if (urlParams.has(LINK_CATEGORY_PARAM)) {
		const categoryChars = urlParams.get(LINK_CATEGORY_PARAM)!.split('');
		exportCategories = categoryChars.map(char => SIM_CATEGORY_OF_KEY.get(char)).filter((c): c is SimSettingCategories => c !== undefined);
	}

	return {
		settings: settings,
		categories: exportCategories,
	};
}
