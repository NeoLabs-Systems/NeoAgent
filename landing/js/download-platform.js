/* The download catalogue is always shown; only advertise a verified match. */
(() => {
  'use strict';

  function detect(device, hints = {}) {
    const ua = (device.userAgent || '').toLowerCase();
    const platform = (device.userAgentData?.platform || device.platform || '').toLowerCase();
    const signals = ua + ' ' + platform;
    const unknown = { os: '', arch: '', distro: '', label: '' };
    // iPadOS desktop mode exposes MacIntel; it cannot install a Mac app.
    if (/iphone|ipad|ipod/.test(signals) || (platform === 'macintel' && device.maxTouchPoints > 1)) return unknown;
    if (/android/.test(signals)) return { ...unknown, os: 'android', arch: 'any', label: 'Android' };
    const os = /mac|darwin/.test(signals) ? 'macos'
      : /windows|win32|win64/.test(signals) ? 'windows'
      : /linux|x11/.test(signals) ? 'linux' : '';
    if (!os) return unknown;
    const label = { macos: 'macOS', windows: 'Windows', linux: 'Linux' }[os];
    // UA-reduction freezes Mac CPU tokens; MacIntel is also returned on ARM.
    let arch = '';
    if (hints.architecture) {
      if (hints.bitness === '64' || /64$/.test(hints.architecture)) {
        if (/^(arm|arm64|aarch64)$/.test(hints.architecture)) arch = 'arm64';
        if (/^(x86|x86_64|x64|amd64)$/.test(hints.architecture)) arch = 'x64';
      }
    } else if (os !== 'macos') {
      if (/\b(arm64|aarch64)\b/.test(signals)) arch = 'arm64';
      else if (/\b(x86_64|amd64|x64|win64|wow64)\b/.test(signals)) arch = 'x64';
    }
    const distro = os === 'linux' && /debian|ubuntu/.test(signals) ? 'deb'
      : os === 'linux' && /\barch(?: linux)?\b/.test(signals) ? 'arch' : '';
    return { os, arch, distro, label: arch ? label + ' · ' + arch : label };
  }

  function recommend(items, client) {
    if (!client.os) return null;
    const matches = items.filter(item => item.platform === client.os &&
      (item.arch === 'any' || item.arch === 'universal' || (client.arch && item.arch === client.arch)));
    const packageMatch = client.distro && matches.find(item =>
      client.distro === 'deb' ? /\.deb$/i.test(item.asset.name) : /\.pkg\.tar\./i.test(item.asset.name));
    return packageMatch || matches.find(item => item.arch === client.arch) || matches[0] || null;
  }

  window.NeoAgentDownloadPlatform = Object.freeze({ detect, recommend });
})();
