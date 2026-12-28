export type HolidayId = 'christmas';

/** `from` and `to` are month and day (`MM-DD`), both included. A `to` before its `from` ends in the next year. */
export interface Holiday {
	id: HolidayId;
	from: string;
	to: string;
}

const HOLIDAYS: readonly Holiday[] = [{ id: 'christmas', from: '12-23', to: '01-03' }];

const pad = (value: number) => String(value).padStart(2, '0');

/** The holiday on the visitor's own calendar day. */
export const holidayOn = (date: Date): HolidayId | undefined => {
	const day = `${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
	return HOLIDAYS.find(({ from, to }) => (from <= to ? from <= day && day <= to : day >= from || day <= to))?.id;
};

/**
 * Decorates the page while a holiday lasts. It only sets `data-holiday` on `<html>` and loads Holiday.css, which draws
 * everything as pseudo-elements that take no click. Outside a holiday the stylesheet is never requested. A page left
 * open changes at the visitor's midnight.
 */
export const startHoliday = () => {
	const now = new Date();
	const id = holidayOn(now);
	if (id) {
		document.documentElement.dataset.holiday = id;
		// A page without its decorations still works, so a failed load is not reported.
		import('./Holiday.css').catch(() => {});
	} else {
		delete document.documentElement.dataset.holiday;
	}
	const midnight = new Date(now.getFullYear(), now.getMonth(), now.getDate() + 1);
	window.setTimeout(startHoliday, midnight.getTime() - now.getTime() + 1000);
};
