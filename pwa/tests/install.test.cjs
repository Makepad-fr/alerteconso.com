const { test } = require('node:test');
const assert = require('node:assert/strict');
const vm = require('node:vm');
const fs = require('node:fs');

test('back navigation restores a native prompt received after dismissal', () => {
  const listeners = {};
  const elements = {};
  for (const id of ['#pwa-install-help', '#pwa-install-button', '#pwa-install-dismiss']) {
    elements[id] = { hidden: true, addEventListener(name, callback) { this[name] = callback; } };
  }
  const panel = { hidden: false, setAttribute() {}, querySelector: id => elements[id] };
  vm.runInNewContext(fs.readFileSync(require('node:path').join(__dirname, '../assets/register.js'), 'utf8'), {
    navigator: { userAgent: 'Android Mobile' },
    matchMedia: () => ({ matches: false, addEventListener() {} }),
    document: { createElement: name => name === 'section' ? panel : {}, head: { append() {} }, body: { prepend() {} } },
    window: { addEventListener(name, callback) { listeners[name] = callback; } }
  });
  elements['#pwa-install-dismiss'].click();
  assert.equal(panel.hidden, true);
  listeners.beforeinstallprompt({ preventDefault() {} });
  assert.equal(elements['#pwa-install-button'].hidden, true);
  listeners.pageshow({ persisted: true });
  assert.equal(panel.hidden, false);
  assert.equal(elements['#pwa-install-button'].hidden, false);
});
