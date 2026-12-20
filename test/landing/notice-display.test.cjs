const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const notice = fs.readFileSync(path.join(__dirname, '../../landing/js/cookie-notice.js'), 'utf8');
function loadNotice(scripts, acknowledgements = new Map()) {
  let section;
  const element = () => ({
    children: {}, events: {}, classList: { add() {} },
    setAttribute() {}, addEventListener(name, fn) { this.events[name] = fn; },
    querySelector(name) { return this.children[name] ||= element(); }
  });
  vm.runInNewContext(notice, {
    window: { localStorage: {
      getItem: key => acknowledgements.get(key),
      setItem: (key, value) => acknowledgements.set(key, value),
    } },
    document: {
      readyState: 'complete', getElementById() { return null; },
      querySelector(selector) {
        const path = /^script\[src="([^"]+)"\]$/.exec(selector);
        return path && scripts.includes(path[1]) ? {} : null;
      },
      createElement: element, head: { appendChild() {} }, body: { appendChild(el) { section = el; } },
      addEventListener() {}, removeEventListener() {},
    },
  });
  return section;
}
test('shows the statistics disclosure only when the server put its browser reporter on the page', () => {
  assert.doesNotMatch(loadNotice([]).innerHTML, /coarse usage statistics/);
  assert.match(loadNotice(['/_neolabs/telemetry.js']).innerHTML, /coarse usage statistics/);
});
test('an earlier storage-only dismissal does not hide the updated reporting notice', () => {
  const previous = new Map([['neolabs.storage-notice.v2.ack', '1']]);
  assert.equal(loadNotice([], previous), undefined);
  const active = loadNotice(['/_neolabs/telemetry.js'], previous);
  assert.ok(active);
  active.querySelector('.na-n-ok').events.click();
  assert.equal(loadNotice(['/_neolabs/telemetry.js'], previous), undefined);
});
