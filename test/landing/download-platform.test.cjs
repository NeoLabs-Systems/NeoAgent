const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const dir = path.join(__dirname, '../../landing');
const window = {};
vm.runInNewContext(fs.readFileSync(path.join(dir, 'js/download-platform.js'), 'utf8'), {window});
const { detect, recommend } = window.NeoAgentDownloadPlatform;
const rules = JSON.parse(fs.readFileSync(path.join(dir, 'downloads.html'), 'utf8')
  .match(/<script id="downloads-config" type="application\/json">([\s\S]+?)<\/script>/)[1]).rules;
function asset(name) {
  const rule = rules.find(r => new RegExp(r.pattern).test(name));
  assert.ok(rule, name + ' must be in the actual download catalogue');
  return {...rule, asset: {name}};
}
test('Ubuntu ARM is not offered an amd64 desktop Debian package', () => {
  const deb = asset('neoagent-linux-amd64-3.11.0.deb');
  const arm = asset('neoagent-cli-linux-arm64');
  const client = detect({userAgent:'Mozilla Linux aarch64 Ubuntu'});
  assert.equal(recommend([deb], client), null);
  assert.equal(recommend([deb, arm], client), arm);
  assert.equal(recommend([arm, deb], detect({userAgent:'Ubuntu Linux x86_64'})), deb);
});
test('unknown Mac CPU means no automatic installer, not Apple Silicon', () => {
  const intel = asset('neoagent-macos-x64-3.11.0.dmg');
  const arm = asset('neoagent-macos-arm64-3.11.0.dmg');
  const mac = {platform:'MacIntel', userAgent:'Intel Mac OS X'};
  assert.equal(recommend([arm, intel], detect(mac)), null);
  assert.equal(recommend([arm, intel], detect(mac, {architecture:'x86', bitness:'64'})), intel);
  assert.equal(recommend([arm, intel], detect(mac, {architecture:'arm', bitness:'64'})), arm);
  assert.equal(recommend([arm, intel], detect({...mac, maxTouchPoints:5})), null);
});
test('unknown/32-bit CPU does not fall back, Android stays an Android download', () => {
  const win = asset('neoagent-windows-x64-setup-3.11.0.exe');
  assert.equal(recommend([win], detect({platform:'Win32'}, {architecture:'x86', bitness:'32'})), null);
  assert.equal(recommend([win], detect({platform:'Win32'})), null);
  const apk = asset('neoagent-android-3.11.0.apk');
  assert.equal(recommend([apk], detect({userAgent:'Mozilla Android Linux aarch64'})), apk);
});
