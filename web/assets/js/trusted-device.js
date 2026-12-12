(() => {
    const dialog = document.getElementById('panel-device-lock');
    if (!dialog) return;
    const standalone = Boolean(document.getElementById('device-lock-page'));
    const channel = typeof BroadcastChannel === 'function' ? new BroadcastChannel('vpnui-device:' + basePath) : null;
    let state, lastTouch = 0, pendingTouch = false, idleSeconds = 0, idleTimer;
    let statusRequest;

    const post = (action, data = {}) => axios.post(
        'trusted-device/' + (['enroll', 'recover'].includes(action) ? 'authenticate' : ['unlock', 'change'].includes(action) ? 'pin' : 'update'),
        { ...data, action },
    );
    const signal = () => channel?.postMessage('check');
    const reauthenticate = () => window.location.assign(basePath + 'login-device-reauth');

    function display(next) {
        state = next.state;
        idleSeconds = next.idle || 0;
        const button = document.getElementById('panel-lock-now');
        if (button) button.hidden = state !== 'open';
        if (state === 'invalid') return reauthenticate();
        if (state === 'locked') {
            if (!dialog.open) {
                dialog.classList.toggle('dark', Boolean(document.querySelector('.bo-shell.dark, body.dark, html.dark')) || localStorage.getItem('dark-mode') === 'true');
                dialog.showModal();
            }
        } else if (dialog.open) {
            dialog.close();
            dialog.querySelectorAll('form').forEach(form => form.reset());
            if (standalone) window.location.reload();
        } else if (standalone && state !== undefined) {
            window.location.reload();
        }
    }

    async function check(details = false) {
        if (statusRequest && !details) return statusRequest;
        const request = axios.post('trusted-device/status', { details }).then(({ data }) => {
            display(data);
            return data;
        });
        if (!details) statusRequest = request;
        try {
            return await request;
        } finally {
            if (statusRequest === request) statusRequest = null;
        }
    }

    function runCheck() {
        check().catch(() => {});
    }

    async function touch() {
        if (!pendingTouch || state !== 'open') return;
        pendingTouch = false;
        lastTouch = Date.now();
        try {
            await post('activity');
            clearTimeout(idleTimer);
            if (idleSeconds) idleTimer = setTimeout(runCheck, idleSeconds * 1000);
        } catch {
            runCheck();
        }
    }

    for (const type of ['pointerdown', 'keydown', 'input']) {
        document.addEventListener(type, event => {
            if (!event.isTrusted || state !== 'open' || dialog.contains(event.target) || event.target.closest?.('#panel-lock-now')) return;
            pendingTouch = true;
            if (Date.now() - lastTouch > 2000) touch();
        }, { passive: true });
    }
    setInterval(touch, 2000);
    setInterval(() => { if (state || standalone) runCheck(); }, 5000);
    document.addEventListener('visibilitychange', () => { if (!document.hidden) runCheck(); });
    if (channel) channel.onmessage = runCheck;
    dialog.addEventListener('cancel', event => event.preventDefault());

    document.addEventListener('click', async event => {
        const button = event.target.closest?.('#panel-lock-now');
        if (!button || button.disabled) return;
        button.disabled = true;
        try {
            await post('lock');
            display({ state: 'locked' });
            signal();
        } catch {
            runCheck();
        } finally {
            button.disabled = false;
            runCheck();
        }
    });

    for (const [id, action] of [['device-unlock-form', 'unlock'], ['device-recovery-form', 'recover']]) {
        const form = document.getElementById(id);
        form.addEventListener('submit', async event => {
            event.preventDefault();
            const submit = form.querySelector('button[type=submit]');
            const error = form.querySelector('[role=alert]');
            error.textContent = '';
            submit.disabled = true;
            try {
                await post(action, Object.fromEntries(new FormData(form)));
                form.reset();
                signal();
                if (action === 'recover') reauthenticate();
                else await check();
            } catch (failure) {
                error.textContent = failure.response?.data?.msg || failure.message;
            } finally {
                submit.disabled = false;
            }
        });
    }

    axios.interceptors.response.use(undefined, error => {
        if (error.response?.status === 423 && error.response.data?.obj?.deviceLocked) {
            display({ state: 'locked' });
            signal();
        }
        throw error;
    });

    window.trustedDevicePanel = { check, post, signal };
    runCheck();
})();
