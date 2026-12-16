import { CompressionStream, DecompressionStream } from 'node:stream/web';

import { cleanup } from '@testing-library/react';
import { afterEach } from 'vitest';

afterEach(cleanup);

// A test file in a vm pool has happy-dom's window as its global scope, and that window has neither stream. Share
// links and saved-data text are written and read through both.
Object.assign(globalThis, { CompressionStream, DecompressionStream });

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

// The analytics snippet is loaded by index_template.html, so `gtag` exists in a real page but not
// here. Tab activation reports a page view, and an analytics call must never decide navigation.
(globalThis as unknown as { gtag: () => void }).gtag = () => {};
