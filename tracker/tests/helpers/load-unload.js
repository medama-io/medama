// @ts-check
import { expect, test } from '@playwright/test';
import {
	addRequestListeners,
	createURL,
	matchRequests,
	TIMEOUT_DELAY,
} from './helpers';

// Chromium may not expose sendBeacon during navigation. Check what reached
// the fixture proxy using the beacon ID of the page we just left.
/** @param {import('@playwright/test').Page} page */
async function expectPreviousUnload(page) {
	const loads = (await page.requests()).filter(
		(req) => req.method() === 'POST' && req.postDataJSON()?.e === 'load',
	);
	const beacon = loads.at(-2)?.postDataJSON().b;
	expect(beacon).toBeTruthy();
	await expect
		.poll(async () => {
			const response = await page.request.get('/unload', {
				params: { b: beacon },
			});
			return response.status();
		})
		.toBe(204);
}

/**
 * Create test block for all page loading related tests. This also includes data-m:load custom properties.
 *
 * @param {import('./helpers').Tests} name
 */
const loadUnloadTests = (name) => {
	test.describe('load', () => {
		test('unique visitor load event', async ({ page }) => {
			const expectedRequests = [
				{
					method: 'GET',
					url: '/api/event/ping',
					status: 200,
					responseBody: '0',
				},
				{
					method: 'GET',
					url: '/api/event/ping?u',
					status: 200,
					responseBody: '0',
				},
				{
					method: 'POST',
					url: '/api/event/hit',
					status: 204,
					postData: {
						e: 'load',
						u: createURL(name, 'index.html', false),
						r: '',
						p: true,
						q: true,
						d: {
							load: 'test',
							load2: 'test2',
							load3: 'test2',
						},
					},
				},
			];

			const listeners = addRequestListeners(page, expectedRequests);

			await page.goto(createURL(name, 'index.html'), { waitUntil: 'load' });
			await page.waitForLoadState();

			await matchRequests(page, listeners, expectedRequests);
		});

		test('returning visitor second load event', async ({ page }) => {
			const expectedRequests = [
				{
					method: 'GET',
					url: '/api/event/ping',
					status: 200,
					responseBody: '1',
				},
				{
					method: 'GET',
					url: '/api/event/ping?u',
					status: 200,
					responseBody: '1',
				},
				{
					method: 'POST',
					url: '/api/event/hit',
					status: 204,
					postData: {
						e: 'load',
						u: createURL(name, 'index.html', false),
						r: '',
						p: false, // Returning visitor
						q: false, // Not a new page view
						d: {
							load: 'test',
							load2: 'test2',
							load3: 'test2',
						},
					},
				},
			];

			// First load, should be a new visitor
			await page.goto(createURL(name, 'index.html'), {
				waitUntil: 'networkidle',
			});

			const listeners = addRequestListeners(page, expectedRequests);

			// Refresh page for second load
			await page.reload({ waitUntil: 'networkidle' });

			await matchRequests(page, listeners, expectedRequests);
			await expectPreviousUnload(page);
		});

		test('unique visitor navigates to a new page', async ({ page }) => {
			const expectedRequests = [
				{
					method: 'GET',
					url: '/api/event/ping?u',
					status: 200,
					responseBody: '0',
				},
				{
					method: 'POST',
					url: '/api/event/hit',
					status: 204,
					postData: {
						e: 'load',
						u: createURL(name, 'about', false),
						p: false, // Returning visitor
						q: true, // New page view
						d: {
							load: 'test',
							load2: 'test2',
							load3: 'test2',
						},
					},
				},
			];

			// First load, should be a new visitor
			await page.goto(createURL(name, 'index.html'), {
				waitUntil: 'networkidle',
			});

			const listeners = addRequestListeners(page, expectedRequests);

			// Navigate to about page using proper routing
			await page.getByRole('link', { name: 'About' }).click();
			await page.waitForTimeout(TIMEOUT_DELAY);
			await page.waitForLoadState('networkidle');

			await matchRequests(page, listeners, expectedRequests);
			await expectPreviousUnload(page);
		});

		test('returning visitor navigates to visited page', async ({ page }) => {
			const expectedRequests = [
				{
					method: 'GET',
					url: '/api/event/ping?u',
					status: 200,
					responseBody: '1',
				},
				{
					method: 'POST',
					url: '/api/event/hit',
					status: 204,
					postData: {
						e: 'load',
						u: createURL(name, 'index', false),
						p: false, // Returning visitor
						q: false, // Returning page view
						d: {
							load: 'test',
							load2: 'test2',
							load3: 'test2',
						},
					},
					ignoreBrowsers: ['webkit'],
				},
				/**
				 * @note WebKit browsers do not send If-Modified-Since headers for MPA websites
				 * leading to p=true in this test.
				 * @see https://stackoverflow.com/a/75944210
				 */
				{
					method: 'POST',
					url: '/api/event/hit',
					status: 204,
					postData: {
						e: 'load',
						u: createURL(name, 'index', false),
						p: name === 'simple', // Returning visitor
						q: false, // Returning page view
						d: {
							load: 'test',
							load2: 'test2',
							load3: 'test2',
						},
					},
					ignoreBrowsers: ['firefox', 'chrome', 'msedge', 'chromium'],
				},
			];

			// First load, should be a new visitor
			await page.goto(createURL(name, 'index.html'), {
				waitUntil: 'networkidle',
			});

			// Navigate to about page to cache visit
			await page.getByRole('link', { name: 'About' }).click();
			await page.waitForTimeout(TIMEOUT_DELAY);
			await page.waitForLoadState('networkidle');

			const listeners = addRequestListeners(page, expectedRequests);

			// Navigate back to home page to test returning visitor
			await page.getByRole('link', { name: 'Home' }).click();
			await page.waitForLoadState('networkidle');

			await matchRequests(page, listeners, expectedRequests);
			await expectPreviousUnload(page);
		});

		test('returning visitors uses back button to visited page', async ({
			page,
		}) => {
			const expectedRequests = [
				{
					method: 'GET',
					url: '/api/event/ping?u',
					status: 200,
					responseBody: '1',
				},
				{
					method: 'POST',
					url: '/api/event/hit',
					status: 204,
					postData: {
						e: 'load',
						u: createURL(name, 'index', false),
						p: false, // Returning visitor
						q: false, // Returning page view
						d: {
							load: 'test',
							load2: 'test2',
							load3: 'test2',
						},
					},
					ignoreBrowsers: ['webkit'],
				},
				/**
				 * @note WebKit browsers do not send If-Modified-Since headers for MPA websites
				 * leading to p=true in this test.
				 * @see https://stackoverflow.com/a/75944210
				 */
				{
					method: 'POST',
					url: '/api/event/hit',
					status: 204,
					postData: {
						e: 'load',
						u: createURL(name, 'index', false),
						p: name === 'simple', // Returning visitor
						q: false, // Returning page view
						d: {
							load: 'test',
							load2: 'test2',
							load3: 'test2',
						},
					},
					ignoreBrowsers: ['firefox', 'chrome', 'msedge', 'chromium'],
				},
			];

			// First load, should be a new visitor
			await page.goto(createURL(name, 'index.html'), {
				waitUntil: 'networkidle',
			});

			// Navigate to about page to cache visit
			await page.getByRole('link', { name: 'About' }).click();
			await page.waitForTimeout(TIMEOUT_DELAY);
			await page.waitForLoadState('networkidle');

			const listeners = addRequestListeners(page, expectedRequests);

			// Navigate back to home page to test returning visitor
			await page.goBack();
			await page.waitForLoadState('networkidle');

			await matchRequests(page, listeners, expectedRequests);
			await expectPreviousUnload(page);
		});
	});
};

export { loadUnloadTests };
