import { clamp } from '@sim/utils/math';
import { useCallback, useEffect, useState } from 'react';

export const PLAYBACK_SPEEDS = ['0.5', '1', '2', '4'] as const;
export type PlaybackSpeed = (typeof PLAYBACK_SPEEDS)[number];

export interface Playback {
	/** Seconds, always between the start and the end. */
	readonly time: number;
	readonly setTime: (time: number) => void;
	readonly playing: boolean;
	/** Plays or pauses. At the end it plays from the start again. */
	readonly toggle: () => void;
	readonly speed: PlaybackSpeed;
	readonly setSpeed: (speed: PlaybackSpeed) => void;
}

/** A time that starts at `start` and plays on to `end`. It holds where it is while `active` is off. */
export const usePlayback = (start: number, end: number, active: boolean): Playback => {
	const [current, setCurrent] = useState(start);
	const [playing, setPlaying] = useState(false);
	const [speed, setSpeed] = useState<PlaybackSpeed>('1');
	const time = clamp(current, start, end);

	useEffect(() => {
		if (!playing || !active) return;
		let last: number | null = null;
		let frame = requestAnimationFrame(function step(now: number) {
			if (last !== null) {
				const elapsed = ((now - last) / 1000) * Number(speed);
				setCurrent(at => Math.min(end, at + elapsed));
			}
			last = now;
			frame = requestAnimationFrame(step);
		});
		return () => cancelAnimationFrame(frame);
	}, [playing, active, speed, end]);

	useEffect(() => {
		if (playing && time >= end) setPlaying(false);
	}, [playing, time, end]);

	const toggle = useCallback(() => {
		if (!playing && time >= end) setCurrent(start);
		setPlaying(!playing);
	}, [playing, time, start, end]);

	const setTime = useCallback((next: number) => setCurrent(clamp(next, start, end)), [start, end]);

	return { time, setTime, playing, toggle, speed, setSpeed };
};
