/** Whether this tab may reload for `build` under `key`: once, and never without storage, where the reloads would loop. */
export const mayReloadOnce = (key: string, build: string): boolean => {
	try {
		if (sessionStorage.getItem(key) === build) return false;
		sessionStorage.setItem(key, build);
		return true;
	} catch {
		return false;
	}
};
