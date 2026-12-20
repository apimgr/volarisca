(function() {
    'use strict';

    const panel = document.getElementById('airport-metar');
    if (!panel) return;

    const status = panel.querySelector('[data-metar-status]');
    const report = panel.querySelector('[data-metar-report]');
    const raw = panel.querySelector('[data-metar-raw]');
    const observed = panel.querySelector('[data-metar-observed]');
    const stale = panel.querySelector('[data-metar-stale]');
    const source = panel.querySelector('[data-metar-source]');
    const endpoint = panel.dataset.apiBase + '/airports/' + encodeURIComponent(panel.dataset.station) + '/metar';
    const controller = new AbortController();
    const timeout = setTimeout(function() { controller.abort(); }, 8000);

    fetch(endpoint, {
        headers: {Accept: 'application/json'},
        credentials: 'same-origin',
        signal: controller.signal
    }).then(function(response) {
        if (response.status === 204) {
            status.textContent = panel.dataset.empty;
            return null;
        }
        if (!response.ok) throw new Error('METAR request failed');
        return response.json();
    }).then(function(payload) {
        if (!payload) return;
        const value = payload.data || payload;
        if (!value.rawReport || !value.observedAt) {
            status.textContent = panel.dataset.empty;
            return;
        }
        raw.textContent = value.rawReport;
        observed.dateTime = value.observedAt;
        observed.textContent = value.observedAt;
        stale.hidden = !value.stale;
        const sourceURL = new URL(value.sourceUrl);
        if (sourceURL.protocol !== 'https:' || sourceURL.hostname !== 'aviationweather.gov') {
            throw new Error('METAR source URL is invalid');
        }
        source.href = sourceURL.href;
        source.textContent = value.source;
        report.hidden = false;
        status.textContent = value.stale ? panel.dataset.stale : '';
    }).catch(function() {
        status.textContent = panel.dataset.unavailable;
    }).finally(function() {
        clearTimeout(timeout);
    });
})();
