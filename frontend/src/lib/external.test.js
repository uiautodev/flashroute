import assert from 'node:assert/strict';
import test from 'node:test';
import { isExternalURL, openExternal } from './external.js';

function withWindow(stub, fn) {
	globalThis.window = {
		location: { href: 'http://127.0.0.1:8080/', origin: 'http://127.0.0.1:8080' },
		...stub
	};
	try {
		fn();
	} finally {
		delete globalThis.window;
	}
}

test('openExternal uses the Wails v3 browser bridge', () => {
	const calls = [];
	withWindow(
		{
			wails: { Browser: { OpenURL: (url) => calls.push(['desktop', url]) } },
			open: (...args) => calls.push(['window.open', ...args])
		},
		() => openExternal('https://github.com/uiautodev/flashroute')
	);
	assert.deepEqual(calls, [['desktop', 'https://github.com/uiautodev/flashroute']]);
});

test('openExternal falls back to window.open in a browser', () => {
	const calls = [];
	withWindow(
		{ open: (...args) => calls.push(args) },
		() => openExternal('https://github.com/uiautodev/flashroute')
	);
	assert.deepEqual(calls, [['https://github.com/uiautodev/flashroute', '_blank', 'noopener,noreferrer']]);
});

test('isExternalURL only accepts other http(s) origins', () => {
	withWindow({}, () => {
		assert.equal(isExternalURL('#chat'), false);
		assert.equal(isExternalURL('/api/status'), false);
		assert.equal(isExternalURL('http://127.0.0.1:8080/settings'), false);
		assert.equal(isExternalURL('https://github.com/uiautodev/flashroute'), true);
	});
});
