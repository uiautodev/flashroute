export function openExternal(url) {
	if (!url || typeof window === 'undefined') return;
	// Wails v3 exposes its runtime as window.wails; the window.runtime object
	// only existed in Wails v2. Without the bridge a desktop webview silently
	// drops window.open, so the link would do nothing.
	if (window.wails?.Browser?.OpenURL) {
		window.wails.Browser.OpenURL(url);
		return;
	}
	window.open(url, '_blank', 'noopener,noreferrer');
}

export function isExternalURL(href) {
	try {
		const url = new URL(href, window.location.href);
		return (url.protocol === 'http:' || url.protocol === 'https:') && url.origin !== window.location.origin;
	} catch {
		return false;
	}
}
