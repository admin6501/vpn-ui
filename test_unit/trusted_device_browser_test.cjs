'use strict';

const assert = require('node:assert/strict');
const { chromium } = require('playwright');

// Composite a (possibly translucent) text colour over its surface, then compare
// the two with the WCAG contrast formula. The device row is ant's List, whose
// stock colour is rgba(0,0,0,.65): legible on white, invisible on the dark card.
function luminance({ r, g, b }) {
    const channel = value => {
        const v = value / 255;
        return v <= 0.03928 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4);
    };
    return 0.2126 * channel(r) + 0.7152 * channel(g) + 0.0722 * channel(b);
}
function parseColor(value) {
    const parts = value.match(/rgba?\(([^)]+)\)/)[1].split(',').map(Number);
    return { r: parts[0], g: parts[1], b: parts[2], a: parts.length > 3 ? parts[3] : 1 };
}
function contrastOver(text, surface) {
    const fg = parseColor(text);
    const bg = parseColor(surface);
    const blend = {
        r: fg.r * fg.a + bg.r * (1 - fg.a),
        g: fg.g * fg.a + bg.g * (1 - fg.a),
        b: fg.b * fg.a + bg.b * (1 - fg.a),
    };
    const a = luminance(blend);
    const b = luminance(bg);
    return (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05);
}

