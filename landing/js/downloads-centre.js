/* Download page: lists the published releases, stable or beta, and puts the
   file for the visitor's computer first. */
(() => {
  'use strict';

  const configEl = document.getElementById('downloads-config');
  if (!configEl) return;

  let config;
  try {
    config = JSON.parse(configEl.textContent);
  } catch {
    return;
  }

  const REPO = config.repo;
  const APP_NAME = config.name || 'NeoLabs';
  const DOCKER_IMAGE = config.dockerImage || '';
  const DOCKER_PKG_URL = config.dockerPackageUrl || '';
  const RULES = (config.rules || []).map((r) => ({
    ...r,
    regex: new RegExp(r.pattern, r.flags || ''),
  }));

  // A server lists the releases itself. GitHub Pages has no server, so there the browser asks GitHub.
  const API_URL =
    document.documentElement.hasAttribute('data-static-pages') || location.hostname.endsWith('github.io')
      ? `https://api.github.com/repos/${REPO}/releases?per_page=100`
      : '/api/public/releases';
  const RELEASES_URL = `https://github.com/${REPO}/releases`;

  const ICONS = {
    apple: '<svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="M16.365 1.43c0 1.14-.493 2.27-1.177 3.08-.744.9-1.99 1.57-2.987 1.57-.12 0-.23-.02-.3-.03-.01-.06-.04-.22-.04-.39 0-1.15.572-2.27 1.206-2.98.804-.94 2.142-1.64 3.248-1.68.03.13.05.28.05.43zm4.565 15.71c-.03.07-.463 1.58-1.518 3.12-.945 1.34-1.94 2.71-3.43 2.71-1.517 0-1.9-.88-3.63-.88-1.698 0-2.302.91-3.67.91-1.377 0-2.332-1.26-3.428-2.8-1.287-1.82-2.323-4.63-2.323-7.28 0-4.28 2.797-6.55 5.552-6.55 1.448 0 2.675.95 3.6.95.865 0 2.222-1.01 3.902-1.01.613 0 2.886.06 4.374 2.19-.13.09-2.383 1.37-2.383 4.19 0 3.26 2.854 4.42 2.955 4.45z"/></svg>',
    windows: '<svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="M3 5.55 10.35 4.5v7.1H3V5.55zm0 12.9 7.35 1.05v-7.05H3v6zm8.3 1.18L21 21v-8.55h-9.7v7.18zm0-15.26v7.23H21V3l-9.7 1.37z"/></svg>',
    linux: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="3" y="4" width="18" height="14" rx="2.5"/><path d="M7 9l3 3-3 3"/><path d="M12.5 15h4.5"/><path d="M8 21h8"/></svg>',
    android: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="6" y="3" width="12" height="18" rx="2.5"/><path d="M10 17.5h4"/><path d="M10.5 6.5h3"/></svg>',
    cli: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polyline points="4 17 10 11 4 5"/><line x1="12" y1="19" x2="20" y2="19"/></svg>',
    docker: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="3" y="10" width="4" height="3.5" rx="0.6"/><rect x="8" y="10" width="4" height="3.5" rx="0.6"/><rect x="13" y="10" width="4" height="3.5" rx="0.6"/><rect x="8" y="6" width="4" height="3.5" rx="0.6"/><path d="M2 14.5h18.5c.8 0 1.5.5 1.5 1.2 0 2.8-2.7 5.3-8.5 5.3-5.6 0-11.5-2.1-11.5-6.5z"/></svg>',
    download: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 3v12m0 0-4.5-4.5M12 15l4.5-4.5"/><path d="M4 17v2a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-2"/></svg>',
    copy: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>',
    check: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polyline points="20 6 9 17 4 12"/></svg>',
  };

  const els = {
    loading: document.getElementById('dl-loading'),
    error: document.getElementById('dl-error'),
    content: document.getElementById('dl-content'),
    controls: document.getElementById('dl-controls'),
    channelBtns: Array.from(document.querySelectorAll('[data-channel]')),
    versionSelect: document.getElementById('dl-version-select'),
    releaseBar: document.getElementById('dl-release-bar'),
    recommended: document.getElementById('dl-recommended'),
    appsGroup: document.getElementById('dl-apps-group'),
    appsGrid: document.getElementById('dl-apps-grid'),
    cliGroup: document.getElementById('dl-cli-group'),
    cliGrid: document.getElementById('dl-cli-grid'),
    dockerWrap: document.getElementById('dl-docker-wrap'),
    advanced: document.getElementById('dl-advanced'),
    advSummaryCount: document.getElementById('dl-adv-count'),
    advBody: document.getElementById('dl-adv-body'),
    historySearch: document.getElementById('dl-history-search'),
    historyList: document.getElementById('dl-version-list'),
    showMoreBtn: document.getElementById('dl-show-more'),
    emptyNotice: document.getElementById('dl-empty-notice'),
  };

  let allReleases = [];
  let activeChannel = 'stable';
  let selectedTag = '';
  let searchQuery = '';
  let historyLimit = 12;

  function esc(str) {
    return String(str)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;');
  }

  function safeHref(raw, fallback = RELEASES_URL) {
    try {
      const parsed = new URL(String(raw || ''));
      if (parsed.protocol === 'https:') return esc(parsed.href);
    } catch (_) {}
    return esc(fallback);
  }

  function formatBytes(bytes) {
    if (!bytes || bytes <= 0) return '—';
    const units = ['B', 'KB', 'MB', 'GB'];
    let i = 0;
    let val = bytes;
    while (val >= 1024 && i < units.length - 1) {
      val /= 1024;
      i++;
    }
    return `${val.toFixed(val >= 100 || i === 0 ? 0 : 1)} ${units[i]}`;
  }

  function formatDate(iso) {
    if (!iso) return { full: 'Date unavailable', relative: '', iso: '' };
    const date = new Date(iso);
    if (Number.isNaN(date.getTime())) return { full: 'Date unavailable', relative: '', iso: '' };
    const full = new Intl.DateTimeFormat('en-GB', {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
    }).format(date);
    const diffSec = Math.round((date.getTime() - Date.now()) / 1000);
    const abs = Math.abs(diffSec);
    let relative = '';
    if (typeof Intl.RelativeTimeFormat === 'function') {
      const rtf = new Intl.RelativeTimeFormat('en-GB', { numeric: 'auto' });
      if (abs < 3600) relative = rtf.format(Math.round(diffSec / 60), 'minute');
      else if (abs < 86400) relative = rtf.format(Math.round(diffSec / 3600), 'hour');
      else if (abs < 2592000) relative = rtf.format(Math.round(diffSec / 86400), 'day');
      else if (abs < 31536000) relative = rtf.format(Math.round(diffSec / 2592000), 'month');
      else relative = rtf.format(Math.round(diffSec / 31536000), 'year');
    }
    return { full, relative, iso: date.toISOString() };
  }

  function isBetaRelease(rel) {
    return Boolean(rel.prerelease) || /-(beta|alpha|rc)\b/i.test(rel.tag_name || '');
  }

  let detectedClient = { os: '', arch: '', distro: '' };

  async function detectClientPlatform() {
    const ua = navigator.userAgent || '';
    const plat = (navigator.userAgentData && navigator.userAgentData.platform) || navigator.platform || '';
    const combined = `${ua} ${plat}`.toLowerCase();

    let highEntropyArch = '';
    if (navigator.userAgentData && typeof navigator.userAgentData.getHighEntropyValues === 'function') {
      try {
        const hints = await navigator.userAgentData.getHighEntropyValues(['architecture', 'bitness', 'platform']);
        if (hints.architecture) highEntropyArch = String(hints.architecture).toLowerCase();
      } catch { /* ignore denied hints */ }
    }

    if (/android/.test(combined)) return { os: 'android', arch: 'any', distro: '' };
    // There is no app for iPhones and iPads, which also say "Mac OS X".
    if (/iphone|ipad/.test(combined)) return { os: '', arch: '', distro: '' };

    if (/mac|darwin/.test(combined)) {
      let arch = 'arm64';
      if (highEntropyArch) {
        arch = /arm/.test(highEntropyArch) ? 'arm64' : 'x64';
      } else {
        // Safari/Firefox report MacIntel even on Apple Silicon; probe WebGL renderer when available.
        try {
          const canvas = document.createElement('canvas');
          const gl = canvas.getContext('webgl') || canvas.getContext('experimental-webgl');
          if (gl) {
            const dbg = gl.getExtension('WEBGL_debug_renderer_info');
            const renderer = dbg ? String(gl.getParameter(dbg.UNMASKED_RENDERER_WEBGL) || '') : '';
            if (/intel|amd|radeon|nvidia/i.test(renderer) && !/apple/i.test(renderer)) {
              arch = 'x64';
            }
          }
        } catch { /* keep arm64 default */ }
      }
      return {
        os: 'macos',
        arch,
        distro: '',
      };
    }

    if (/win/.test(combined)) {
      const isArm = /arm/.test(highEntropyArch) || /arm64|aarch64/.test(combined);
      return {
        os: 'windows',
        arch: isArm ? 'arm64' : 'x64',
        distro: '',
      };
    }

    if (/linux|x11/.test(combined)) {
      const isArm = /arm/.test(highEntropyArch) || /arm64|aarch64/.test(combined);
      return {
        os: 'linux',
        arch: isArm ? 'arm64' : 'x64',
        distro: /ubuntu|debian/.test(combined) ? 'deb' : /\barch\b/.test(combined) ? 'arch' : '',
      };
    }

    return { os: '', arch: '', distro: '' };
  }

  function classifyAsset(asset) {
    const name = asset.name || '';
    for (const rule of RULES) {
      if (rule.regex.test(name)) {
        return {
          asset,
          section: rule.section || 'app',
          platform: rule.platform || 'other',
          arch: rule.arch || 'any',
          title: rule.title,
          variant: rule.variant || '',
          icon: rule.icon || 'cli',
          order: rule.order ?? 99,
          category: rule.category || '',
        };
      }
    }
    let category = 'Other';
    if (/runtime-manifest|release-manifest|\.sig$|metadata.*\.json$/i.test(name)) category = 'Manifest / Signature';
    else if (/computer-runtime-.*\.zip$/i.test(name)) category = 'Computer Runtime (QEMU)';
    else if (/runtime-.*\.zip$/i.test(name)) category = 'Runtime Bundle';
    else if (/-web-.*\.(tar\.gz|tgz|zip)$/i.test(name)) category = 'Web Bundle';
    else if (/sha256|checksum/i.test(name)) category = 'Checksum';
    else if (/firmware|bootloader|partition-table|\.bin$/i.test(name)) category = 'Firmware';
    return {
      asset,
      section: 'advanced',
      platform: 'other',
      arch: 'any',
      title: name,
      variant: category,
      icon: 'cli',
      order: 999,
      category,
    };
  }

  function filteredReleases(channel) {
    if (channel === 'stable') return allReleases.filter((r) => !isBetaRelease(r));
    if (channel === 'beta') return allReleases.filter((r) => isBetaRelease(r));
    return allReleases;
  }

  function updateUrl(tag) {
    if (!window.history || !window.history.replaceState) return;
    const url = new URL(window.location.href);
    if (tag) url.searchParams.set('tag', tag);
    else url.searchParams.delete('tag');
    window.history.replaceState(null, '', url.toString());
  }

  function findRecommended(items, client) {
    if (!client.os) return null;
    const candidates = items.filter((item) => item.platform === client.os);
    if (!candidates.length) return null;
    if (client.distro) {
      const distroMatch = candidates.find((c) => (client.distro === 'deb' ? c.asset.name.endsWith('.deb') : c.asset.name.includes('.pkg.tar.')));
      if (distroMatch && distroMatch.arch === client.arch) return distroMatch;
    }
    return candidates.find((c) => c.arch === client.arch || c.arch === 'any') || null;
  }

  function renderFile(item, isRec) {
    return `
      <article class="dl-row${isRec ? ' is-rec' : ''}">
        <span class="dl-icon">${ICONS[item.icon] || ICONS.cli}</span>
        <div class="dl-what">
          <h3>${esc(item.title)} <span>${esc(item.variant)}</span></h3>
          <p>${esc(item.asset.name)}</p>
        </div>
        <span class="dl-size">${esc(formatBytes(item.asset.size))}</span>
        <a class="dl-get" href="${safeHref(item.asset.browser_download_url)}" aria-label="Download ${esc(item.asset.name)}">${ICONS.download}<span>Download</span></a>
      </article>
    `;
  }

  // Copies text and says so on the button for a moment.
  function wireCopy(id, text, label) {
    const btn = document.getElementById(id);
    if (!btn) return;
    if (!navigator.clipboard) { btn.remove(); return; }
    btn.addEventListener('click', () => {
      navigator.clipboard.writeText(text()).then(() => {
        btn.innerHTML = `${ICONS.check}<span>Copied</span>`;
        setTimeout(() => { btn.innerHTML = `${ICONS.copy}<span>${label}</span>`; }, 1800);
      }).catch(() => {});
    });
  }

  function renderRelease(release) {
    if (!release) {
      els.releaseBar.innerHTML = '';
      els.recommended.classList.add('dl-hidden');
      els.appsGroup.classList.add('dl-hidden');
      els.cliGroup.classList.add('dl-hidden');
      els.advanced.classList.add('dl-hidden');
      els.emptyNotice.classList.remove('dl-hidden');
      const hasBeta = filteredReleases('beta').length > 0;
      els.emptyNotice.innerHTML = `
        <h2>No ${activeChannel === 'stable' ? 'stable' : 'matching'} version yet</h2>
        <p>${activeChannel === 'stable' && hasBeta
          ? `${esc(APP_NAME)} is in beta. You can download the beta versions.`
          : 'There is nothing to download here.'}</p>
        ${activeChannel === 'stable' && hasBeta
          ? `<button type="button" class="btn btn-p" id="dl-switch-beta">Show beta versions</button>`
          : `<a class="btn btn-p" href="${safeHref(RELEASES_URL)}">Open GitHub releases</a>`}
      `;
      const sw = document.getElementById('dl-switch-beta');
      if (sw) sw.addEventListener('click', () => setChannel('beta'));
      return;
    }

    els.emptyNotice.classList.add('dl-hidden');

    const beta = isBetaRelease(release);
    const channelList = filteredReleases(beta ? 'beta' : 'stable');
    const isLatestInChannel = channelList.length > 0 && channelList[0].tag_name === release.tag_name;
    const dateInfo = formatDate(release.published_at || release.created_at);
    const assets = Array.isArray(release.assets) ? release.assets : [];

    els.releaseBar.innerHTML = `
      <div>
        <h2>${esc(release.tag_name)}</h2>
        <p>${isLatestInChannel ? `The newest ${beta ? 'beta' : 'stable'} version, released` : `${beta ? 'Beta' : 'Stable'} version, released`}
          <time datetime="${esc(dateInfo.iso)}">${esc(dateInfo.full)}</time>${dateInfo.relative ? ` (${esc(dateInfo.relative)})` : ''}</p>
      </div>
      <div class="dl-links">
        <button type="button" class="dl-get" id="dl-copy-link">${ICONS.copy}<span>Copy link</span></button>
        <a class="dl-get" href="${safeHref(release.html_url || `${RELEASES_URL}/tag/${encodeURIComponent(release.tag_name)}`)}">Release notes</a>
      </div>
    `;
    wireCopy('dl-copy-link', () => window.location.href, 'Copy link');

    const classified = assets.map(classifyAsset);
    const apps = classified.filter((c) => c.section === 'app').sort((a, b) => a.order - b.order);
    const clis = classified.filter((c) => c.section === 'cli').sort((a, b) => a.order - b.order);
    const advanced = classified.filter((c) => c.section === 'advanced').sort((a, b) => {
      if (a.category !== b.category) return a.category.localeCompare(b.category);
      return a.asset.name.localeCompare(b.asset.name);
    });

    // The file for this device
    const client = detectedClient;
    const rec = findRecommended(apps, client) || findRecommended(clis, client);
    els.recommended.classList.toggle('dl-hidden', !rec);
    if (rec) {
      els.recommended.innerHTML = `
        <span class="dl-icon">${ICONS[rec.icon] || ICONS.cli}</span>
        <div class="dl-what">
          <h2>${esc(rec.title)} <span class="dim">${esc(rec.variant)}</span></h2>
          <p>Looks like the right one for this device. ${esc(formatBytes(rec.asset.size))}, ${esc(release.tag_name)}.</p>
        </div>
        <a class="btn btn-p" href="${safeHref(rec.asset.browser_download_url)}">${ICONS.download} Download</a>
      `;
    }

    els.appsGroup.classList.toggle('dl-hidden', !apps.length);
    els.appsGrid.innerHTML = apps.map((item) => renderFile(item, item === rec)).join('');

    // Executables and the Docker image
    els.cliGroup.classList.toggle('dl-hidden', !clis.length && !DOCKER_IMAGE);
    els.cliGrid.innerHTML = clis.map((item) => renderFile(item, item === rec)).join('');
    if (DOCKER_IMAGE) {
      const cmd = `docker pull ${DOCKER_IMAGE}:${(release.tag_name || '').replace(/^v/, '')}`;
      els.dockerWrap.classList.remove('dl-hidden');
      els.dockerWrap.innerHTML = `
        <article class="dl-row">
          <span class="dl-icon">${ICONS.docker}</span>
          <div class="dl-what">
            <h3>Docker ${DOCKER_PKG_URL ? `<a href="${safeHref(DOCKER_PKG_URL)}">All images</a>` : ''}</h3>
            <p>${esc(cmd)}</p>
          </div>
          <button type="button" class="dl-get" id="dl-copy-docker">${ICONS.copy}<span>Copy</span></button>
        </article>
      `;
      wireCopy('dl-copy-docker', () => cmd, 'Copy');
    }

    els.advanced.classList.toggle('dl-hidden', !advanced.length);
    els.advSummaryCount.textContent = String(advanced.length);
    els.advBody.innerHTML = advanced.map((item) => `
      <div class="dl-row">
        <div class="dl-what"><h3><span>${esc(item.category)}</span></h3><p>${esc(item.asset.name)}</p></div>
        <span class="dl-size">${esc(formatBytes(item.asset.size))}</span>
        <a class="dl-get" href="${safeHref(item.asset.browser_download_url)}" aria-label="Download ${esc(item.asset.name)}">${ICONS.download}<span>Download</span></a>
      </div>
    `).join('');
  }

  function renderVersionSelect() {
    const list = filteredReleases(activeChannel);
    els.versionSelect.innerHTML = list.length
      ? list.map((r) => {
          const d = formatDate(r.published_at || r.created_at);
          return `<option value="${esc(r.tag_name)}" ${r.tag_name === selectedTag ? 'selected' : ''}>${esc(r.tag_name)}, ${esc(d.full)}</option>`;
        }).join('')
      : '<option value="">No releases</option>';
    els.versionSelect.disabled = list.length === 0;
  }

  function renderHistory() {
    const q = searchQuery.trim().toLowerCase();
    const list = filteredReleases(activeChannel).filter((r) => {
      if (!q) return true;
      return (r.tag_name || '').toLowerCase().includes(q) || (r.name || '').toLowerCase().includes(q);
    });

    const latestStable = filteredReleases('stable')[0]?.tag_name;
    const latestBeta = filteredReleases('beta')[0]?.tag_name;

    const visible = list.slice(0, historyLimit);

    if (!visible.length) {
      els.historyList.innerHTML = '<p class="dl-none">No version matches.</p>';
      els.showMoreBtn.classList.add('dl-hidden');
      return;
    }

    els.historyList.innerHTML = visible.map((r) => {
      const beta = isBetaRelease(r);
      const isLatest = (!beta && r.tag_name === latestStable) || (beta && r.tag_name === latestBeta);
      const d = formatDate(r.published_at || r.created_at);
      const active = r.tag_name === selectedTag;
      return `
        <button type="button" class="dl-version${active ? ' is-active' : ''}" data-select-tag="${esc(r.tag_name)}">
          <b>${esc(r.tag_name)}</b>
          <span>${isLatest ? 'Newest ' : ''}${beta ? 'Beta' : 'Stable'}</span>
          <time datetime="${esc(d.iso)}">${esc(d.full)}</time>
        </button>
      `;
    }).join('');

    els.historyList.querySelectorAll('[data-select-tag]').forEach((btn) => {
      btn.addEventListener('click', () => {
        selectRelease(btn.dataset.selectTag, true);
      });
    });

    if (list.length > historyLimit) {
      els.showMoreBtn.classList.remove('dl-hidden');
      els.showMoreBtn.textContent = `Show more (${list.length - historyLimit})`;
    } else {
      els.showMoreBtn.classList.add('dl-hidden');
    }
  }

  function updateChannelButtons() {
    const counts = {
      stable: filteredReleases('stable').length,
      beta: filteredReleases('beta').length,
      all: allReleases.length,
    };
    els.channelBtns.forEach((btn) => {
      const ch = btn.dataset.channel;
      btn.setAttribute('aria-pressed', ch === activeChannel ? 'true' : 'false');
      const countEl = btn.querySelector('.dl-channel-count');
      if (countEl) countEl.textContent = String(counts[ch] ?? 0);
    });
  }

  function selectRelease(tag, scrollTop) {
    const rel = allReleases.find((r) => r.tag_name === tag) || null;
    selectedTag = rel ? rel.tag_name : '';
    updateUrl(selectedTag);
    renderVersionSelect();
    renderRelease(rel);
    renderHistory();
    if (scrollTop) {
      els.controls.scrollIntoView({ behavior: 'smooth', block: 'start' });
    }
  }

  function setChannel(channel, preferredTag) {
    activeChannel = channel;
    historyLimit = 12;
    updateChannelButtons();
    const list = filteredReleases(activeChannel);
    const chosen = (preferredTag && list.find((r) => r.tag_name === preferredTag)) || list[0] || null;
    selectedTag = chosen ? chosen.tag_name : '';
    updateUrl(selectedTag);
    renderVersionSelect();
    renderRelease(chosen);
    renderHistory();
  }

  // Event listeners
  els.channelBtns.forEach((btn) => {
    btn.addEventListener('click', () => setChannel(btn.dataset.channel));
  });

  els.versionSelect.addEventListener('change', () => {
    if (els.versionSelect.value) selectRelease(els.versionSelect.value, false);
  });

  els.historySearch.addEventListener('input', () => {
    searchQuery = els.historySearch.value;
    historyLimit = 12;
    renderHistory();
  });

  els.showMoreBtn.addEventListener('click', () => {
    historyLimit += 20;
    renderHistory();
  });

  // Boot: auto-detect device and load the releases in parallel
  Promise.all([
    detectClientPlatform().catch(() => ({ os: '', arch: '', distro: '' })),
    fetch(API_URL, { headers: { Accept: 'application/vnd.github+json' } }).then((res) => {
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      return res.json();
    }),
  ])
    .then(([client, data]) => {
      detectedClient = client;
      if (!Array.isArray(data)) throw new Error('Unexpected response');
      // Exclude drafts; keep releases with a published timestamp sorted newest-first.
      allReleases = data
        .filter((r) => !r.draft && /^v?\d/.test(r.tag_name || '') && (r.published_at || (r.assets && r.assets.length > 0)))
        .sort((a, b) => new Date(b.published_at || b.created_at || 0) - new Date(a.published_at || a.created_at || 0));

      els.loading.classList.add('dl-hidden');
      els.content.classList.remove('dl-hidden');

      const params = new URLSearchParams(window.location.search);
      let hashTag = '';
      if (window.location.hash) {
        try {
          hashTag = decodeURIComponent(window.location.hash.slice(1));
        } catch (_) {}
      }
      const requestedTag = params.get('tag') || hashTag;
      const requestedChannel = (params.get('channel') || '').toLowerCase();

      if (requestedTag) {
        const match = allReleases.find((r) => r.tag_name === requestedTag);
        if (match) {
          setChannel(isBetaRelease(match) ? 'beta' : 'stable', match.tag_name);
          return;
        }
      }

      if (requestedChannel === 'stable' || requestedChannel === 'beta' || requestedChannel === 'all') {
        setChannel(requestedChannel);
        return;
      }

      // Default to Stable if at least one stable release exists, otherwise Beta.
      const defaultChannel = filteredReleases('stable').length > 0 ? 'stable' : 'beta';
      setChannel(defaultChannel);
    })
    .catch(() => {
      els.loading.classList.add('dl-hidden');
      els.error.classList.remove('dl-hidden');
    });
})();
