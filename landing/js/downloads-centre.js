/* NeoLabs Download Centre — live GitHub Releases browser
   Supports Stable / Beta / All versions, OS auto-detection,
   primary apps & executables, Docker, and collapsible advanced assets. */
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

  const API_URL = `https://api.github.com/repos/${REPO}/releases?per_page=100`;
  const RELEASES_URL = `https://github.com/${REPO}/releases`;

  const ICONS = {
    apple: '<svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="M16.365 1.43c0 1.14-.493 2.27-1.177 3.08-.744.9-1.99 1.57-2.987 1.57-.12 0-.23-.02-.3-.03-.01-.06-.04-.22-.04-.39 0-1.15.572-2.27 1.206-2.98.804-.94 2.142-1.64 3.248-1.68.03.13.05.28.05.43zm4.565 15.71c-.03.07-.463 1.58-1.518 3.12-.945 1.34-1.94 2.71-3.43 2.71-1.517 0-1.9-.88-3.63-.88-1.698 0-2.302.91-3.67.91-1.377 0-2.332-1.26-3.428-2.8-1.287-1.82-2.323-4.63-2.323-7.28 0-4.28 2.797-6.55 5.552-6.55 1.448 0 2.675.95 3.6.95.865 0 2.222-1.01 3.902-1.01.613 0 2.886.06 4.374 2.19-.13.09-2.383 1.37-2.383 4.19 0 3.26 2.854 4.42 2.955 4.45z"/></svg>',
    windows: '<svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="M3 5.55 10.35 4.5v7.1H3V5.55zm0 12.9 7.35 1.05v-7.05H3v6zm8.3 1.18L21 21v-8.55h-9.7v7.18zm0-15.26v7.23H21V3l-9.7 1.37z"/></svg>',
    linux: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="3" y="4" width="18" height="14" rx="2.5"/><path d="M7 9l3 3-3 3"/><path d="M12.5 15h4.5"/><path d="M8 21h8"/></svg>',
    android: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="6" y="3" width="12" height="18" rx="2.5"/><path d="M10 17.5h4"/><path d="M10.5 6.5h3"/></svg>',
    wearos: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="5.5"/><path d="M9.5 6.7 10.2 3h3.6l.7 3.7"/><path d="M14.5 17.3 13.8 21h-3.6l-.7-3.7"/><path d="M12 9.5V12l1.8 1.2"/></svg>',
    cli: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polyline points="4 17 10 11 4 5"/><line x1="12" y1="19" x2="20" y2="19"/></svg>',
    docker: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="3" y="10" width="4" height="3.5" rx="0.6"/><rect x="8" y="10" width="4" height="3.5" rx="0.6"/><rect x="13" y="10" width="4" height="3.5" rx="0.6"/><rect x="8" y="6" width="4" height="3.5" rx="0.6"/><path d="M2 14.5h18.5c.8 0 1.5.5 1.5 1.2 0 2.8-2.7 5.3-8.5 5.3-5.6 0-11.5-2.1-11.5-6.5z"/></svg>',
    download: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 3v12m0 0-4.5-4.5M12 15l4.5-4.5"/><path d="M4 17v2a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-2"/></svg>',
    calendar: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="3" y="5" width="18" height="16" rx="2"/><path d="M16 3v4M8 3v4M3 10h18"/></svg>',
    external: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M14 4h6v6"/><path d="M10 14 20 4"/><path d="M19 13v5a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V7a2 2 0 0 1 2-2h5"/></svg>',
    copy: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>',
    check: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polyline points="20 6 9 17 4 12"/></svg>',
    chevron: '<svg class="dl-adv-chevron" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polyline points="6 9 12 15 18 9"/></svg>',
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
    appsCount: document.getElementById('dl-apps-count'),
    cliGroup: document.getElementById('dl-cli-group'),
    cliTitle: document.getElementById('dl-cli-title'),
    cliGrid: document.getElementById('dl-cli-grid'),
    cliCount: document.getElementById('dl-cli-count'),
    dockerWrap: document.getElementById('dl-docker-wrap'),
    advanced: document.getElementById('dl-advanced'),
    advSummaryCount: document.getElementById('dl-adv-count'),
    advBody: document.getElementById('dl-adv-body'),
    historySearch: document.getElementById('dl-history-search'),
    historyList: document.getElementById('dl-version-list'),
    historyCount: document.getElementById('dl-history-count'),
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
    const full = new Intl.DateTimeFormat(undefined, {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
    }).format(date);
    const diffSec = Math.round((date.getTime() - Date.now()) / 1000);
    const abs = Math.abs(diffSec);
    let relative = '';
    if (typeof Intl.RelativeTimeFormat === 'function') {
      const rtf = new Intl.RelativeTimeFormat(undefined, { numeric: 'auto' });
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

  let detectedClient = { os: '', arch: '', distro: '', label: '' };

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

    if (/android/.test(combined)) {
      return { os: 'android', arch: 'any', distro: '', label: 'Android' };
    }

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
        label: arch === 'arm64' ? 'macOS · Apple Silicon' : 'macOS · Intel',
      };
    }

    if (/win/.test(combined)) {
      const isArm = /arm/.test(highEntropyArch) || /arm64|aarch64/.test(combined);
      return {
        os: 'windows',
        arch: isArm ? 'arm64' : 'x64',
        distro: '',
        label: isArm ? 'Windows · ARM64' : 'Windows · x64',
      };
    }

    if (/linux|x11/.test(combined)) {
      const isArm = /arm/.test(highEntropyArch) || /arm64|aarch64/.test(combined);
      let distro = '';
      if (/ubuntu|debian/.test(combined)) distro = 'deb';
      else if (/arch/.test(combined)) distro = 'arch';
      return {
        os: 'linux',
        arch: isArm ? 'arm64' : 'x64',
        distro,
        label: isArm ? 'Linux · ARM64' : 'Linux · x64',
      };
    }

    return { os: '', arch: '', distro: '', label: '' };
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
    if (client.os === 'linux' && client.distro) {
      const distroMatch = candidates.find((c) => {
        const name = (c.asset.name || '').toLowerCase();
        return client.distro === 'deb' ? name.endsWith('.deb') : name.includes('.pkg.tar.');
      });
      if (distroMatch) return distroMatch;
    }
    const exact = candidates.find((c) => c.arch === client.arch || c.arch === 'universal');
    return exact || candidates[0];
  }

  function renderCard(item, recommendedAssetName) {
    const icon = ICONS[item.icon] || ICONS.cli;
    const size = formatBytes(item.asset.size);
    const downloads = item.asset.download_count > 0 ? `<span>${item.asset.download_count.toLocaleString()} dl</span>` : '';
    const isRec = recommendedAssetName && item.asset.name === recommendedAssetName;
    return `
      <article class="dl-card${isRec ? ' is-recommended' : ''}">
        <div class="dl-card-top">
          <div class="dl-platform-icon">${icon}</div>
          <div class="dl-card-headings">
            <div class="dl-card-title-row">
              <h3 class="dl-card-title">${esc(item.title)}</h3>
              ${isRec ? '<span class="dl-pill dl-pill-beta">This device</span>' : ''}
            </div>
            <p class="dl-card-variant">${esc(item.variant)}</p>
            <p class="dl-card-file" title="${esc(item.asset.name)}">${esc(item.asset.name)}</p>
          </div>
        </div>
        <div class="dl-card-foot">
          <div class="dl-card-stats">
            <span>${esc(size)}</span>
            ${downloads}
          </div>
          <a class="dl-btn" href="${esc(item.asset.browser_download_url)}">
            ${ICONS.download}
            Download
          </a>
        </div>
      </article>
    `;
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
        <h2>No ${activeChannel === 'stable' ? 'stable' : 'matching'} releases yet</h2>
        <p>${activeChannel === 'stable' && hasBeta
          ? `${esc(APP_NAME)} is currently publishing builds on the Beta channel.`
          : 'No published releases with downloadable files were found for this filter.'}</p>
        ${activeChannel === 'stable' && hasBeta
          ? `<button type="button" class="dl-btn" id="dl-switch-beta">Switch to Beta releases</button>`
          : `<a class="dl-btn" href="${esc(RELEASES_URL)}">Open GitHub Releases</a>`}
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
      <div class="dl-release-meta">
        <div class="dl-release-title-row">
          <span class="dl-version-tag">${esc(release.tag_name)}</span>
          <span class="dl-pill ${beta ? 'dl-pill-beta' : 'dl-pill-stable'}">${beta ? 'Beta' : 'Stable'}</span>
          ${isLatestInChannel ? `<span class="dl-pill dl-pill-latest">Latest ${beta ? 'beta' : 'stable'}</span>` : ''}
        </div>
        <div class="dl-release-date-row">
          <span class="dl-release-date-item" title="${esc(dateInfo.iso)}">
            ${ICONS.calendar}
            Released <strong>${esc(dateInfo.full)}</strong>${dateInfo.relative ? ` (${esc(dateInfo.relative)})` : ''}
          </span>
          <span class="dl-dot-sep" aria-hidden="true">·</span>
          <span>${assets.length} ${assets.length === 1 ? 'file' : 'files'}</span>
        </div>
      </div>
      <div class="dl-release-actions">
        <button type="button" class="dl-action-link" id="dl-copy-link">
          ${ICONS.copy}
          <span>Copy link</span>
        </button>
        <a class="dl-action-link" href="${esc(release.html_url || `${RELEASES_URL}/tag/${encodeURIComponent(release.tag_name)}`)}" target="_blank" rel="noopener">
          Release notes
          ${ICONS.external}
        </a>
      </div>
    `;

    const copyLinkBtn = document.getElementById('dl-copy-link');
    if (copyLinkBtn && navigator.clipboard) {
      copyLinkBtn.addEventListener('click', () => {
        navigator.clipboard.writeText(window.location.href).then(() => {
          copyLinkBtn.innerHTML = `${ICONS.check}<span>Copied</span>`;
          setTimeout(() => {
            copyLinkBtn.innerHTML = `${ICONS.copy}<span>Copy link</span>`;
          }, 1800);
        }).catch(() => {});
      });
    }

    const classified = assets.map(classifyAsset);
    const apps = classified.filter((c) => c.section === 'app').sort((a, b) => a.order - b.order);
    const clis = classified.filter((c) => c.section === 'cli').sort((a, b) => a.order - b.order);
    const advanced = classified.filter((c) => c.section === 'advanced').sort((a, b) => {
      if (a.category !== b.category) return a.category.localeCompare(b.category);
      return a.asset.name.localeCompare(b.asset.name);
    });

    // Recommended banner (auto-detected device)
    const client = detectedClient;
    const rec = findRecommended(apps, client) || findRecommended(clis, client);
    const recAssetName = rec ? rec.asset.name : '';
    if (rec) {
      els.recommended.classList.remove('dl-hidden');
      els.recommended.innerHTML = `
        <div class="dl-rec-info">
          <div class="dl-rec-icon">${ICONS[rec.icon] || ICONS.download}</div>
          <div>
            <div class="dl-rec-kicker">Recommended for your device${client.label ? ` · ${esc(client.label)}` : ''}</div>
            <h2 class="dl-rec-title">${esc(APP_NAME)} for ${esc(rec.title)} — ${esc(rec.variant)}</h2>
            <p class="dl-rec-sub">${esc(rec.asset.name)} · ${esc(formatBytes(rec.asset.size))}</p>
          </div>
        </div>
        <a class="dl-rec-cta" href="${esc(rec.asset.browser_download_url)}">
          ${ICONS.download}
          Download ${esc(release.tag_name)}
        </a>
      `;
    } else {
      els.recommended.classList.add('dl-hidden');
    }

    // Apps & Installers
    if (apps.length) {
      els.appsGroup.classList.remove('dl-hidden');
      els.appsCount.textContent = `${apps.length} ${apps.length === 1 ? 'package' : 'packages'}`;
      els.appsGrid.innerHTML = apps.map((item) => renderCard(item, recAssetName)).join('');
    } else {
      els.appsGroup.classList.add('dl-hidden');
    }

    // CLI & Server Executables + Docker
    if (clis.length || DOCKER_IMAGE) {
      els.cliGroup.classList.remove('dl-hidden');
      els.cliTitle.textContent = apps.length ? 'CLI & Server Executables' : 'Executables & Server';
      els.cliCount.textContent = clis.length
        ? `${clis.length} ${clis.length === 1 ? 'executable' : 'executables'}`
        : 'Container image';
      els.cliGrid.innerHTML = clis.map((item) => renderCard(item, recAssetName)).join('');
      els.cliGrid.classList.toggle('dl-hidden', clis.length === 0);

      if (DOCKER_IMAGE) {
        const dockerTag = (release.tag_name || '').replace(/^v/, '');
        const cmd = `docker pull ${DOCKER_IMAGE}:${dockerTag}`;
        els.dockerWrap.classList.remove('dl-hidden');
        els.dockerWrap.innerHTML = `
          <div class="dl-docker-card">
            <div class="dl-docker-left">
              <div class="dl-platform-icon">${ICONS.docker}</div>
              <div style="min-width:0;flex:1">
                <h3 class="dl-card-title" style="margin-bottom:6px">Docker Container</h3>
                <div class="dl-docker-cmd"><code>${esc(cmd)}</code></div>
              </div>
            </div>
            <div class="dl-docker-actions">
              <button type="button" class="dl-btn dl-btn-subtle" id="dl-copy-docker">
                ${ICONS.copy}
                <span>Copy</span>
              </button>
              ${DOCKER_PKG_URL ? `<a class="dl-action-link" href="${esc(DOCKER_PKG_URL)}" target="_blank" rel="noopener">GHCR ${ICONS.external}</a>` : ''}
            </div>
          </div>
        `;
        const copyDocker = document.getElementById('dl-copy-docker');
        if (copyDocker && navigator.clipboard) {
          copyDocker.addEventListener('click', () => {
            navigator.clipboard.writeText(cmd).then(() => {
              copyDocker.innerHTML = `${ICONS.check}<span>Copied</span>`;
              setTimeout(() => {
                copyDocker.innerHTML = `${ICONS.copy}<span>Copy</span>`;
              }, 1800);
            }).catch(() => {});
          });
        }
      } else {
        els.dockerWrap.classList.add('dl-hidden');
      }
    } else {
      els.cliGroup.classList.add('dl-hidden');
    }

    // Advanced & Other Files
    if (advanced.length) {
      els.advanced.classList.remove('dl-hidden');
      els.advSummaryCount.textContent = `${advanced.length} ${advanced.length === 1 ? 'file' : 'files'}`;
      els.advBody.innerHTML = advanced.map((item) => `
        <div class="dl-adv-row">
          <span class="dl-adv-cat">${esc(item.category)}</span>
          <span class="dl-adv-name" title="${esc(item.asset.name)}">${esc(item.asset.name)}</span>
          <span class="dl-adv-size">${esc(formatBytes(item.asset.size))}</span>
          <a class="dl-btn dl-btn-subtle" href="${esc(item.asset.browser_download_url)}">
            ${ICONS.download}
            Download
          </a>
        </div>
      `).join('');
    } else {
      els.advanced.classList.add('dl-hidden');
    }
  }

  function renderVersionSelect() {
    const list = filteredReleases(activeChannel);
    els.versionSelect.innerHTML = list.length
      ? list.map((r) => {
          const d = formatDate(r.published_at || r.created_at);
          return `<option value="${esc(r.tag_name)}" ${r.tag_name === selectedTag ? 'selected' : ''}>${esc(r.tag_name)} · ${esc(d.full)}</option>`;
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

    els.historyCount.textContent = `${list.length} ${list.length === 1 ? 'release' : 'releases'}`;
    const visible = list.slice(0, historyLimit);

    if (!visible.length) {
      els.historyList.innerHTML = '<div style="padding:24px;text-align:center;color:var(--ink-3);font-size:14px">No releases match your filter.</div>';
      els.showMoreBtn.classList.add('dl-hidden');
      return;
    }

    els.historyList.innerHTML = visible.map((r) => {
      const beta = isBetaRelease(r);
      const isLatest = (!beta && r.tag_name === latestStable) || (beta && r.tag_name === latestBeta);
      const d = formatDate(r.published_at || r.created_at);
      const count = Array.isArray(r.assets) ? r.assets.length : 0;
      const active = r.tag_name === selectedTag;
      return `
        <button type="button" class="dl-version-row ${active ? 'is-active' : ''}" data-select-tag="${esc(r.tag_name)}">
          <span class="dl-version-row-left">
            <span class="dl-version-row-tag">${esc(r.tag_name)}</span>
            <span class="dl-pill ${beta ? 'dl-pill-beta' : 'dl-pill-stable'}">${beta ? 'Beta' : 'Stable'}</span>
            ${isLatest ? '<span class="dl-pill dl-pill-latest">Latest</span>' : ''}
          </span>
          <span class="dl-version-row-right">
            <span class="dl-version-row-assets">${count} files</span>
            <span class="dl-version-row-date" title="${esc(d.iso)}">${esc(d.full)}</span>
          </span>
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
      els.showMoreBtn.textContent = `Show more (${list.length - historyLimit} remaining)`;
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

  // Boot: auto-detect device and fetch releases from GitHub API in parallel
  Promise.all([
    detectClientPlatform().catch(() => ({ os: '', arch: '', distro: '', label: '' })),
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
        .filter((r) => !r.draft && (r.published_at || (r.assets && r.assets.length > 0)))
        .sort((a, b) => new Date(b.published_at || b.created_at || 0) - new Date(a.published_at || a.created_at || 0));

      els.loading.classList.add('dl-hidden');
      els.content.classList.remove('dl-hidden');

      const params = new URLSearchParams(window.location.search);
      const requestedTag = params.get('tag') || (window.location.hash ? decodeURIComponent(window.location.hash.slice(1)) : '');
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
