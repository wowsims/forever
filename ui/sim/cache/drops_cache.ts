import { BulkSimRequest } from '@generated/proto/api';
import type { JsonValue } from '@protobuf-ts/runtime';
import { type IDBPDatabase, openDB } from 'idb';

import { BUILD_INFO } from '../constants/build_info';
import { CURRENT_API_VERSION, LOCAL_STORAGE_PREFIX } from '../constants/other';
import { omitDeep } from '../utils/collections';
import { hashString } from '../utils/misc';
import { deleteOldest } from './idb_lru';

const DROPS_CACHE_DB_NAME = `${LOCAL_STORAGE_PREFIX}_drops-cache`;
const DROPS_CACHE_DB_VERSION = 1;
const DROPS_CACHE_STORE = 'items';
const DROPS_CACHE_MAX_ENTRIES = 50_000;
const DROPS_CACHE_MAX_AGE_MS = 14 * 24 * 60 * 60 * 1000;

/** One result row of a cached Drops item: the slots it changes on the baseline as sent, and its own numbers. */
export interface DropsCacheRow {
	/** Each changed slot and its `ItemSpec` as JSON. */
	slots: Array<[number, JsonValue]>;
	avg: number;
	stdev: number;
	n: number;
	sumSq: number;
	pairedErrorToBaseline?: number;
	pairedDiffToBaseline?: number;
}

interface DropsCacheRecord {
	rows: DropsCacheRow[];
	lastAccessedAt: number;
}

type DropsCacheDb = {
	[DROPS_CACHE_STORE]: {
		key: string;
		value: DropsCacheRecord;
		indexes: { byLastAccessedAt: number };
	};
};

// A local dev flow (`vite serve`, or `vite build -m development` beside a rebuilt Go server) names the commit it started
// on, which a Go edit does not move, so only a production build that names its commit keeps the cache.
export const dropsCacheOn = (): boolean => import.meta.env.PROD && import.meta.env.MODE === 'production' && BUILD_INFO.commit !== '';

/** The request as sent, its ids, the player's database, its APL uuids and the selected items left out, with the API version and the build. */
export const dropsCacheKey = (request: BulkSimRequest): string => {
	const sent = BulkSimRequest.clone(request);
	sent.requestId = '';
	sent.baseRequest!.requestId = '';
	const player = sent.baseRequest!.raid!.parties[0].players[0];
	player.database = undefined;
	// The sim reads an APL value's uuid only to tie a validation message to it (ValidationMessageByUUID), so it moves no
	// result. The rotation editor mints one, with no notification, on a value that has none.
	if (player.rotation) player.rotation = omitDeep(player.rotation, ['uuid']);
	// The ranking leaves the Max unread (bulkRankingFinish), so it moves no result.
	if (sent.baseRequest!.simOptions!.precision) sent.baseRequest!.simOptions!.precision.maxIterationMultiplier = 0;
	if (sent.bulkSettings) sent.bulkSettings.items = [];
	return `api-v${CURRENT_API_VERSION}:${BUILD_INFO.commit}:${hashString(BulkSimRequest.toJsonString(sent))}`;
};

const openDropsCacheDb = (): Promise<IDBPDatabase<DropsCacheDb>> =>
	openDB<DropsCacheDb>(DROPS_CACHE_DB_NAME, DROPS_CACHE_DB_VERSION, {
		upgrade(db) {
			db.createObjectStore(DROPS_CACHE_STORE).createIndex('byLastAccessedAt', 'lastAccessedAt');
		},
	});

/** The stored rows under each key the cache holds, read and marked used in one transaction. Any failure reads as none held. */
export const readDropsCache = async (keys: readonly string[]): Promise<Map<string, DropsCacheRow[]>> => {
	const found = new Map<string, DropsCacheRow[]>();
	if (!keys.length) return found;
	let db: IDBPDatabase<DropsCacheDb> | null = null;
	try {
		db = await openDropsCacheDb();
		const tx = db.transaction(DROPS_CACHE_STORE, 'readwrite');
		const records = await Promise.all(keys.map(key => tx.store.get(key)));
		const now = Date.now();
		await Promise.all([...keys.flatMap((key, i) => (records[i] ? [tx.store.put({ ...records[i], lastAccessedAt: now }, key)] : [])), tx.done]);
		keys.forEach((key, i) => {
			if (records[i]) found.set(key, records[i].rows);
		});
	} catch (error) {
		console.warn('[Drops Cache] Failed to read cached Drops results.', error);
		found.clear();
	} finally {
		db?.close();
	}
	return found;
};

const pruneDropsCache = async (db: IDBPDatabase<DropsCacheDb>, now: number) => {
	const tx = db.transaction(DROPS_CACHE_STORE, 'readwrite');
	const index = tx.store.index('byLastAccessedAt');
	await deleteOldest(index, { olderThan: now - DROPS_CACHE_MAX_AGE_MS });
	await deleteOldest(index, { limit: (await tx.store.count()) - DROPS_CACHE_MAX_ENTRIES });
	await tx.done;
};

/** Stores each entry's rows under its key. A failure stores nothing and is no error. */
export const writeDropsCache = async (entries: ReadonlyArray<{ key: string; rows: DropsCacheRow[] }>): Promise<void> => {
	if (!entries.length) return;
	let db: IDBPDatabase<DropsCacheDb> | null = null;
	try {
		db = await openDropsCacheDb();
		const now = Date.now();
		await pruneDropsCache(db, now);
		const tx = db.transaction(DROPS_CACHE_STORE, 'readwrite');
		await Promise.all([...entries.map(entry => tx.store.put({ rows: entry.rows, lastAccessedAt: now }, entry.key)), tx.done]);
	} catch (error) {
		console.warn('[Drops Cache] Failed to store Drops results.', error);
	} finally {
		db?.close();
	}
};
