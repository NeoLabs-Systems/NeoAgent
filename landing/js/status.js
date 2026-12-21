(function () {
  'use strict';
  const labels = { operational: 'Working', degraded: 'Partly working', unavailable: 'Down', unknown: 'Unknown' };
  const titles = { operational: 'Everything is working.', degraded: 'Something needs attention.', unavailable: 'NeoAgent is down.', unknown: 'No status right now.' };
  const moods = { operational: 'done', degraded: 'waiting', unavailable: 'blocked', unknown: 'asleep' };
  const REQUEST_TIMEOUT_MS = 10000;
  let timer;
  let first = true;
  function node(tag, className, text) {
    const element = document.createElement(tag);
    if (className) element.className = className;
    if (text) element.textContent = text;
    return element;
  }
  function safeStatus(value) { return Object.hasOwn(labels, value) ? value : 'unknown'; }
  function formatTime(value) {
    if (!value) return '';
    const d = new Date(value);
    return Number.isNaN(d.getTime()) ? '' : d.toLocaleTimeString('en-GB');
  }
  function formatDateTime(value) {
    if (!value) return '';
    const d = new Date(value);
    return Number.isNaN(d.getTime()) ? '' : d.toLocaleString('en-GB');
  }
  function render(data) {
    const status = safeStatus(data.status);
    window.NeoMascot.setMood(document.getElementById('status-icon'), moods[status]);
    document.getElementById('overall').textContent = titles[status];
    document.getElementById('note').textContent = data.note || '';
    document.getElementById('updated').textContent = formatTime(data.updatedAt) || 'just now, without an answer';
    const items = Array.isArray(data.components) ? data.components : [];
    const list = document.getElementById('components');
    list.replaceChildren();
    items.forEach(function (item) {
      const state = safeStatus(item.status);
      const row = node('article', 'st-row');
      const details = node('div');
      details.append(node('h3', '', item.name), node('p', '', item.description));
      row.append(node('span', 'st-dot ' + state), details, node('b', state, labels[state]));
      list.append(row);
    });
    const chart = document.getElementById('history');
    chart.replaceChildren();
    const hours = Array.isArray(data.history) ? data.history : [];
    document.getElementById('history-block').hidden = !hours.length;
    chart.classList.toggle('grow', first && hours.length > 0);
    if (hours.length) first = false;
    hours.forEach(function (hour, i) {
      const state = safeStatus(hour.status);
      const bar = node('span', state);
      bar.style.setProperty('--i', i);
      const stamp = formatDateTime(hour.time);
      const stateLabel = state === 'unknown' ? 'No data' : labels[state];
      bar.title = stamp ? stamp + ': ' + stateLabel : stateLabel;
      chart.append(bar);
    });
    chart.setAttribute('aria-label', hours.length ? '48 hours of hourly status samples. Grey bars indicate no data.' : 'No status history available.');
  }
  function refresh() {
    if (document.documentElement.hasAttribute('data-static-pages') || location.hostname.endsWith('github.io')) {
      render({ status: 'unknown', note: 'Status is only available on a running NeoAgent server.' });
      return;
    }
    const controller = typeof AbortController === 'function' ? new AbortController() : null;
    const timeout = controller ? setTimeout(function () { controller.abort(); }, REQUEST_TIMEOUT_MS) : null;
    fetch('/api/public/status', {
      headers: { accept: 'application/json' },
      cache: 'no-store',
      signal: controller ? controller.signal : undefined,
    })
      .then(function (response) { if (!response.ok) throw new Error('Status unavailable'); return response.json(); })
      .then(render)
      .catch(function () { render({ status: 'unknown', note: 'This page could not reach the server. It tries again every minute.' }); })
      .finally(function () {
        if (timeout !== null) clearTimeout(timeout);
        clearTimeout(timer);
        timer = setTimeout(refresh, 60000);
      });
  }
  refresh();
}());
