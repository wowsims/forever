import { type ComponentType, lazy } from 'react';

import { reportMissingPageFile } from '../tracking/sentry';
import { MissingPageFile } from './MissingPageFile';

type Charts = typeof import('./charts');

// chart.js and its setup load with the first chart drawn, not with the page. Each one renders inside a Suspense. React
// takes the whole page down when a lazy component fails to load, so a message takes the chart's place.
const chart = <K extends 'Bar' | 'Chart' | 'Line'>(name: K) =>
	lazy<Charts[K]>(() =>
		import('./charts').then(
			module => ({ default: module[name] }),
			(error: unknown) => {
				reportMissingPageFile(error);
				return { default: MissingPageFile as ComponentType as Charts[K] };
			},
		),
	);

export const Bar = chart('Bar');
export const Chart = chart('Chart');
export const Line = chart('Line');
