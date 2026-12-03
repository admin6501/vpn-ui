'use strict';

const assert = require('node:assert/strict');
const { chromium } = require('playwright');

(async () => {
    const browser = await chromium.launch({
        executablePath: process.env.NODE_UI_CHROME || undefined,
        args: ['--no-sandbox'],
    });
    try {
        for (const width of [1440, 390, 320]) {
            const page = await browser.newPage({ viewport: { width, height: 900 } });
            await page.addInitScript(({ dark, ultra }) => {
                localStorage.setItem('dark-mode', String(dark));
                localStorage.setItem('isUltraDarkThemeEnabled', String(ultra));
            }, { dark: width !== 390, ultra: width === 320 });
            const errors = [];
            page.on('pageerror', error => errors.push(error.message));
            const now = Date.now();
            const purged = [];
            const purgeFilters = [];
            const geoChanges = [];
            let recording = true;
            let detailRequests = 0;
            await page.route('**/panel/api/activity/**', async route => {
                const url = new URL(route.request().url());
                let obj = {};
                if (route.request().method() === 'POST' && url.pathname.endsWith('/clientConnections/geo')) {
                    geoChanges.push(route.request().postDataJSON().enabled);
                } else if (route.request().method() === 'POST' && url.pathname.includes('/clientConnections/preference/')) {
                    recording = route.request().postDataJSON().enabled;
                } else if (route.request().method() === 'POST' && url.pathname.endsWith('/purge')) {
                    purged.push(url.pathname);
                    purgeFilters.push(route.request().postDataJSON());
                } else if (url.pathname.endsWith('/clientConnections')) {
                    obj = { more: false, rows: [
                        { id: 8, email: 'long-client-name-for-browser@example.test', comment: 'Client note', enabled: recording, ips: 2, lastSeen: now },
                    ] };
                } else if (url.pathname.endsWith('/clientConnections/8/onlineIPs')) {
                    obj = ['2001:4860:4860:0000:abcd:ef01:2345:6789'];
                } else if (url.pathname.endsWith('/clientConnections/8')) {
                    detailRequests++;
                    const sessions = [
                        { id: 'demo-session', tag: 'inbound-443', inboundName: 'VLESS-session-A', ip: '9.9.9.9',
                            startedAt: now - 120000, endedAt: now, lastSeen: now, upload: 2048, download: 4096, online: false },
                        { id: 'sampled-session', tag: 'GRE-sampled', ip: '8.8.8.8',
                            startedAt: now - 60000, endedAt: now, lastSeen: now, observed: true, volumeUnavailable: true },
                    ];
                    obj = purged.length ? { sessions, ips: [], domains: [], moreIPs: false, moreSites: false } : {
                        sessions,
                        ips: [{ ip: url.searchParams.get('ipPage') === '2' ? '1.1.1.1' : '2001:4860:4860:0000:abcd:ef01:2345:6789',
                            operator: 'Example network', region: 'Example province', city: 'Example city', lastSeen: now }],
                        domains: [{ domain: 'long-subdomain-for-responsive-layout.example.test', firstSeen: now - 120000, lastSeen: now,
                            connections: 3, completed: 2, connectionMillis: 120000 }],
                        moreIPs: url.searchParams.get('ipPage') !== '2', moreSites: false,
                    };
                }
                await route.fulfill({ json: { success: true, obj } });
            });
            await page.goto(process.env.CONNECTION_ACTIVITY_URL);
            const geo = page.locator('.connection-activity .panel-activity-inline button[role="switch"]');
            if (width === 1440) {
                for (const enabled of [true, false]) {
                    await geo.click();
                    await page.waitForFunction(value =>
                        (document.querySelector('.connection-activity .panel-activity-inline button[role="switch"]').getAttribute('aria-checked') === 'true') === value, enabled, { timeout: 5000 });
                }
                assert.deepEqual(geoChanges, [true, false]);
            }
            const recordingSwitch = page.locator('.connection-recording-toggle');
            if (width === 1440) {
                await Promise.all([
                    page.waitForResponse(response => response.request().method() === 'POST' &&
                        response.url().includes('/clientConnections/preference/')),
                    recordingSwitch.click(),
                ]);
                await page.waitForFunction(() => {
                    const toggle = document.querySelector('.connection-recording-toggle');
                    return toggle && toggle.getAttribute('aria-checked') !== 'true';
                }, null, { timeout: 5000 });
                assert.equal(recording, false);
            }
            await page.locator('.connection-open').click();
            const modal = page.locator('.connection-details');
            await modal.getByText('VLESS-session-A', { exact: true }).waitFor();
            await modal.getByText('6.00 KB', { exact: true }).waitFor();
            const sampled = modal.locator('.connection-detail-list > li').filter({ hasText: 'GRE-sampled' });
            await sampled.getByText(/Observed window|بازهٔ مشاهده‌شده/).waitFor();
            assert.equal(await sampled.locator('.connection-facts bdi').filter({ hasText: '—' }).count(), 3);
            if (width === 1440) {
                const before = detailRequests;
                await modal.locator('.connection-refresh-options input[type="checkbox"]').check();
                await page.evaluate(() => { document.querySelector('#app').__vue__.refreshOptions.sessions.interval = 5; });
                await page.waitForResponse(response => new URL(response.url()).pathname.endsWith('/clientConnections/8'), { timeout: 8000 });
                assert.ok(detailRequests > before, 'automatic refresh loads the open report');
                await modal.locator('button.connection-tab-destinations').click();
                assert.equal(await modal.locator('.connection-refresh-options input[type="checkbox"]').isChecked(), false);
                await modal.locator('button.connection-tab-sessions').click();
                await modal.locator('.connection-refresh-options input[type="checkbox"]').uncheck();
            }
            assert.equal(await modal.locator('.connection-purge-options').count(), 0);
            assert.equal(await modal.getByText('Example city', { exact: true }).count(), 0, 'destination data is in its own tab');
            await modal.locator('button.connection-tab-destinations').click();
            await modal.getByText('Example city', { exact: true }).waitFor();
            if (width === 1440) {
                const ipRow = modal.locator('li').filter({ hasText: '2001:4860:4860:0000:abcd:ef01:2345:6789' });
                await ipRow.locator('.ant-tag-green').waitFor({ timeout: 8000 });
            }

            await modal.getByText('long-subdomain-for-responsive-layout.example.test', { exact: true }).waitFor();
            assert.ok(await modal.locator('bdi[dir=ltr]').count() >= 2);
            const bounds = await modal.evaluate(el => ({
                document: document.documentElement.scrollWidth,
                viewport: innerWidth,
                content: el.scrollWidth,
                available: el.clientWidth,
            }));
            assert.ok(bounds.document <= bounds.viewport + 1 && bounds.content <= bounds.available + 1, JSON.stringify(bounds));
            const contrast = await modal.locator('.connection-facts dt').first().evaluate(label => {
                const luminance = color => {
                    const rgb = color.match(/\d+(?:\.\d+)?/g).slice(0, 3).map(value => Number(value) / 255);
                    const linear = rgb.map(value => value <= 0.04045 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4);
                    return linear[0] * 0.2126 + linear[1] * 0.7152 + linear[2] * 0.0722;
                };
                const foreground = luminance(getComputedStyle(label).color);
                const background = luminance(getComputedStyle(label.closest('li')).backgroundColor);
                return (Math.max(foreground, background) + 0.05) / (Math.min(foreground, background) + 0.05);
            });
            assert.ok(contrast >= 4.5, `${width}px text contrast ${contrast}`);
            await modal.locator('section').first().locator('.panel-activity-controls button').last().click();
            await modal.getByText('1.1.1.1', { exact: true }).waitFor();
            if (width === 320) {
                await modal.locator('button.connection-purge-client').click();
                const options = modal.locator('.connection-purge-options');
                await options.locator('input[type="checkbox"]').first().uncheck();
                await options.locator('.connection-purge-from').fill('2026-11-15');
                assert.ok(await options.locator('button.connection-confirm-purge').isDisabled());
                await options.locator('.connection-purge-through').fill('2026-11-19');
                await options.locator('button.connection-confirm-purge').click();
                assert.equal(purged.length, 0, 'purge must ask for confirmation');
                await page.locator('.ant-popover:visible .ant-btn-primary').click();
                await modal.getByText('1.1.1.1', { exact: true }).waitFor({ state: 'hidden' });
                assert.ok(purged[0].endsWith('/8/purge'));
                assert.deepEqual(purgeFilters[0], { sessions: false, details: true, from: '2026-11-15', through: '2026-11-19' });
                await modal.locator('button.connection-tab-sessions').click();
                await modal.getByText('VLESS-session-A', { exact: true }).waitFor();
            }
            await page.keyboard.press('Escape');
            await modal.waitFor({ state: 'hidden', timeout: 5000 }).catch(async error => {
                const state = await page.evaluate(() => {
                    const vue = document.querySelector('#app')?.__vue__;
                    return { visible: vue?.detail?.visible, purging: vue?.purging, focus: document.activeElement?.className };
                });
                throw new Error(`${width}px ${JSON.stringify(state)}: ${error.message}`);
            });
            if (width === 320) {
                await page.locator('button.connection-purge-all').click();
                assert.equal(purged.length, 1, 'bulk purge must ask for confirmation');
                await Promise.all([
                    page.waitForResponse(response => response.request().method() === 'POST' && response.url().endsWith('/clientConnections/purge')),
                    page.locator('.ant-popover:visible .ant-btn-primary').click(),
                ]);
                assert.ok(purged[1].endsWith('/clientConnections/purge'));
            }
            assert.deepEqual(errors, []);
            await page.close();
        }
    } finally {
        await browser.close();
    }
})().catch(error => {
    console.error(error);
    process.exitCode = 1;
});