(async () => {
    const browser = await chromium.launch({
        headless: true,
        executablePath: process.env.NODE_UI_CHROME || undefined,
        args: ['--no-sandbox', '--disable-dev-shm-usage'],
    });
    try {
        const base = process.env.TRUSTED_UI_BASE;
        const fa = process.env.TRUSTED_UI_LANG === 'fa-IR';
        const context = await browser.newContext({ locale: process.env.TRUSTED_UI_LANG });
        await context.addInitScript(dark => localStorage.setItem('dark-mode', dark), fa);
        await context.route('**/panel/api/activity/notices', route => route.fulfill({ json: { success: true, obj: {} } }));
        await context.route('**/panel/api/clients/groups', route => route.fulfill({ json: { success: true, obj: [] } }));
        const page = await context.newPage();
        await page.setViewportSize(fa ? { width: 390, height: 844 } : { width: 1280, height: 900 });
        const errors = [];
        page.on('pageerror', error => errors.push(error.message));
        page.setDefaultTimeout(7500);
        const login = await page.request.post(base + 'login', {
            form: { username: 'trusted-browser-owner', password: 'trusted-browser-password' },
        });
        assert.equal((await login.json()).success, true);

        await page.goto(base + 'panel/security');
        const section = page.locator('#trusted-devices');
        await section.waitFor();
        await section.getByRole('switch').click();
        await section.locator('form').first().getByRole('button', { name: fa ? 'ذخیره' : 'Save', exact: true }).click();
        const trust = section.getByRole('button', { name: fa ? 'Trusted کردن این دستگاه' : 'Trust this device' });
        await trust.click();
        await page.keyboard.press('Escape');
        await trust.waitFor();
        await trust.click();
        const enrollment = page.locator('.ant-modal').filter({ hasText: fa ? 'Trusted کردن این دستگاه' : 'Trust this device' });
        const fields = enrollment.locator('input[type=password]');
        await fields.nth(0).fill('123456');
        await fields.nth(1).fill('123456');
        await fields.nth(2).fill('trusted-browser-password');
        await enrollment.locator('button[type=submit]').click();
        await page.locator('#panel-lock-now').waitFor();
        const second = await context.newPage();
        await second.goto(base + 'panel/security');
        await second.locator('#panel-lock-now').waitFor();
        const card = page.locator('#trusted-devices .ant-card');
        assert.equal(await card.isVisible(), true);
        assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true, 'device card must fit viewport');

        const draft = page.locator('input[autocomplete=new-password]');
        await draft.fill('unsaved-draft');
        await page.locator('#panel-lock-now').click();
        await page.locator('#panel-device-lock[open]').waitFor();
        await second.locator('#panel-device-lock[open]').waitFor();
        assert.equal(await page.locator('#panel-device-lock').evaluate(el => getComputedStyle(el).backgroundColor), fa ? 'rgb(21, 31, 49)' : 'rgb(255, 255, 255)');
        await second.reload();
        await second.locator('#panel-device-lock[open]').waitFor();
        await second.locator('#device-unlock-pin').fill('123456');
        await second.locator('#device-unlock-form button[type=submit]').click();
        await second.locator('#panel-lock-now').waitFor();
        await page.locator('#panel-device-lock[open]').waitFor({ state: 'hidden' });
        assert.equal(new URL(second.url()).pathname, new URL(base + 'panel/security').pathname);
        assert.equal(await draft.inputValue(), 'unsaved-draft');

        // Every spec line on the device row (OS/browser, trust dates, PIN) must
        // clear 4.5:1 against the card in whichever theme is active. Before the
        // token fix these were all ant's stock rgba(0,0,0,.65) and vanished on dark.
        const deviceRow = await page.evaluate(() => {
            const item = document.querySelector('#trusted-devices .ant-list-item');
            const card = document.querySelector('#trusted-devices .ant-card');
            const color = el => el ? getComputedStyle(el).color : '';
            return {
                surface: getComputedStyle(card).backgroundColor,
                agent: color(item.querySelector('div[dir]')),
                meta: color(item.querySelector('small')),
            };
        });
        assert.ok(deviceRow.agent && deviceRow.meta, 'device row must show agent and trust details');
        assert.ok(contrastOver(deviceRow.agent, deviceRow.surface) >= 4.5,
            `device/browser line is not readable on this theme: ${deviceRow.agent} on ${deviceRow.surface}`);
        assert.ok(contrastOver(deviceRow.meta, deviceRow.surface) >= 4.5,
            `trust details are not readable on this theme: ${deviceRow.meta} on ${deviceRow.surface}`);

        await page.goto(base + 'panel/clients');
        await page.waitForFunction(() => typeof clientMembershipModal !== 'undefined');
        await page.evaluate(async () => {
            await clientMembershipModal.show({});
            clientMembershipModal.tab = 'limits';
        });
        const fairUse = page.locator('.bo-cf-switch').filter({ hasText: fa ? 'مصرف منصفانه' : 'Fair use' });
        await fairUse.getByRole('switch').click();
        const modal = page.locator('.ant-modal').filter({ hasText: fa ? 'مصرف منصفانه' : 'Fair use' });

        // The three fair-use labels are sentences in most locales; they have to
        // wrap inside their own column instead of overprinting the neighbour or
        // running past the dialog edge, and the inputs must stay on one baseline.
        const fairUseLayout = await page.evaluate(() => {
            const dialog = document.querySelector('.ant-modal').getBoundingClientRect();
            const rect = el => {
                const r = el.getBoundingClientRect();
                return { left: r.left, right: r.right, top: r.top, bottom: r.bottom, width: r.width };
            };
            const labels = [...document.querySelectorAll('.ant-modal .bo-cf-fairuse label')];
            return {
                dialog: { left: dialog.left, right: dialog.right },
                labels: labels.map(label => ({ ...rect(label), text: label.textContent, clipped: label.scrollWidth > label.clientWidth + 1 })),
                inputs: [...document.querySelectorAll('.ant-modal .bo-cf-fairuse .ant-input-number')].map(el => Math.round(rect(el).top)),
            };
        });
        assert.equal(fairUseLayout.labels.length, 3, 'fair use must render its three fields');
        for (const label of fairUseLayout.labels) {
            assert.ok(label.left >= fairUseLayout.dialog.left - 1 && label.right <= fairUseLayout.dialog.right + 1,
                `fair-use label "${label.text}" escapes the dialog`);
            assert.equal(label.clipped, false, `fair-use label "${label.text}" is clipped`);
        }
        for (let i = 0; i < fairUseLayout.labels.length; i++) {
            for (let j = i + 1; j < fairUseLayout.labels.length; j++) {
                const a = fairUseLayout.labels[i];
                const b = fairUseLayout.labels[j];
                const overlapX = Math.min(a.right, b.right) - Math.max(a.left, b.left);
                const overlapY = Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top);
                assert.ok(overlapX <= 0 || overlapY <= 0, `fair-use labels "${a.text}" and "${b.text}" overlap`);
            }
        }
        if (!fa) {
            assert.equal(new Set(fairUseLayout.inputs).size, 1, 'fair-use inputs must share a baseline');
        }
        assert.equal(await modal.locator('.ant-modal-footer .ant-btn-primary').isDisabled(), true);
        await page.evaluate(() => {
            Object.assign(clientMembershipModal.fairUse, {threshold: 5, down: 4.2, up: 2.1, showOnSub: true});
        });
        assert.equal(await modal.locator('.ant-modal-footer .ant-btn-primary').isDisabled(), false);
        assert.equal(await page.evaluate(() => clientMembershipModal.entryFor('vless', 'test@example.com').fairUse.showOnSub), true);
        assert.deepEqual(errors, []);
        console.log('Trusted devices and fair-use forms passed theme, viewport, lock, reload and input checks');
    } finally {
        await browser.close();
    }
})().catch(error => {
    console.error(error);
    process.exitCode = 1;
});
