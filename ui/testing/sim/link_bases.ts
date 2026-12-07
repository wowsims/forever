import { readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { vi } from 'vitest';

const LINK_BASES_DIR = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../../../assets/link_bases');

/** A committed file of assets/link_bases. */
export const readLinkBaseFile = (name: string) => new Uint8Array(readFileSync(path.join(LINK_BASES_DIR, name)));

// The committed bases and their index, answered from disk in place of the network. Any other path gets a page of
// HTML with status 200, which is how the site answers a file it does not hold.
export const serveLinkBases = () => {
	vi.stubGlobal('fetch', (url: string) => {
		const name = /\/forever\/assets\/link_bases\/([\w.]+)$/.exec(url)?.[1];
		try {
			return Promise.resolve(new Response(readLinkBaseFile(name ?? '')));
		} catch {
			return Promise.resolve(new Response('<!doctype html>'));
		}
	});
};
