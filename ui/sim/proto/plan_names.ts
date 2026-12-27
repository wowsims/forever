import i18n from '@i18n/config';

const PLANNER = 'settings_tab.encounter.planner';

/** An event of an encounter plan by its own name, else by its kind's and its place, "Wave 2". `kind` is a key of the planner's `events`. */
export const planEventName = (name: string | undefined, kind: string, index: number): string =>
	name || i18n.t(`${PLANNER}.event_name`, { event: i18n.t(`${PLANNER}.events.${kind}`), number: index + 1 });

/** An add of a wave by its own name, else "Add 2". */
export const planAddName = (name: string, index: number): string => name || i18n.t(`${PLANNER}.adds.add_title`, { number: index + 1 });

/** The first of several of one name keeps it bare. The ones after it count from 2. */
export const occurrenceName = (name: string, occurrence: number): string =>
	occurrence > 1 ? i18n.t(`${PLANNER}.occurrence_name`, { name, number: occurrence }) : name;
