import { Player } from '@generated/proto/api';
import { EquipmentSpec, Race } from '@generated/proto/common';
import { IndividualSimSettings } from '@generated/proto/ui';
import { readLinkBaseFile, serveLinkBases } from '@testing/sim/link_bases';
import { beforeAll, describe, expect, it } from 'vitest';

import { decodeLinkHash, encodeLinkHash, encodeShortLinkHash } from './sim_links';

const PAGE = '/forever/warrior/dps/';

const SETTINGS = IndividualSimSettings.create({
	apiVersion: 3,
	player: Player.create({
		name: 'Player',
		race: Race.RaceOrc,
		talentsString: '30305213002-15053105102210501',
		equipment: EquipmentSpec.fromJson({ items: [{ id: 12640, enchant: 2543 }, { id: 19491 }, { id: 10263, randomSuffix: 12727 }] }),
	}),
});

// SETTINGS as the Go side (assets/link_bases/loader.go) writes it against base b4f7e0ca, the Fury warrior's when
// short links arrived. It reads for as long as that base stays committed, which is as long as links like it are in
// use.
const GO_HASH = '~ePm09-DKqmCWcp7FzBaQk1iZWsTBJiUGX9_MwrF4Bmi18_QAge3Ju5hkjQ2MDUyNDI0NDIx0DU0NTI0NDUwNDYyMDA1MDQwBAwB1oRCP';

const base64UrlBytes = (text: string) => Uint8Array.from(atob(text.replaceAll('-', '+').replaceAll('_', '/')), c => c.charCodeAt(0));
const bytesBase64Url = (bytes: Uint8Array) =>
	btoa(String.fromCharCode(...bytes))
		.replaceAll('+', '-')
		.replaceAll('/', '_')
		.replace(/=+$/, '');

beforeAll(() => serveLinkBases());

describe('a short link', () => {
	it('reads back as the settings it was made from', async () => {
		const bytes = IndividualSimSettings.toBinary(SETTINGS);
		const hash = (await encodeShortLinkHash(bytes, PAGE))!;

		expect(hash.startsWith('~')).toBe(true);
		expect(await decodeLinkHash(hash)).toEqual(bytes);
	});

	it('spends a fraction of the long link on settings a preset holds', async () => {
		const index = JSON.parse(new TextDecoder().decode(readLinkBaseFile('index.json'))) as Record<string, string>;
		const preset = readLinkBaseFile(`${index['warrior/dps']}.bin`).slice(-1500);

		const short = (await encodeShortLinkHash(preset, PAGE))!;
		const long = await encodeLinkHash(preset);

		expect(short.length * 10).toBeLessThan(long.length);
		expect(await decodeLinkHash(short)).toEqual(preset);
	});

	it('reads as the Go side wrote it against a committed base', async () => {
		const settings = IndividualSimSettings.fromBinary(await decodeLinkHash(GO_HASH));

		expect(IndividualSimSettings.equals(settings, SETTINGS)).toBe(true);
	});

	it('is not written for a page without a base', async () => {
		expect(await encodeShortLinkHash(IndividualSimSettings.toBinary(SETTINGS), '/forever/druid/restoration/')).toBeNull();
	});

	it('is refused when it is cut short', async () => {
		const hash = (await encodeShortLinkHash(IndividualSimSettings.toBinary(SETTINGS), PAGE))!;

		await expect(decodeLinkHash(hash.slice(0, -8))).rejects.toThrow();
	});

	it('is refused when the site does not hold its base', async () => {
		const hash = (await encodeShortLinkHash(IndividualSimSettings.toBinary(SETTINGS), PAGE))!;
		const stream = base64UrlBytes(hash.slice(1));
		// The base's id.
		stream.set([1, 2, 3, 4], 2);

		await expect(decodeLinkHash(`~${bytesBase64Url(stream)}`)).rejects.toThrow('01020304');
	});
});
