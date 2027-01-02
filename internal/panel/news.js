'use strict';
/* the version in the header, and what is new in each piece of Igor */
const NEWS = ['Igor Hub', 'Igor', 'Igor OS', 'Igor for Android', 'Igor for iPad and iPhone'];
// The log as [{version, parts: {App: [...], ...}}]: "## version", "### part", and lines that begin with a dash.
function readNews(text) {
  const out = []; let part, item;
  for (const l of text.split(/\r?\n/)) {
    let m;
    if (m = /^## +(\S+)/.exec(l)) { out.push({ version: m[1], parts: {} }); part = item = null }
    else if (out.length && (m = /^### +(.+?)(?: (\d+))?$/.exec(l))) { part = out.at(-1).parts[m[1].trim()] = []; part.no = m[2]; item = null }
    else if (part && (m = /^- +(.+)/.exec(l))) { part.push(m[1]); item = true }
    else if (part && item && l.trim()) part[part.length - 1] += ' ' + l.trim();
  }
  return out;
}
const spoken = t => t.split(/(\*\*.+?\*\*|\*[^*]+\*|`[^`]+`|\[[^\]]+\]\(https:\/\/[^)\s]+\))/).filter(Boolean).map(x => {
  let m;
  if (m = /^\*\*(.+)\*\*$/.exec(x)) return el('b', {}, ...spoken(m[1]));
  if (m = /^\*([^*]+)\*$/.exec(x)) return el('i', {}, m[1]);
  if (m = /^`(.+)`$/.exec(x)) return el('code', {}, m[1]);
  if (m = /^\[(.+)\]\((.+)\)$/.exec(x)) return el('a', { href: m[2], target: '_blank', rel: 'noopener' }, m[1]);
  return x;
});
async function news() {
  let all = [], bad = '', part = '', most = 6;
  const box = el('div', { id: 'news', tabIndex: 0, role: 'region', 'aria-label': "What's new" }, el('p', { className: 'dim' }, 'Loading…'));
  const d = dialog(true, el('div', { className: 'pickone news' }, el('header', {}, el('h2', {}, "What's new"), el('button', { className: 'icon', 'aria-label': 'Close', title: 'Close', onclick: () => d.close() }, icon(CLOSE))), box));
  const fill = () => {
    const alike = new Map; // devices that have the same share a row
    for (const d of devs) { const k = JSON.stringify([d.is?.version, sysOf(d), !!d.newer, d.igor, d.os, d.behind]); alike.has(k) ? alike.get(k).push(d) : alike.set(k, [d]) }
    const row = (name, what, has, more) => el('tr', {}, el('th', { scope: 'row' }, name, what ? el('small', {}, what) : null),
      el('td', {}, ...[has].flat().map(t => el('div', {}, t)), more ? el('small', { className: 'more' }, more) : null));
    const see = all.filter(r => part ? r.parts[part] : Object.keys(r.parts).length);
    box.replaceChildren(...[
      el('table', {}, el('thead', {}, el('tr', {}, el('th', { scope: 'col' }, 'Installed'), el('th', { scope: 'col' }, 'Version'))),
        el('tbody', {}, row('Igor Hub', 'In Home Assistant', version || '…'), ...[...alike.values()].map(([d, ...more]) => row(list([d, ...more].map(nameOf)), more.length ? plural(more.length + 1, 'device') : d.is?.model, d.is ? sysOf(d) ? ['Igor ' + d.is.version, 'Igor OS ' + sysOf(d)] : d.is.version : 'Not reached', d.newer ? 'Update ready' : d.behind ? 'Igor OS ' + d.os + ' is out: update needed' : '')))),
      bad ? el('p', { className: 'bad' }, bad) : el('div', { className: 'chips', role: 'group', 'aria-label': 'Show what is new in' }, ...['', ...NEWS].map(n => el('button', { 'aria-pressed': String(part == n), onclick: () => { part = n; most = 6; fill(); [...box.querySelectorAll('.chips button')].find(b => b.textContent == (n || 'Everything'))?.focus() } }, n || 'Everything'))),
      ...see.slice(0, most).map(r => el('section', {}, el('h3', {}, r.version), ...NEWS.filter(n => r.parts[n] && (!part || n == part)).flatMap(n => [part ? null : el('h4', {}, n, r.parts[n].no ? ' ' + r.parts[n].no : ''), el('ul', {}, ...r.parts[n].map(t => el('li', {}, ...spoken(t))))]).filter(Boolean))),
      see.length > most ? el('button', { className: 'soft', onclick: () => { const n = most; most += 12; fill(); const s = box.querySelectorAll('section')[n]; if (s) { s.tabIndex = -1; s.focus({ preventScroll: true }) } } }, 'Show older versions') : null,
    ].filter(Boolean));
  };
  fill();
  try { const r = await fetch('CHANGELOG.md'); if (!r.ok) throw 0; all = readNews(await r.text()); if (!all.length) throw 0 } catch { bad = 'What is new could not be read.' }
  if (d.open && box.isConnected) fill();
}
$('ver').onclick = news;
