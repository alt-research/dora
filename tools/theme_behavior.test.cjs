// Exercise the actual shipped theme script without depending on a frontend framework.
const test = require('node:test');
const assert = require('node:assert/strict');
const vm = require('node:vm');
const fs = require('node:fs');
const path = require('node:path');
const script = fs.readFileSync(path.join(__dirname, '../static/js/color-modes.js'), 'utf8');

function browser({ stored = null, dark = false, denied = false } = {}) {
  const root = {}, dom = {}, system = {};
  let focused = false;
  const interactive = { setAttribute() {}, focus() { focused = true; } };
  const media = { matches: dark, addEventListener: (name, fn) => { system[name] = fn; } };
  const buttons = Object.fromEntries(['light', 'dark', 'auto'].map(theme => [theme, {
    dataset: { bsThemeValue: theme }, attrs: {}, handlers: {},
    getAttribute(name) { return name === 'data-bs-theme-value' ? theme : this.attrs[name]; },
    classList: { add() {}, remove() {} },
    setAttribute(name, value) { this.attrs[name] = value; },
    querySelector: () => ({ getAttribute: () => '#' + theme }),
    addEventListener(name, fn) { this.handlers[name] = fn; },
  }]));
  const document = {
    documentElement: { setAttribute: (name, value) => { root[name] = value; } },
    querySelector(selector) {
      if (selector === '#bd-theme') return { closest: () => interactive };
      if (selector === '#bd-theme-text') return { textContent: 'Theme' };
      if (selector === '.theme-icon-active use') return { setAttribute() {} };
      const match = selector.match(/data-bs-theme-value="(.*?)"/);
      return match ? buttons[match[1]] : null;
    },
    querySelectorAll: () => Object.values(buttons),
  };
  const storage = {
    getItem() { if (denied) throw Error('storage denied'); return stored; },
    setItem(_name, value) { if (denied) throw Error('storage denied'); stored = value; },
  };
  vm.runInNewContext(script, {
    document, localStorage: storage,
    window: { matchMedia: () => media, addEventListener: (name, fn) => { dom[name] = fn; } },
  });
  dom.DOMContentLoaded();
  return {
    theme: () => root['data-bs-theme'], stored: () => stored, focused: () => focused, buttons,
    change(dark) { media.matches = dark; system.change(); },
    choose(theme) { buttons[theme].handlers.click(); },
  };
}

test('unselected theme follows either system palette before paint', () => {
  assert.equal(browser({ dark: false }).theme(), 'light');
  assert.equal(browser({ dark: true }).theme(), 'dark');
});
test('explicit reader choices survive a different system preference', () => {
  assert.equal(browser({ stored: 'light', dark: true }).theme(), 'light');
  assert.equal(browser({ stored: 'dark', dark: false }).theme(), 'dark');
});
test('auto resolves to light as well as dark and follows system changes', () => {
  const page = browser({ stored: 'auto', dark: true });
  assert.equal(page.theme(), 'dark');
  page.change(false);
  assert.equal(page.theme(), 'light');
  assert.equal(page.buttons.auto.attrs['aria-pressed'], 'true');
  page.change(true);
  assert.equal(page.theme(), 'dark');
});
test('explicit mode does not change when the system does', () => {
  const page = browser({ stored: 'light' });
  page.change(true);
  assert.equal(page.theme(), 'light');
});
test('clicking a theme persists the choice and updates accessible state', () => {
  const page = browser();
  page.choose('dark');
  assert.equal(page.theme(), 'dark');
  assert.equal(page.stored(), 'dark');
  assert.equal(page.focused(), true);
  assert.equal(page.buttons.dark.attrs['aria-pressed'], 'true');
  assert.equal(page.buttons.light.attrs['aria-pressed'], 'false');
  page.choose('auto');
  assert.equal(page.theme(), 'light');
  assert.equal(page.stored(), 'auto');
});
test('invalid prior preferences cannot break the menu or paint', () => {
  const page = browser({ stored: 'obsolete', dark: true });
  assert.equal(page.theme(), 'dark');
  assert.equal(page.buttons.dark.attrs['aria-pressed'], 'true');
});
test('denied storage still allows the reader to change the visible theme', () => {
  const page = browser({ denied: true });
  assert.equal(page.theme(), 'light');
  page.choose('dark');
  assert.equal(page.theme(), 'dark');
});
