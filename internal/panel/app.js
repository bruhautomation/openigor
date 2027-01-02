'use strict';
const $ = i => document.getElementById(i);
const el = (t, a = {}, ...c) => {
  const e = document.createElement(t);
  for (const k in a) k.startsWith('on') ? e[k] = a[k] : k in e && k != 'list' && k != 'style' ? e[k] = a[k] : e.setAttribute(k, a[k]);
  e.append(...c.filter(x => x != null && x !== false));
  return e;
};
const icon = d => { const s = document.createElementNS('http://www.w3.org/2000/svg', 'svg'); s.setAttribute('viewBox', '0 0 24 24'); s.setAttribute('aria-hidden', 'true'); const p = document.createElementNS(s.namespaceURI, 'path'); p.setAttribute('d', d); s.append(p); return s };
const DOWN = 'M6 9l6 6 6-6', UP = 'M6 15l6-6 6 6', LARGE = 'M14 4h6v6M20 4l-7 7M10 20H4v-6M4 20l7-7', INFO = 'M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18M12 11v5M12 7.6v.2', CLOSE = 'M6 6l12 12M18 6L6 18', SPLIT = 'M4 6h9M4 12h9M4 18h9M17 6h3M17 12h3M17 18h3';
const post = (u, b) => fetch(u, { method: 'POST', headers: { 'Content-Type': 'application/json', 'X-Igor': '1' }, body: JSON.stringify(b) });
const wait = ms => new Promise(r => setTimeout(r, ms));
const plural = (n, w) => n + ' ' + w + (n == 1 ? '' : 's');
const list = l => l.length < 3 ? l.join(' and ') : l.slice(0, -1).join(', ') + ' and ' + l.at(-1);
const same = (a, b) => a.length == b.length && a.every(x => b.includes(x));

let devs = [], pages = [], order = [], lines = {}, book_ = [], where = {}, near = [], rooms = [], version = '', house = {};
let on = new Set, tab = '', fresh = {}, open = new Set; // chosen devices, the page, what is about to change by device, rows shown device by device
let said = '', busy = false, first = true, adding = '', word = '', only = '', ups = {}, stamp = Date.now();

/* the devices and their settings */
const chosen = () => atHouse ? [HOUSE] : devs.filter(d => on.has(d.id) && d.is);
const nameOf = d => d.is ? d.is.name : d.name;
const now = (d, k) => d.all.get(k)?.value;
const val = (d, k) => fresh[d.id] && k in fresh[d.id] ? fresh[d.id][k] : now(d, k);
const shown = (d, k, v = val) => { // whether it matters, as the others are set
  const s = d.all.get(k); if (!s) return false; if (!s.when) return true;
  const [p, w] = s.when.split('=');
  return !(d.all.has(p) && !shown(d, p, v)) && (w == '*' ? !!v(d, p) : w.split('|').includes(String(v(d, p))));
};
const changes = () => Object.values(fresh).reduce((n, s) => n + Object.keys(s).length, 0);
function set(l, k, v) {
  if (atHouse) { keep({ set: { [k]: v } }); return }
  for (const d of l) {
    if (!d.all.has(k)) continue;
    const f = fresh[d.id] ||= {};
    v === now(d, k) || v === undefined ? delete f[k] : f[k] = v;
    if (!Object.keys(f).length) delete fresh[d.id];
  }
  said = ''; draw();
}
let looked = false;
const leafOf = part => book_.find(p => (p.parts || []).some(x => x.id == part)); // the page a part is on
let quietly = false, missed = new Set; // missed are the chosen devices that were not reached
async function load() {
  $('again').disabled = true; let r;
  try { r = await fetch('api/devices') } catch { r = null }
  $('again').disabled = false; looked = true;
  if (!r || !r.ok) { $('sub').textContent = r ? await r.text() : 'The panel does not answer.'; draw(); return }
  take(await r.json());
}
function take(j) {
  book_ = j.book || []; where = j.where || {}; pages = book_.map(p => p.id); lines = Object.fromEntries(book_.map(p => [p.id, p.line])); order = j.order || []; devs = j.devices; version = j.version; house = j.house || {}; usual = j.usual || {};
  for (const d of devs) { d.all = new Map; for (const g of d.is ? d.is.groups : []) for (const s of g.settings) { s.group = g.id; s.part = where[s.key] || g.id; const p = leafOf(s.part); s.leaf = p?.id || g.id; s.page = p?.name || g.name; d.all.set(s.key, s) } }
  arrange(); furnish();
  if (first) { for (const d of devs) d.is ? on.add(d.id) : missed.add(d.id); first = false }
  for (const d of devs) if (d.is && missed.delete(d.id)) on.add(d.id);
  for (const i of [...on]) if (!ups[i] && !devs.some(d => d.id == i && d.is)) { on.delete(i); missed.add(i); delete fresh[i] } // one that restarts for an update stays chosen
  $('sub').textContent = devs.length ? plural(devs.length, 'device') : ''; draw(); reshelve(); if ($('seek').value) others();
}
// One that was not reached, as while it starts again, is asked once more for as long as somebody looks.
setInterval(async () => {
  if (quietly || document.hidden || !looked || $('again').disabled || !devs.some(d => !d.is && !ups[d.id])) return;
  quietly = true;
  try { const r = await fetch('api/devices'), j = r.ok && await r.json(); if (j && !$('again').disabled && j.devices.some(n => n.is && !devs.find(d => d.id == n.id)?.is)) take(j) } catch { }
  quietly = false;
}, 5e3);
// every setting of the chosen devices, once
function merged() {
  const by = new Map, sel = chosen();
  for (const d of sel) for (const [k, s] of d.all) {
    if (s.own && sel.length > 1) continue;
    let m = by.get(k); if (!m) by.set(k, m = { key: k, def: { ...s, options: [...(s.options || [])] }, on: [], see: false });
    m.on.push(d); m.see ||= shown(d, k);
    for (const o of s.options || []) if (!m.def.options.some(x => x.Value == o.Value)) m.def.options.push(o);
  }
  return [...by.values()].map((m, i) => {
    const v = m.on.map(d => val(d, m.key)); m.value = v.every(x => x === v[0]) ? v[0] : undefined;
    m.new = m.on.some(d => fresh[d.id] && m.key in fresh[d.id]);
    m.at = order.indexOf(m.key); if (m.at < 0) m.at = 1e3 + i; return m;
  }).sort((a, b) => a.at - b.at);
}
const clock = v => String(v / 60 | 0).padStart(2, '0') + ':' + String(v % 60).padStart(2, '0');
const many_ = (s, v) => { // a number in words, as the devices say it
  const n = x => String(Math.round(x * 10) / 10), big = { s: 'min', min: 'h' }[s.unit];
  if (v == 0 && s.none) return s.none; if (s.unit == '%') return n(v) + '%';
  if (big && v >= 60) return s.unit == 's' && v >= 3600 ? n(v / 3600) + ' h' : v % 60 ? n(Math.floor(v / 60)) + ' ' + big + ' ' + n(v % 60) + ' ' + s.unit : n(v / 60) + ' ' + big;
  return (n(v) + ' ' + s.unit).trim();
};
const say = (s, v) => s.kind == 'switch' ? (v ? 'On' : 'Off') : s.kind == 'range' ? many_(s, v) : s.kind == 'time' ? clock(v)
  : s.kind == 'many' ? (String(v).split(',').map(x => (s.options.find(o => o.Value == x) || {}).Name || x).join(', ') || 'None') : (s.options || []).find(o => o.Value == v)?.Name || (v === '' ? 'Not set' : String(v));

/* one setting */
const mixed = () => atHouse ? 'Not set' : 'Mixed';
function control(s, v, id, to, l) {
  const mix = v === undefined;
  if (s.sound) return soundControl(s, v, id, to, l);
  if (s.kind == 'switch') { const a = el('input', { type: 'checkbox', id, checked: !!v, onchange: e => to(e.target.checked) }); a.indeterminate = mix; return a }
  if (s.kind == 'range') {
    const o = el('output', {}, mix ? mixed() : say(s, v)), l = s.stops, at = x => l ? l[+x] : +x, a = l ? 0 : +s.min, b = l ? l.length - 1 : +s.max;
    const now = mix ? (a + b) / 2 : l ? l.reduce((n, x, i) => Math.abs(x - v) < Math.abs(l[n] - v) ? i : n, 0) : v;
    return el('span', { className: 'ctl' }, el('input', { type: 'range', id, min: a, max: b, step: l ? 1 : s.step || 1, value: now, 'aria-valuetext': mix ? mixed() : say(s, v), oninput: e => { o.textContent = say(s, at(e.target.value)); e.target.setAttribute('aria-valuetext', o.textContent) }, onchange: e => to(at(e.target.value)) }), o);
  }
  if (s.kind == 'color') {
    const known = s.options.some(o => o.Value == v), c = s.options.find(o => o.Value == v)?.Color || (String(v)[0] == '#' ? v : '#ffffff');
    return el('span', { className: 'dots', role: 'group', 'aria-label': s.name },
      ...s.options.map(o => el('button', { className: 'dot' + (o.Color ? '' : ' word'), title: o.Name, 'aria-label': o.Name, 'aria-pressed': String(o.Value == v), ...(o.Color ? { style: 'background:' + o.Color } : {}), onclick: () => to(o.Value) }, o.Color ? '' : o.Name)),
      el('span', { className: 'own' + (!mix && !known ? ' on' : ''), title: 'Any color' }, el('input', { type: 'color', id, 'aria-label': s.name + ': any color', value: c, onchange: e => to(e.target.value) })));
  }
  if (s.kind == 'choice') return el('select', { id, onchange: e => to(e.target.value) }, mix ? el('option', { value: '', selected: true, disabled: true }, mixed()) : null, ...s.options.map(o => el('option', { value: o.Value, selected: o.Value === v }, o.Name)));
  if (s.kind == 'many' && !s.options.length) return el('small', {}, 'Home Assistant has none yet');
  if (s.kind == 'many') return el('span', { className: 'many', role: 'group', 'aria-label': s.name }, ...s.options.map(o => el('label', {}, el('input', {
    type: 'checkbox', checked: !mix && String(v).split(',').includes(o.Value), onchange: e => {
      const l = mix ? [] : String(v).split(',').filter(x => x && x != o.Value); if (e.target.checked) l.push(o.Value);
      to(s.options.map(x => x.Value).filter(x => l.includes(x)).join(','));
    }
  }), o.Color ? el('i', { className: 'tone', style: 'background:' + o.Color }) : null, o.Name)));
  if (s.kind == 'time') return el('input', { type: 'time', id, value: mix ? '' : clock(v), onchange: e => { if (!e.target.value) return; const [h, n] = e.target.value.split(':'); to(h * 60 + +n) } });
  return el('input', { type: 'text', id, value: mix ? '' : v, placeholder: mix ? mixed() : '', onchange: e => to(e.target.value.trim()) });
}
// What something does, behind a small i: shown while the mouse is on it, or by a tap.
const info = (name, t) => t ? el('button', { className: 'i', type: 'button', 'aria-label': 'About ' + name, 'data-tip': t }, icon(INFO)) : null;
let tipOf = null, pinned = false;
function tip(b, pin) {
  const p = $('tip'); if (tipOf) tipOf.removeAttribute('aria-describedby'); tipOf = b; pinned = !!(b && pin);
  if (!b) return p.hidden = true;
  p.textContent = b.dataset.tip; p.hidden = false; b.setAttribute('aria-describedby', 'tip');
  const r = b.getBoundingClientRect(), w = p.offsetWidth, h = p.offsetHeight, x = Math.min(Math.max(8, r.left + r.width / 2 - w / 2), document.documentElement.clientWidth - w - 8);
  p.style.left = x + 'px'; p.style.top = (r.bottom + h + 14 > innerHeight && r.top > h + 14 ? r.top - h - 8 : r.bottom + 8) + 'px';
}
const tipAt = e => e.target.closest?.('[data-tip]');
addEventListener('pointerover', e => { if (e.pointerType != 'mouse' || pinned) return; const b = tipAt(e); if (b != tipOf) tip(b) });
addEventListener('focusin', e => { const b = tipAt(e); if (b && b.matches(':focus-visible')) tip(b); else if (tipOf && !pinned) tip(null) });
addEventListener('click', e => { const b = tipAt(e); b?.className == 'i' ? tip(pinned && b == tipOf ? null : b, true) : tip(null) }, true);
addEventListener('keydown', e => { if (e.key == 'Escape' && tipOf) tip(null) }); addEventListener('scroll', () => tipOf && tip(null), { passive: true, capture: true });
function row(m, where) {
  if (m.def.kind == 'note') return el('div', { className: 'row one' }, el('div', { className: 'wide' }, el('span', { className: 'what' }, m.def.name, info(m.def.name, m.def.tip)), el('small', {}, m.def.help)));
  const s = m.def, one = m.on.length == 1, note = where ? [where] : [], each = !one && open.has(m.key), id = 'f-' + m.key;
  if (m.value === undefined && !atHouse) {
    const by = new Map; for (const d of m.on) { const t = say(d.all.get(m.key), val(d, m.key)); by.set(t, [...(by.get(t) || []), nameOf(d)]) }
    note.push([...by].map(([t, l]) => t + ': ' + (l.length < 4 ? list(l) : plural(l.length, 'device'))).join(' · '));
  } else if (m.new) { const was = [...new Set(m.on.map(d => say(d.all.get(m.key), now(d, m.key))))]; note.push('Was ' + list(was)) }
  const pics = THUMBS[m.key] && glassy(m.on)[0];
  return el('div', { className: 'row' + (m.new ? ' new' : '') + (one ? ' one' : '') + (s.kind == 'switch' ? ' flat' : '') },
    el('div', {}, el('span', { className: 'what' }, el('label', { htmlFor: id }, s.name), info(s.name, s.tip), houseMark(m)), s.help ? el('small', {}, s.help) : null,
      ...note.map(t => el('small', {}, t)), houseNote(m), m.key == 'sound.theme' ? offTheme(m.on) : null, m.new ? el('small', {}, el('button', { className: 'link', title: 'Leave it as it was', onclick: () => set(m.on, m.key) }, 'Undo')) : null),
    el('div', { className: 'ctl' }, pics ? '' : control(s, m.value, id, v => set(m.on, m.key, v), m.on)),
    one ? null : el('button', { className: 'icon', id: 'e-' + m.key, title: 'Set each device by itself', 'aria-label': s.name + ': set each device by itself', 'aria-expanded': String(each), onclick: () => { each ? open.delete(m.key) : open.add(m.key); draw() } }, icon(SPLIT)),
    pics ? thumbs(m, pics) : null,
    each ? el('div', { className: 'each' }, ...m.on.map(d => { const i = 'f-' + m.key + '-' + d.id; return el('div', {}, el('label', { htmlFor: i }, nameOf(d)), el('div', { className: 'ctl' }, control(d.all.get(m.key), val(d, m.key), i, v => set([d], m.key, v), [d]))) })) : null);
}
// The settings stand under what the devices that have them have in common.
function trait(l, sel) {
  if (l.length == sel.length) return 'All ' + plural(sel.length, 'device');
  if (l.length == 1) return nameOf(l[0]);
  if (same(l, sel.filter(d => d.is.screen))) return 'Devices with a screen';
  if (same(l, sel.filter(d => d.all.has('lights.on')))) return 'Devices with a light ring';
  if (same(l, sel.filter(d => d.is.model == l[0].is.model))) return l[0].is.model;
  return plural(l.length, 'device');
}
// A page: its parts one after another, each with what belongs to it besides the settings.
function leaf(all, sel) {
  const p = book_.find(p => p.id == tab), rows = all.filter(m => m.def.leaf == tab && m.see), known = (p?.parts || []).map(x => x.id);
  return [...(p?.parts || []), { id: '', name: '' }].flatMap(({ id, name }) => {
    const l = rows.filter(m => id ? m.def.part == id : !known.includes(m.def.part)), more = atHouse ? [] : id == 'about' ? about(sel) : id == 'wifi' ? wifis(sel) : id == 'intercom' && l.length ? [intercom(all, sel)] : [];
    if (!l.length && !more.length) return [];
    return [name ? el('h2', { className: 'of', id: 'part-' + id }, name) : null, ...more, ...parts(l, sel)].filter(Boolean);
  });
}
function parts(rows, sel) {
  const by = new Map;
  for (const m of rows) { const k = m.on.map(d => d.id).join(); by.has(k) ? by.get(k).push(m) : by.set(k, [m]) }
  return [...by.values()].sort((a, b) => b[0].on.length - a[0].on.length).map((l, _, all) => {
    const w = l[0].on, whole = w.length == sel.length, t = trait(w, sel);
    return el('section', { className: 'part' }, whole && all.length < 2 ? null : el('header', {}, el('h2', {}, t), whole || w.length == 1 ? null : el('small', {}, list(w.map(nameOf)))), el('div', { className: 'card' }, ...l.map(m => row(m))));
  });
}

/* what it will look like: drawn by the very code that runs on the devices */
const glassy = l => l.filter(d => d.is.screen);
const shape = d => { // of its screen, as it will be held
  const g = d.is.glass && d.is.glass[0] ? d.is.glass : [1280, 720], way = String(val(d, 'look.turn') || ''), lo = Math.min(...g), hi = Math.max(...g);
  return way.startsWith('landscape') ? [hi, lo] : way.startsWith('portrait') ? [lo, hi] : g;
};
const THUMBS = { 'saver.kind': 'saver', 'night.saver': 'nightsaver', 'home.style': 'home', 'clock.face': 'home', 'clock.saver': 'saver', 'voice.look': 'talk' };
const LOOKS = {
  screensaver: [['saver', 'Screensaver']], display: [['home', 'Home'], ['weather', 'Weather'], ['panel', 'Quick panel'], ['talk', 'Listening']], night: [['nightsaver', 'Screensaver'], ['night', 'In use']],
  home: [['home', 'Home'], ['weather', 'Weather'], ['calendar', 'Calendar']], gestures: [['panel', 'Quick panel'], ['home', 'Home']], voice: [['talk', 'Listening'], ['think', 'Thinking'], ['reply', 'Answering']],
};
const eye = () => tab == 'camera';
const RING = [['listen', 'Listening'], ['think', 'Thinking'], ['reply', 'Answering'], ['ring', 'Alarm'], ['mute', 'Microphone off'], ['idle', 'Nothing happens']];
const slow = { home: 1, night: 1, weather: 1, calendar: 1, panel: 1 };
const looks = d => { const o = {}; for (const [k, s] of d.all) if (['screensaver', 'display', 'night', 'home', 'calendar'].includes(s.group) || k.startsWith('voice.look') || k == 'voice.words') o[k] = val(d, k); return o };
const pics = new Map;
async function still(q) { // one picture, kept
  const k = JSON.stringify(q);
  if (!pics.has(k)) {
    if (pics.size > 120) { const [o, p] = pics.entries().next().value; pics.delete(o); p.then(u => u && URL.revokeObjectURL(u)) }
    pics.set(k, post('api/preview', q).then(async r => r.ok ? URL.createObjectURL(await r.blob()) : '').catch(() => ''));
  }
  return pics.get(k);
}
function thumbs(m, d) {
  const [w, h] = shape(d);
  return el('div', { className: 'thumbs' + (h > w ? ' tall' : ''), role: 'group', 'aria-label': m.def.name }, ...m.def.options.map(o => {
    const s = { ...looks(d), [m.key]: o.Value }; if (m.key == 'clock.saver') s['saver.kind'] = 'clock';
    const i = el('img', { alt: '' });
    if (o.Value != 'dark') still({ set: s, show: THUMBS[m.key], w, h, wide: 320 }).then(u => { if (u) i.src = u; else i.remove() }); else i.hidden = true;
    return el('button', { 'aria-pressed': String(o.Value === m.value), onclick: () => set(m.on, m.key, o.Value) }, el('span', { className: 'pic', style: `aspect-ratio:${w}/${h}` }, i), o.Name);
  }));
}
let look = '', lookAt = '', ringOf = 'listen', seen = null, run = 0;
const large = () => $('big').open;
const chip = (on, name, f) => el('button', { 'aria-pressed': String(on), onclick: f }, name);
const again = () => { seen = null; draw() };
// The preview stands beside the settings, or fills the window.
function view(all, sel, quest) {
  const box = $('view'), g = eye() ? sel.filter(d => now(d, 'camera.on')) : glassy(sel), ring = tab == 'lights', kinds = eye() && atHouse ? null : eye() ? [['camera', 'Now']] : LOOKS[tab];
  if (quest || !(ring || kinds && g.length)) { $('all').className = ''; box.replaceChildren(); seen = null; run++; if (large()) $('big').close(); return }
  $('all').className = 'seen';
  if (ring) { drawRing(all, box); return }
  const real = tab == 'display' && !atHouse, may = [...kinds, ...(real ? [['real', 'On the screen now']] : [])];
  if (!may.some(k => k[0] == look)) look = kinds[0][0];
  const d = g.find(x => x.id == lookAt) || g[0], [w, h] = eye() ? [4, 3] : shape(d), q = { set: looks(d), show: look, w, h, wide: large() ? 1280 : 800 }, key = JSON.stringify([d.id, q]);
  if (seen?.key == key && document.contains(seen.img) && seen.n == g.length && seen.tab == tab) return;
  const img = seen?.img && seen.tab == tab && seen.at == d.id ? seen.img : el('img', {});
  img.alt = eye() ? 'What the camera of ' + nameOf(d) + ' sees' : look == 'real' ? 'What ' + nameOf(d) + ' shows now' : 'What ' + nameOf(d) + ' will look like';
  seen = { key, img, n: g.length, tab, at: d.id };
  mount(box, el('span', { className: 'glass', style: `--r:${w / h};aspect-ratio:${w}/${h}` }, img),
    g.length > 1 ? el('select', { id: 'look-at', 'aria-label': 'Preview on', onchange: e => { lookAt = e.target.value; again() } }, ...g.map(x => el('option', { value: x.id, selected: x == d }, nameOf(x)))) : el('small', {}, nameOf(d)),
    eye() ? [el('small', { className: 'dim', id: 'eye-said', role: 'status' }, 'The camera is on while you look at this.')] : may.length > 1 ? may.map(([v, n]) => chip(v == look, n, () => { look = v; again() })) : []);
  eye() || look == 'real' ? watch(img, d.id, ++run) : play(img, q, ++run);
}
function mount(box, what, who, chips) {
  const big = large();
  const card = el('section', { className: 'look' + (big ? '' : ' card'), 'aria-label': 'Preview' },
    el('header', {}, el('h2', {}, 'Preview'), who, el('button', { className: 'icon', id: 'enlarge', title: big ? 'Close' : 'Full size', 'aria-label': big ? 'Close the full size preview' : 'Show the preview at full size', onclick: big ? shrink : enlarge }, icon(big ? CLOSE : LARGE))),
    el('div', { className: 'stage', title: big ? '' : 'Click for full size', onclick: big ? null : enlarge }, what), chips.length ? el('div', { className: 'chips' }, ...chips) : null);
  if (big) $('big').replaceChildren(card); else box.replaceChildren(card);
}
function enlarge() { if (!large()) { $('big').showModal(); again() } }
function shrink() { $('big').close() }
$('big').onclose = () => { $('big').replaceChildren(); again() };
$('big').onclick = e => { if (e.target == $('big')) shrink() };
async function watch(img, id, mine) { // the device's own screen or camera, now and then
  const from = eye() ? 'api/camera/' : 'api/screen/', every = eye() ? 700 : 2500;
  while (mine == run) {
    if (!document.hidden) try {
      const r = await fetch(from + id + '?' + Date.now()); if (mine != run) return;
      if (r.ok) { const u = URL.createObjectURL(await r.blob()), was = img.src; img.src = u; if (was.startsWith('blob:')) URL.revokeObjectURL(was) }
      const s = $('eye-said'); if (s) s.textContent = r.ok ? 'The camera is on while you look at this.' : 'No picture: ' + (await r.text()).trim();
    } catch { }
    await wait(every);
  }
}
async function play(img, q, mine) {
  const id = Math.random().toString(36).slice(2); let url = '';
  while (mine == run) {
    const t = performance.now(); let took = 0;
    if (!document.hidden) {
      try {
        const r = await post('api/preview', { ...q, id });
        if (mine != run) break;
        if (r.ok) { const u = URL.createObjectURL(await r.blob()); img.src = u; if (url) URL.revokeObjectURL(url); url = u; took = performance.now() - t } else await wait(3e3);
      } catch { await wait(3e3) }
    }
    await wait(Math.max(20, took / 2, (document.hidden || matchMedia('(prefers-reduced-motion:reduce)').matches ? 2e3 : slow[q.show] ? 900 : 80) - (performance.now() - t)));
  }
}
let frames = [], asked = '', timer, live = null;
function drawRing(all, box) {
  const NS = 'http://www.w3.org/2000/svg', svg = document.createElementNS(NS, 'svg'); seen = null; run++;
  svg.setAttribute('viewBox', '0 0 200 200'); svg.setAttribute('role', 'img'); svg.setAttribute('aria-label', 'What the ring will look like');
  const put = (t, a) => { const e = document.createElementNS(NS, t); for (const k in a) e.setAttribute(k, a[k]); svg.append(e); return e };
  put('circle', { cx: 100, cy: 100, r: 96, fill: '#17191a' }); put('circle', { cx: 100, cy: 100, r: 58, fill: '#101213' });
  live = [...Array(12)].map((_, i) => { const a = (i * 30 + 180) * Math.PI / 180; return put('circle', { cx: 100 + 77 * Math.sin(a), cy: 100 - 77 * Math.cos(a), r: 10, fill: '#222526' }) });
  mount(box, svg, null, RING.map(([k, n]) => chip(ringOf == k, n, () => { ringOf = k; draw() })));
  const v = {}; for (const m of all) if (m.def.group == 'lights') v[m.key] = m.value === undefined ? val(m.on[0], m.key) : m.value;
  const q = JSON.stringify({ set: v, show: ringOf });
  if (q != asked) { asked = q; clearTimeout(timer); timer = setTimeout(async () => { const r = await post('api/ring', { set: v, show: ringOf }); if (r.ok && q == asked) frames = await r.json() }, 60) }
}
const t0 = performance.now();
setInterval(() => {
  if (!live || !frames.length || document.hidden || !live[0].isConnected) return;
  const f = frames[Math.floor((performance.now() - t0) / 33.3) % frames.length];
  live.forEach((e, i) => { const c = f[i], m = Math.max(...c) / 255, g = m ? Math.sqrt(m) / m : 0; e.setAttribute('fill', m < .01 ? '#222526' : `rgb(${c.map(x => Math.min(255, x * g) | 0).join(',')})`) });
}, 33);

/* how the intercom is used */
const CALLS = { intercom: 'Call a room', broadcast: 'Talk to everyone' };
let give = '', gives = 'intercom';
function intercom(all, sel) {
  const may = all.filter(m => m.def.kind == 'choice' && !m.key.includes('.saver.') && m.def.options.some(o => o.Value == 'intercom')), has = [];
  for (const m of may) for (const a in CALLS) { const l = m.on.filter(d => val(d, m.key) == a); if (l.length) has.push([m, a, l]) }
  if (!may.some(m => m.key == give)) give = (may.find(m => m.key.endsWith('.double')) || may[0])?.key || '';
  const speak = sel.filter(d => val(d, 'intercom.words')), w = speak[0], phrase = w && (w.all.get('voice.word')?.options || []).find(o => o.Value == val(w, 'voice.word'))?.Name || 'the wake word';
  const pull = glassy(sel).filter(d => val(d, 'gesture.top') == 'panel'), can = devs.filter(d => d.is?.speaker && d.is.kin);
  const room = can.find(d => d.room)?.room || 'Kitchen';
  return el('section', { className: 'card how', 'aria-label': 'How to call' },
    el('section', {}, el('h2', {}, 'By voice'), speak.length ? el('p', {}, el('q', {}, phrase + ', call the ' + room.toLowerCase()), ' or ', el('q', {}, phrase + ', talk to everyone')) : el('p', { className: 'dim' }, 'Turned off below, under “Start a call by voice”.'),
      speak.length ? el('small', {}, 'Any device or room name works.' + (speak.length < sel.length ? ' Turned on for ' + list(speak.map(nameOf)) + '.' : '')) : null,
      sel.some(d => val(d, 'intercom.stop')) ? el('p', {}, 'To hang up, just say ', el('q', {}, 'stop'), '.') : null),
    pull.length ? el('section', {}, el('h2', {}, 'On the screen'), el('p', {}, 'Swipe down from the top and tap Intercom, then tap a room or Everyone.'), pull.length < sel.length ? el('small', {}, list(pull.map(nameOf))) : null) : null,
    may.length ? el('section', {}, el('h2', {}, 'With a button or a swipe'),
      has.length ? el('ul', {}, ...has.map(([m, a, l]) => el('li', {}, el('span', {}, m.def.name + ' → ' + CALLS[a], l.length < sel.length ? el('small', {}, ' ' + list(l.map(nameOf))) : null), el('button', { className: 'link', onclick: () => set(l, m.key, l.every(d => now(d, m.key) != a) ? undefined : 'nothing') }, 'Remove')))) : el('p', { className: 'dim' }, 'None yet. Choose one here:'),
      el('form', { onsubmit: e => { e.preventDefault(); const m = may.find(x => x.key == give); if (m) set(m.on, m.key, gives) } },
        el('select', { id: 'give', 'aria-label': 'Button or swipe', onchange: e => give = e.target.value }, ...may.map(m => el('option', { value: m.key, selected: m.key == give }, m.def.name + (m.on.length < sel.length ? ' (' + (m.on.length < 3 ? list(m.on.map(nameOf)) : plural(m.on.length, 'device')) + ')' : '')))),
        el('select', { id: 'gives', 'aria-label': 'What it does', onchange: e => gives = e.target.value }, ...Object.entries(CALLS).map(([v, n]) => el('option', { value: v, selected: v == gives }, n))), el('button', {}, 'Use it')),
      el('small', {}, '“Call a room” shows a list on a screen. A speaker without one calls the room chosen for it: pick that speaker alone, then look below.')) : null,
    el('section', {}, el('h2', {}, 'From Home Assistant'), el('p', {}, 'In automations and on dashboards, use the action ', el('code', {}, 'esphome.' + (sel[0].is.node || 'device').replaceAll('-', '_') + '_intercom'), ' with a room, a device name or “everyone”.')),
    el('section', {}, el('h2', {}, 'Devices that can be called'), el('p', { className: can.length > 1 ? '' : 'dim' }, can.length > 1 ? list(can.map(d => nameOf(d) + (d.room && d.room != nameOf(d) ? ' (' + d.room + ')' : ''))) : 'At least two devices with a microphone and a speaker are needed.')));
}

/* the side: devices and updates */
// The order of the list. What a device lacks, such as a room, comes last.
const words = (a, b) => !a - !b || (a || '').localeCompare(b || '', undefined, { numeric: true, sensitivity: 'base' });
const SORTS = {
  room: ['By room', (a, b) => words(a.room, b.room)],
  name: ['By name', () => 0],
  model: ['By model', (a, b) => words(a.is?.model, b.is?.model)],
  status: ['By status', (a, b) => state(a) - state(b)],
};
const state = d => !d.is ? 0 : d.newer ? 1 : 2; // not reached, a new version waits, all well
let by = 'room'; try { by = localStorage.getItem('igor.sort') || by } catch { }
if (!Object.hasOwn(SORTS, by)) by = 'room';
const arrange = () => devs.sort((a, b) => SORTS[by][1](a, b) || words(nameOf(a), nameOf(b)));
function sortBy(v) {
  lookAt ||= seen?.at || ''; // the preview stays with its device
  by = v; try { localStorage.setItem('igor.sort', v) } catch { }
  arrange(); draw();
}
const kinds = [['screen', 'Screen', d => d.is?.screen], ['ring', 'Light ring', d => d.is && d.all.has('lights.on')]];
function listed() {
  const w = word.trim().toLowerCase();
  return devs.filter(d => (!w || [nameOf(d), d.room, d.is?.model].join(' ').toLowerCase().includes(w)) && (!only || only == 'room:' + d.room || kinds.some(k => k[0] == only && k[2](d))));
}
const search = el('input', { type: 'search', id: 'word', placeholder: 'Name, room or model', 'aria-label': 'Search devices', oninput: e => { word = e.target.value; draw() } });
function side() {
  const see = listed(), up = see.filter(d => d.is), every = !atHouse && up.length && up.every(d => on.has(d.id)), lots = devs.length > 7, sel = chosen();
  const chips = [...kinds.filter(k => devs.some(k[2]) && !devs.every(k[2])).map(k => [k[0], k[1]]), ...[...new Set(devs.map(d => d.room).filter(Boolean))].map(r => ['room:' + r, r])];
  const newer = devs.filter(d => d.newer && !ups[d.id]);
  return [
    el('button', { id: 'pick', 'aria-expanded': String($('side').classList.contains('open')), onclick: () => { $('side').classList.toggle('open'); draw() } }, el('span', {}, el('b', {}, editing(sel)), el('small', { style: 'display:block' }, sel.length ? sel.length < 4 ? list(sel.map(nameOf)) : sel.slice(0, 2).map(nameOf).join(', ') + ' and ' + (sel.length - 2) + ' more' : '')), el('span', { className: 'dim' }, $('side').classList.contains('open') ? 'Done' : 'Change')),
    waiting(),
    newer.length ? el('section', { className: 'card tools note', 'aria-label': 'Updates' }, el('div', { className: 'line' }, el('span', {}, 'An update is ready for ' + (newer.length == 1 ? nameOf(newer[0]) : plural(newer.length, 'device'))), el('button', { className: 'go soft', onclick: () => newer.forEach(renew) }, newer.length == 1 ? 'Update' : 'Update all'))) : null,
    el('section', { className: 'card', 'aria-label': 'Devices' }, el('div', { className: 'top' }, el('h2', {}, 'Devices'), devs.length > 2 ? el('select', { id: 'sort', 'aria-label': 'Sort devices', title: 'By status: not reached first, then those with an update', onchange: e => sortBy(e.target.value) }, ...Object.entries(SORTS).map(([v, [n]]) => el('option', { value: v, selected: v == by }, n))) : null, up.length > 1 ? el('button', { className: 'link', onclick: () => { atHouse = false; missed.clear(); for (const d of up) every ? off(d) : on.add(d.id); draw() } }, every ? 'Choose none' : see.length < devs.length ? 'Choose these' : 'Choose all') : null),
      lots ? el('div', { className: 'find' }, search, chips.length > 1 ? el('div', { className: 'chips' }, ...chips.map(([v, n]) => el('button', { 'aria-pressed': String(only == v), onclick: () => { only = only == v ? '' : v; draw() } }, n))) : null) : null,
      devs.some(d => d.is) ? houseRow() : null,
      el('div', { className: 'list' }, ...see.map(d => {
        const c = !atHouse && on.has(d.id), u = ups[d.id];
        return el('label', { className: 'dev' + (c ? ' on' : '') }, el('input', { type: 'checkbox', id: 'd-' + d.id, checked: c, disabled: !d.is, onchange: e => { if (atHouse) { atHouse = false; on = new Set([d.id]) } else e.target.checked ? on.add(d.id) : off(d); draw() } }),
          el('span', { style: 'min-width:0' }, el('b', {}, nameOf(d)), u ? el('small', { className: u.bad ? 'bad' : '' }, u.said) : d.is ? el('small', {}, [d.room, d.is.model].filter(Boolean).join(' · ')) : el('small', { className: 'bad' }, 'Not reached: ' + d.problem)), houseFlag(d));
      }), see.length || !devs.length ? null : el('p', { className: 'dim', style: 'padding:.6rem .9rem' }, 'None match.')), houseFoot()),
  ].filter(Boolean);
}
const editing = sel => atHouse ? 'House settings' : !sel.length ? 'No device chosen' : sel.length == 1 ? 'Editing ' + nameOf(sel[0]) : sel.length == devs.length ? 'Editing all ' + sel.length + ' devices' : 'Editing ' + sel.length + ' devices';
function off(d) { on.delete(d.id); delete fresh[d.id] }

// The number of its Igor OS as people see it, as OSName in internal/update. An app has the device's own system, and a
// microcontroller has both in one.
const osName = v => v.startsWith('0.') ? v : v.split('.')[0], sysOf = d => d.is && !d.is.update.app && osName(d.is.update.system || '');
const igorIs = d => !d.is.update.can ? '' : d.igor ? 'Update ready' : 'Up to date', osIs = d => !d.is.update.can ? '' : d.behind ? 'Update needed' : d.os ? 'Update ready' : 'Up to date', both = (v, is) => is ? v + ' · ' + is : v;

/* the devices themselves: name, room and version */
const draft = {}, unfolded = new Set; // what is typed and not saved yet
function about(sel) {
  return sel.map(d => {
    const alone = sel.length == 1, is = alone || unfolded.has(d.id), u = ups[d.id], i = d.id, was = { name: nameOf(d), room: d.area || '', other: '' }, w = draft[i] || was;
    const put = o => { const n = { ...(draft[i] || was), ...o }; n.name == was.name && n.room == was.room ? delete draft[i] : draft[i] = n; bad.textContent = ''; save.disabled = !draft[i]; other.hidden = n.room != '+' };
    const save = el('button', { className: 'go', disabled: !draft[i] }, 'Save'), bad = el('p', { className: 'bad', role: 'alert' }, w.bad || '');
    const other = el('input', { type: 'text', id: 'other-' + i, maxLength: 60, placeholder: 'Name of the room', 'aria-label': 'Name of the new room', hidden: w.room != '+', value: w.other || '', oninput: e => put({ other: e.target.value }) });
    const state = u ? el('small', { className: u.bad ? 'bad' : '' }, u.said) : d.newer ? el('button', { className: 'soft go', onclick: () => renew(d) }, 'Update') : el('small', {}, d.is.update.can ? d.behind ? 'Igor OS: update needed' : 'Up to date' : d.is.update.app ? 'Updated as an app' : 'Needs one update over USB first');
    const fact = (n, v) => v ? el('div', {}, el('dt', {}, n), el('dd', {}, v)) : null;
    return el('section', { className: 'card unit', 'aria-label': nameOf(d) },
      el('header', {}, el('div', {}, el('h2', {}, nameOf(d)), el('small', {}, [d.room, d.is.model].filter(Boolean).join(' · '))), state,
        alone ? null : el('button', { className: 'icon', id: 'u-' + i, title: is ? 'Less' : 'Name, room and more', 'aria-expanded': String(is), 'aria-label': nameOf(d) + ': name, room and more', onclick: () => { is ? unfolded.delete(i) : unfolded.add(i); draw() } }, icon(is ? UP : DOWN))),
      is ? el('div', { className: 'body' },
        el('form', { onsubmit: async e => {
          e.preventDefault(); const n = draft[i]; if (!n) return; if (n.room == '+' && !n.other.trim()) { other.focus(); return }
          save.disabled = true; let r; try { r = await post('api/name/' + encodeURIComponent(i), { name: n.name.trim(), room: n.room == '+' ? '+' + n.other.trim() : n.room }) } catch { r = null }
          if (r && r.ok) { delete draft[i]; said = 'Saved.'; await load(); find() } else { n.bad = r ? await r.text() : 'The panel does not answer.'; draw() }
        } }, el('label', {}, el('span', {}, 'Name'), el('input', { type: 'text', id: 'name-' + i, maxLength: 60, required: true, value: w.name, oninput: e => put({ name: e.target.value }) })),
          el('label', {}, el('span', {}, 'Room'), el('select', { id: 'in-' + i, onchange: e => { put({ room: e.target.value }); if (e.target.value == '+') other.focus() } }, el('option', { value: '' }, 'No room'), ...rooms.map(r => el('option', { value: r.id, selected: r.id == w.room }, r.name)), el('option', { value: '+', selected: w.room == '+' }, 'New room…')), other), save, bad),
        el('dl', {}, fact('Device', d.is.model), d.is.update.app ? fact('Igor for ' + (d.is.update.device == 'ios' ? 'iPad and iPhone' : 'Android'), d.is.version) : fact('Igor', both(d.is.version, igorIs(d))), fact('Igor OS', sysOf(d) && both(sysOf(d), osIs(d))), fact('Address', (d.address || '').replace(d.is.update.app ? '' : /:\d+$/, '')), fact('Sound', d.is.late ? 'Came too late ' + plural(d.is.late, 'time') + ' since it started' : ''), fact('Home Assistant', d.is.up ? 'Connected' : 'Not connected'), fact('Photos, calendars and weather', d.is.through ? 'Through Igor Hub' : d.is.signed ? 'Signed in by hand' : d.is.screen ? 'Not yet' : '')),
        sysOf(d) ? el('small', { className: 'dim' }, 'Igor is what you see and talk to. Igor OS starts this device and runs Igor. Each has its own number.') : null,
        d.behind ? el('p', { className: 'behind' }, 'Igor OS ' + d.os + ' is out, and Igor Hub cannot bring it to this device yet. Updating Igor does not bring it either.') : null,
        el('div', { className: 'line' }, el('button', { className: 'soft', title: 'Lights it up for a moment, so you see which one it is', onclick: async e => { e.target.disabled = true; await post('api/find/' + encodeURIComponent(i)); await wait(4e3); e.target.disabled = false } }, 'Show which one it is')),
        keyed(d),
        d.is.update.can ? el('details', {}, el('summary', {}, 'Install a file you built'), el('div', {}, el('small', {}, 'For those who build Igor themselves: a file that ends in .igor. The device checks it before it starts it, and goes back by itself if it does not run.'), el('input', { type: 'file', accept: '.igor', 'aria-label': 'System file', onchange: e => { const f = e.target.files[0]; if (f) system(d, f) } }))) : null) : null);
  });
}

// Nobody needs the key as long as devices are added here. It is there for whoever wants a copy.
function keyed(d) {
  const out = el('code', { hidden: true }), bad = el('p', { className: 'bad', role: 'alert' }), copy = el('button', { type: 'button', className: 'soft', hidden: true, onclick: async () => { try { await navigator.clipboard.writeText(out.textContent); copy.textContent = 'Copied' } catch { getSelection().selectAllChildren(out); copy.textContent = 'Selected: copy it now' } } }, 'Copy');
  const show = el('button', { type: 'button', className: 'soft', onclick: async () => {
    if (!out.hidden) { out.hidden = copy.hidden = true; out.textContent = ''; show.textContent = 'Show the key'; return }
    bad.textContent = ''; let r; try { r = await post('api/key/' + encodeURIComponent(d.id)) } catch { r = null }
    if (!r || !r.ok) { bad.textContent = r ? await r.text() : 'The panel does not answer.'; return }
    out.textContent = (await r.json()).key; out.hidden = copy.hidden = false; copy.textContent = 'Copy'; show.textContent = 'Hide it';
  } }, 'Show the key');
  return el('details', {}, el('summary', {}, 'Encryption key'), el('div', {}, el('small', {}, 'Locks the line between Home Assistant and this device. You do not need it: if the device ever has to be added again, Igor Hub does that without it.'), out, el('div', { className: 'line' }, show, copy), bad));
}

/* what the devices measure, and what they do with it */
let senses = {}, lives = [], sensing = 0;
const dawn = n => n + Math.max(n, Math.min(9, 2 + 4 * n)), lux = n => (n < 10 ? Math.round(n * 10) / 10 : Math.round(n)) + ' lux';
const alive = make => { const e = el('div', { className: 'live' }, ...make()); lives.push([e, make]); return e };
const sense = (d, id) => senses[d.id]?.all?.find(s => s.id == id);
const byDark = d => d.all.has('night.dark') && val(d, 'night.by') == 'dark';
const SENSES = [
  ['light', 'Light', s => s.id == 'light', 'How bright the room is, measured beside the screen.'], ['motion', 'Position', s => s.id == 'motion' || s.id.startsWith('turning'), 'How the device is held or stands.'],
  ['near', 'Proximity', s => s.id == 'near', 'Whether something is in front of the screen.'], ['battery', 'Battery', s => s.id == 'battery' || s.id == 'heat.battery'], ['heat', 'Temperature inside', s => s.id.startsWith('heat.') && s.id != 'heat.battery', 'How warm the device itself is, not the room.'],
  ['sound', 'Sound', s => s.id == 'sound', 'How loud it is at the microphone. Only the loudness is shown here.'], ['jack', 'Headphone jack', s => s.id == 'jack'], ['bluetooth', 'Bluetooth', s => s.id == 'bluetooth'], ['wifi', 'Wi-Fi', s => s.id == 'wifi'],
  ['more', 'More', s => !SENSES.some(([id, , is]) => id != 'more' && is(s))],   // whatever has no place of its own
];
// A bar from pitch dark to full daylight; what the eye calls twice as bright is ten times the light.
function meter(v, below) {
  const at = n => Math.min(100, Math.log10(1 + n) / 4 * 100) + '%';
  return el('span', { className: 'meter', 'aria-hidden': 'true' }, below ? el('i', { className: 'dark', style: 'width:' + at(below) }) : null, el('i', { className: 'now', style: 'left:' + at(v) }));
}
async function measure() {
  const mine = ++sensing;
  while (mine == sensing && ['sensors', 'night'].includes(tab) && !atHouse && chosen().length) {
    if (!document.hidden && !$('main').hidden) try {
      const r = await fetch('api/sensors?of=' + chosen().map(d => encodeURIComponent(d.id)).join()); if (mine != sensing) return;
      if (r.ok) { senses = { ...senses, ...await r.json() }; const news = heardOf(); if (news != heardWas) { heardWas = news; draw(); return } for (const [e, make] of lives) e.replaceChildren(...make().filter(Boolean)) }
    } catch { }
    await wait(2e3);
  }
}
let heardWas = '';
const heardOf = () => JSON.stringify(chosen().map(d => [d.id, senses[d.id]?.problem || senses[d.id]?.all?.map(s => s.id)])); // which sensors there are
const groupsOf = l => [...new Map(l.map(m => [m.def.leaf, m.def.page]))];
function sensors(all, sel) {
  const out = [], old = sel.filter(d => senses[d.id]?.problem), known = sel.filter(d => senses[d.id]?.all);
  if (!known.length && !old.length) return [el('section', { className: 'card empty' }, el('p', { className: 'dim' }, 'Asking the devices…'))];
  for (const [id, name, mine, help] of SENSES) {
    const has = known.filter(d => senses[d.id].all.some(mine)); if (!has.length) continue;
    const by = groupsOf(all.filter(m => m.def.uses == id)), no = known.filter(d => !has.includes(d));
    const lines = () => has.flatMap(d => {
      const l = (senses[d.id]?.all || []).filter(mine), one = (n, say, more, s) => el('div', { className: 'sense' }, el('span', {}, el('b', {}, n), more ? el('small', {}, more) : null), el('span', {}, say), s?.id == 'light' && s.unit ? meter(s.value, byDark(d) ? val(d, 'night.dark') : 0) : null);
      if (sel.length == 1) return l.map(s => one(l.length > 1 || s.name != name ? s.name : 'Now', s.say, s.more, s));
      const top = id == 'heat' ? l.reduce((a, b) => b.value > a.value ? b : a) : l[0]; if (!top) return [];
      return [one(nameOf(d), top.say, [top.more, ...l.filter(s => s != top || id == 'heat' && l.length > 1).map(s => s.name + ' ' + s.say)].filter(Boolean).join(' · '), top)];
    });
    out.push(el('section', { className: 'part' }, el('header', {}, el('h2', {}, name), help ? el('small', {}, help) : null), el('div', { className: 'card' }, alive(lines), by.length ? el('div', { className: 'by' }, 'Used by', ...by.map(([g, n]) => el('button', { className: 'link', onclick: () => { tab = g; draw(); scrollTo(0, 0) } }, n))) : null),
      no.length && ['light', 'motion', 'battery'].includes(id) ? el('small', { className: 'foot' }, (no.length < 5 ? list(no.map(nameOf)) : plural(no.length, 'device')) + (no.length == 1 ? ' has' : ' have') + ' none that Igor can read.') : null));
  }
  if (old.length) out.push(el('p', { className: 'dim' }, 'No readings from ' + list(old.map(nameOf)) + '. ' + (old.some(d => d.newer) ? 'They come with the update.' : 'Not reached just now.')));
  return out;
}
// what night mode does, and when, in words
function night(sel) {
  const has = sel.filter(d => d.all.has('night.by')); if (!has.length) return null;
  const dark = has.filter(byDark), d = dark[0] || has[0], many = sel.length > 1;
  const least = d.all.has('night.dark') ? val(d, 'night.dark') : 3, long = val(d, 'night.dark.for') ?? 45, off = val(d, 'night.light.for') ?? long, one = dark.every(x => val(x, 'night.dark') == least && val(x, 'night.dark.for') == long && (val(x, 'night.light.for') ?? long) == off);
  const span = (k, s) => s ? ' for ' + say(d.all.get(k) || { kind: 'range', unit: 's' }, s) : '';
  const does = [], v = k => d.all.has(k) ? val(d, k) : undefined;
  if (v('night.bright') !== undefined) does.push('the screen goes to ' + v('night.bright') + '%' + (v('night.red') ? ' in warm colors' : ''));
  if (v('night.saver') && v('night.saver') != 'same') does.push(v('night.saver') == 'dark' ? 'the screensaver turns the screen off' : 'the screensaver changes to “' + say(d.all.get('night.saver'), v('night.saver')) + '”');
  if (v('lights.night') !== undefined) does.push('the lights go to ' + v('lights.night') + '%');
  if (v('night.volume') < 100) does.push('nothing but alarms is louder than ' + v('night.volume') + '%');
  if (v('night.quiet')) does.push('clicks and chimes stop'); if (v('night.calls')) does.push('calls and announcements stay out');
  const hand = has.every(x => val(x, 'night.by') == 'hand');
  return el('section', { className: 'card how', 'aria-label': 'How night mode works' },
    hand ? el('section', {}, el('h2', {}, 'Only by hand'), el('p', {}, 'Night mode stays as you leave it. Turn it on and off with the “Night mode” switch in Home Assistant', d.all.has('night.bright') ? ' or on the device’s own screen.' : '.')) : null,
    dark.length ? el('section', {}, el('h2', {}, 'When the room is dark'),
      one ? el('p', {}, 'Night mode turns on once the light has stayed at ', el('b', {}, lux(least) + (least ? ' or less' : ' (no light at all)')), span('night.dark.for', long) + '. It turns off once the light has stayed above ', el('b', {}, lux(dawn(least))), span('night.light.for', off) + '.') : el('p', {}, 'Night mode turns on once the light has stayed at or below the level you set for each device, and off once it is well above it again.'),
      alive(() => dark.map(x => {
        const s = sense(x, 'light'), k = senses[x.id]?.dark, n = val(x, 'night.dark'), same_ = k && k.below == n && !(fresh[x.id] && 'night.by' in fresh[x.id]);
        const what = !s ? senses[x.id]?.problem ? 'No reading' : 'Asking…' : !same_ ? (Math.round(s.value * 10) / 10 <= n ? 'That counts as dark' : s.value > dawn(n) ? 'That counts as light' : 'In between: it stays as it is') : k.turns ? (k.is ? 'Light again, off in ' : 'Dark, on in ') + k.turns + ' s' : (k.is ? 'Dark' : 'Not dark') + ', night mode is ' + (senses[x.id].night ? 'on' : 'off');
        return el('div', { className: 'sense' }, el('span', {}, el('b', {}, many ? nameOf(x) : 'Now'), el('small', {}, what)), el('span', {}, s ? s.say : ''), s?.unit ? meter(s.value, n) : null);
      })),
      el('small', {}, 'The dark part of the bar is what counts as dark. '), dark.length == 1 ? el('button', { className: 'link', style: 'justify-self:start', onclick: () => { const s = sense(d, 'light'); if (s?.unit) set([d], 'night.dark', s.value < .05 ? 0 : s.value < .4 ? .5 : Math.min(50, Math.ceil(s.value + .3))) } }, 'Count the light as it is now as dark') : null) : null,
    el('section', {}, el('h2', {}, 'What changes at night'), el('p', {}, does.length ? (t => t[0].toUpperCase() + t.slice(1))(list(does)) + '.' : 'Nothing yet: choose it below.'), many ? el('small', {}, 'On ' + nameOf(d) + '.') : null));
}

// A device gets what it needs, one part after the other, until it has the newest version.
async function renew(d) {
  for (let n = 0, more = true; more && n < 3; n++) more = await bring(d, () => post('api/update/' + encodeURIComponent(d.id), {}), true);
}
async function system(d, f) { await bring(d, () => fetch('api/system/' + encodeURIComponent(d.id), { method: 'POST', headers: { 'X-Igor': '1', 'Content-Type': 'application/octet-stream' }, body: f })) }
// It answers whether there is another part to come.
async function bring(d, send, ours) {
  const tell = (t, bad) => { ups[d.id] = { said: t, bad }; draw() }, was = d.is.version, sys = d.is.update.system; let steady = 0;
  const well = async v => { delete ups[d.id]; said = nameOf(d) + ' now has Igor ' + v + (sysOf(d) ? ' and Igor OS ' + sysOf(d) : '') + '.'; await load(); return false };
  tell('Sending the update…'); let r; try { r = await send() } catch { r = null }
  if (!r || !r.ok) { tell(r ? 'Not updated: ' + (await r.text()).trim() : 'The panel does not answer.', true); return false }
  const got = ours ? await r.json() : null;
  tell(got?.kind == 'system' ? 'Installing Igor OS ' + osName(got.version) + '. The device restarts…' : 'Starting the update…');
  for (let i = 0; i < 100; i++) {
    await wait(3e3); let j = null; try { const q = await fetch('api/device/' + encodeURIComponent(d.id)); if (q.ok) j = await q.json() } catch { }
    if (!j) { steady = 0; continue }
    const s = j.is.update.said || '';
    if (s.startsWith('failed')) { tell('Not updated: ' + (s.replace(/^failed\s*/, '') || 'it went back to the version before'), true); await load(); return false }
    const there = !got ? j.is.version != was || j.is.update.system != sys || i > 10 : got.kind == 'system' ? j.is.update.system == got.version : j.is.version == got.version;
    // Some devices settle a new system by themselves, and what was said before is gone with the restart. Before
    // another part goes there, they get the time to go back.
    if (there && (s.startsWith('done') || !s && got?.kind != 'program' && (!got || j.is.update.system != sys) && ++steady >= (j.newer && ours ? 90 : 10))) {
      if (ours && j.newer) { d.is.version = j.is.version; d.is.update.system = j.is.update.system; return true }
      d.is.update.system = j.is.update.system; return well(j.is.version);
    }
    if (there) tell('Started, checking that it stays up…');
  }
  tell('It has not said how the update went.', true); return false;
}

/* devices that wait to be added */
async function find() { try { const r = await fetch('api/new'); if (!r.ok) return; const j = await r.json(); near = j.new || []; rooms = j.rooms || []; draw() } catch { } }
// One that belonged to a Home Assistant before may want to see that somebody is there: proving is what it needs, by device.
const proving = {};
async function joined(n, room, more = {}) {
  const had = devs.map(d => d.id); adding = n.id; said = ''; draw(); let r; try { r = await post('api/add', { id: n.id, room, ...more }) } catch { r = null }
  if (r && r.status == 423) { proving[n.id] = { ...await r.json(), room }; adding = ''; draw(); $('code-' + n.id)?.focus(); if (proving[n.id].needs == 'button') holding(n, room); return }
  delete proving[n.id]; adding = ''; said = r && r.ok ? n.name + ' was added.' : r ? await r.text() : 'The panel does not answer.'; if (r && r.ok) near = near.filter(x => x.id != n.id); draw();
  if (r && r.ok) { await wait(4e3); await load(); const l = devs.filter(d => d.is && !had.includes(d.id)); if (l.length && devs.length > 1) { atHouse = false; on = new Set(l.map(d => d.id)); said = n.name + ' was added. “Use house settings” in the list sets it like the others.'; draw() } find() }
}
async function holding(n, room) {
  while (proving[n.id]?.needs == 'button') {
    await wait(1500); let j = null; try { const r = await fetch('api/mine/' + encodeURIComponent(n.id)); if (r.ok) j = await r.json() } catch { }
    if (!proving[n.id] || !j || j.state == 'waiting') continue;
    delete proving[n.id]; if (j.state == 'done') return joined(n, room, { held: true });
    said = 'No button was held on ' + n.name + '. Add it again to try once more.'; draw();
  }
}
function proof(n) {
  const q = proving[n.id], stop = el('button', { type: 'button', className: 'soft', onclick: () => { delete proving[n.id]; draw() } }, 'Cancel');
  if (q.needs == 'button') return el('div', { className: 'proof', role: 'status' }, el('p', {}, el('b', {}, 'Hold any button on it for 5 seconds.')), el('small', {}, 'Its lights show that it waits. It belonged to a Home Assistant before, and this shows that it is yours. Its settings stay.'), el('div', { className: 'addto' }, stop));
  const code = el('input', { type: 'text', id: 'code-' + n.id, inputMode: 'numeric', autocomplete: 'off', maxLength: 7, required: true, placeholder: '123 456', 'aria-label': 'Access code of ' + n.name });
  return el('form', { className: 'proof', onsubmit: e => { e.preventDefault(); joined(n, q.room, { code: code.value.replace(/\D/g, '') }) } }, el('p', {}, el('b', {}, 'Type the code on its screen.')), el('small', {}, 'It is under Settings, About, as Access code. It belonged to a Home Assistant before, and this shows that it is yours. Its settings stay.'), q.why ? el('p', { className: 'bad', role: 'alert' }, q.why) : null, el('div', { className: 'addto' }, code, el('button', { className: 'go', disabled: !!adding }, adding == n.id ? 'Adding…' : 'Add'), stop));
}
function waiting() {
  return near.length ? el('section', { className: 'card note', 'aria-label': 'New devices' }, el('div', { className: 'top' }, el('h2', {}, 'New on your network')), ...near.map(n => {
    const at = el('select', { id: 'room-' + n.id, 'aria-label': 'Room for ' + n.name }, el('option', { value: '' }, 'No room'), ...rooms.map(r => el('option', { value: r.id }, r.name)));
    return el('div', { className: 'dev new' }, el('b', {}, n.name), el('small', {}, n.model), proving[n.id] ? proof(n) : el('div', { className: 'addto' }, at, el('button', { className: 'go', disabled: !!adding, onclick: () => joined(n, at.value) }, adding == n.id ? 'Adding…' : 'Add')));
  })) : null;
}

/* photos and the weather come through this app; a device from before that has somebody sign it in once */
let signing = '';
async function signIn(d) {
  const w = window.open('', '_blank'), i = d.id; // at once, or the browser takes it for an advertisement
  const house = devs.find(x => x.is?.signed && x.is.house)?.is.house || (location.pathname.includes('/api/hassio_ingress/') ? location.origin : 'http://homeassistant.local:8123');
  signing = i; said = ''; draw(); let r; try { r = await post('api/signin/' + encodeURIComponent(i), { url: house }) } catch { r = null }
  const to = r && r.ok ? await r.text() : '';
  if (!w || !/^https?:/.test(to)) { w?.close(); signing = ''; said = !w ? 'The browser did not open the page to sign in. Allow this page to open windows, and try again.' : r ? 'Not signed in: ' + await r.text().catch(() => 'try again') : 'The panel does not answer.'; draw(); return }
  w.opener = null; w.location.href = to;
  for (let n = 0; n < 100 && signing == i; n++) {
    await wait(3e3); let j = null; try { const q = await fetch('api/device/' + encodeURIComponent(i)); if (q.ok) j = await q.json() } catch { }
    if (j?.is.signed) { signing = ''; said = nameOf(d) + ' is signed in.'; await load(); return }
  }
  if (signing == i) { signing = ''; draw() }
}
const old = d => d.is.through === undefined; // it is from before devices asked through this app
const unsigned = sel => sel.filter(d => d.is.screen && !d.is.signed && old(d)).map(d => el('div', { className: 'card note signin' }, el('div', {}, el('b', {}, nameOf(d) + ' is not signed in to Home Assistant'), el('small', {}, signing == d.id ? 'Sign in on the page that opened. This one notices by itself.' : 'It shows your photos, your calendars and the weather once somebody signs it in.')), el('button', { className: 'go', id: 'sign-' + d.id, onclick: () => signIn(d) }, 'Sign in')));

/* bringing a device into line with the others */
// What belongs to a place, or lets it hear and see: offered, but not chosen beforehand.
const PLACE = ['voice.mute', 'camera.on', 'sound.level', 'look.turn'];
const HOLDERS = [['screen', 'most with a screen', d => d.is.screen], ['ring', 'most with a light ring', d => d.all.has('lights.on')]];
// What devices would get from others: as most of those have it, or as the only one does. split counts what they do not agree on.
function differences(to, from) {
  const by = new Map; let split = 0;
  for (const k of new Set(to.flatMap(d => [...d.all.keys()]))) {
    const have = from.filter(d => d.all.has(k)), n = new Map; if (!have.length || have[0].all.get(k).own) continue;
    for (const d of have) n.set(val(d, k), (n.get(val(d, k)) || 0) + 1);
    const [want, times] = [...n].sort((a, b) => b[1] - a[1])[0], ref = have.find(d => val(d, k) === want && shown(d, k));
    const can = d => { const s = d.all.get(k); return s && s.kind == ref.all.get(k).kind && val(d, k) !== want && (!['choice', 'many'].includes(s.kind) || String(want).split(s.kind == 'many' ? ',' : '\0').every(v => v === '' || (s.options || []).some(o => o.Value == v))) };
    if (!ref) continue;
    const l = to.filter(can); if (!l.length) continue;
    if (times * 2 <= have.length && have.length > 1) { split++; continue }
    by.set(k, { key: k, def: ref.all.get(k), want, on: l });
  }
  const at = k => { const i = order.indexOf(k); return i < 0 ? 1e3 : i };
  return { list: [...by.values()].sort((a, b) => pages.indexOf(a.def.leaf) - pages.indexOf(b.def.leaf) || at(a.key) - at(b.key)), split };
}
function compare() {
  atHouse = false;
  const all = devs.filter(d => d.is), sel = chosen(), some = sel.length && sel.length < all.length, not = new Set(PLACE);
  const rest = l => all.filter(d => !l.includes(d));
  // With every device chosen, begin with the one that is the odd one out.
  let to = some ? sel : [all.map(d => [d, differences([d], rest([d])).list.length]).sort((a, b) => b[1] - a[1])[0][0]], as = 'most';
  const box = el('div', { className: 'diff' }), go = el('button', { className: 'go' }), whom = el('select', { id: 'match-to', 'aria-label': 'Which device to change', onchange: e => { to = e.target.value ? all.filter(d => d.id == e.target.value) : sel; not.clear(); PLACE.forEach(k => not.add(k)); show() } },
    some && sel.length > 1 ? el('option', { value: '', selected: true }, 'The ' + sel.length + ' chosen devices') : null, ...all.map(d => el('option', { value: d.id, selected: to.length == 1 && to[0] == d }, nameOf(d))));
  const like = el('select', { id: 'match-as', 'aria-label': 'Which devices to go by', onchange: e => { as = e.target.value; show() } });
  let now_ = [];
  const count = () => { const n = now_.filter(x => !not.has(x.key)).length; go.disabled = !n; go.textContent = n ? 'Take over ' + plural(n, 'setting') : 'Take over' };
  function show() {
    const others = rest(to), kinds = HOLDERS.filter(k => to.every(k[2]) && others.filter(k[2]).length > 1 && !others.every(k[2]));
    if (as != 'most' && !kinds.some(k => k[0] == as) && !others.some(d => d.id == as)) as = 'most';
    like.replaceChildren(...(others.length > 1 ? [['most', 'most of the others'], ...kinds] : []).map(([v, n]) => el('option', { value: v, selected: v == as }, n)), ...others.map(d => el('option', { value: d.id, selected: d.id == as || others.length == 1 }, nameOf(d))));
    const from = as == 'most' ? others : kinds.find(k => k[0] == as) ? others.filter(kinds.find(k => k[0] == as)[2]) : others.filter(d => d.id == as), { list: l, split } = differences(to, from);
    now_ = l; const out = []; let page = '';
    for (const x of l) {
      if (x.def.page != page) out.push(el('h3', {}, page = x.def.page));
      const was = [...new Set(x.on.map(d => say(d.all.get(x.key), val(d, x.key))))];
      out.push(el('label', {}, el('input', { type: 'checkbox', id: 'm-' + x.key, checked: !not.has(x.key), onchange: e => { e.target.checked ? not.delete(x.key) : not.add(x.key); count() } }),
        el('b', {}, x.def.name), el('span', { className: 'was' }, was.join(', ')), el('span', { 'aria-label': 'becomes' }, '→'), el('span', {}, say(x.def, x.want))));
    }
    if (!l.length) out.push(el('p', { className: 'dim' }, (to.length == 1 ? nameOf(to[0]) + ' has' : 'They have') + ' the same settings already, as far as the hardware is the same.'));
    if (split) out.push(el('small', {}, 'The others do not agree on ' + plural(split, 'more setting') + '. Choose one device above to see how it has them.'));
    if (l.some(x => PLACE.includes(x.key))) out.push(el('small', {}, 'What depends on the place, such as the volume or a microphone that is off, is not ticked beforehand.'));
    box.replaceChildren(...out); count();
  }
  show();
  const d = dialog(true, el('form', {
    onsubmit: e => {
      e.preventDefault(); on = new Set(to.map(t => t.id)); let page = '';
      for (const x of now_) if (!not.has(x.key)) for (const t of x.on) { const f = fresh[t.id] ||= {}; x.want === now(t, x.key) ? delete f[x.key] : f[x.key] = x.want; if (!Object.keys(f).length) delete fresh[t.id]; page ||= x.def.leaf }
      if (page) tab = page; said = ''; d.close(); draw();
    }
  }, el('h2', {}, 'Compare devices'), el('p', { className: 'line match' }, 'Make', whom, 'like', like), box,
    el('div', { className: 'end' }, el('button', { type: 'button', onclick: () => d.close() }, 'Close'), go)));
}

/* all of it */
function draw() {
  tip(null); lives = []; const at = document.activeElement?.id, all = merged(), sel = chosen(), groups = [], y = scrollY, box = document.querySelector('.list')?.scrollTop;
  for (const m of all) if (m.see && !groups.some(g => g.id == m.def.leaf)) groups.push({ id: m.def.leaf, name: m.def.page });
  for (const id of ['sensors', 'about', ...(sel.some(d => d.is.wifi || d.behind) ? ['wifi'] : [])]) if (sel.length && !atHouse && !groups.some(g => g.id == id)) groups.push({ id, name: book_.find(p => p.id == id)?.name || id });
  groups.sort((a, b) => pages.indexOf(a.id) - pages.indexOf(b.id));
  if (!groups.some(g => g.id == tab)) tab = groups[0]?.id || '';
  const quest = $('seek').value.trim();
  $('side').replaceChildren(...side()); if (box) document.querySelector('.list').scrollTop = box;
  if (!devs.length && !looked) $('main').replaceChildren();
  else if (!devs.length) $('main').replaceChildren(el('section', { className: 'card empty' }, el('h2', {}, 'No devices yet'), el('p', { className: 'dim' }, 'Put Igor on a device and connect it to your Wi-Fi. It then shows up here by itself, ready to be added.')));
  else if (quest) $('main').replaceChildren(...found(quest, all, sel, groups));
  else if (!sel.length) $('main').replaceChildren(el('section', { className: 'card empty' }, el('h2', {}, 'Choose one or more devices'), el('p', { className: 'dim' }, 'What you change is set on every device you choose.')));
  else {
    const bar = document.querySelector('nav')?.scrollLeft || 0;
    $('main').replaceChildren(
      el('div', { className: 'who' }, el('b', {}, editing(sel)), sel.length > 1 ? el('span', { className: 'dim' }, sel.length < 7 ? list(sel.map(nameOf)) : '') : null),
      ...(atHouse ? [houseHead()] : []),
      el('nav', { 'aria-label': 'Settings' }, ...groups.map(g => { const n = all.filter(m => m.def.leaf == g.id && m.new).length; return el('button', { 'aria-current': String(g.id == tab), 'data-tip': lines[g.id] || '', onclick: () => { tab = g.id; draw() } }, g.name, n ? el('i', {}, n) : null) })),
      lines[tab] ? el('p', { className: 'dim line' }, lines[tab] + '.') : '',
      ...(!atHouse && ['screensaver', 'home', 'about'].includes(tab) ? unsigned(sel) : []),
      ...(atHouse ? [] : tab == 'night' ? [night(sel)].filter(Boolean) : []),
      ...(tab == 'sensors' ? sensors(all, sel) : leaf(all, sel)),
      ...(tab == 'battery' && !atHouse ? plugs(sel) : []),
      ...(tab == 'sound' ? [ownSounds()].filter(Boolean) : []));
    const n = document.querySelector('nav'), c = n.querySelector('[aria-current=true]'); n.scrollLeft = bar;
    if (c && (c.offsetLeft - n.offsetLeft < bar || c.offsetLeft + c.offsetWidth - n.offsetLeft > bar + n.clientWidth)) n.scrollLeft = c.offsetLeft - n.offsetLeft - 40;
  }
  view(all, sel, quest); quest ? sensing++ : measure(); onAir(quest ? [] : sel);
  const n = all.filter(m => m.new).length, to = devs.filter(d => fresh[d.id]);
  $('bar').hidden = !n && !said || !$('panels').hidden || !$('words').hidden; $('said').textContent = said || plural(n, 'change') + ' for ' + (to.length == 1 ? nameOf(to[0]) : plural(to.length, 'device'));
  for (const b of ['drop', 'go']) $(b).hidden = !n; $('go').disabled = busy; $('go').textContent = busy ? 'Applying…' : 'Apply';
  $('undo').hidden = !undoing || said != undoing.said;
  if (at && at != document.activeElement?.id) $(at)?.focus({ preventScroll: true }); scrollTo(0, y);
}
$('drop').onclick = () => { fresh = {}; said = ''; draw() };
$('again').onclick = () => { said = ''; stamp = Date.now(); seen = null; load(); find() };
$('go').onclick = async () => {
  busy = true; draw(); const sent = structuredClone(fresh); let r;
  try { r = await post('api/apply', { devices: sent }) } catch { r = null } busy = false;
  if (!r || !r.ok) { said = r ? await r.text() : 'The panel does not answer.'; draw(); return }
  const got = await r.json(), bad = []; let ok = 0;
  for (const id in sent) {
    const g = got[id] || {}, d = devs.find(x => x.id == id); if (g.problem) { bad.push(nameOf(d) + ': ' + g.problem); continue }
    const no = Object.keys(g.bad || {}); if (no.length) bad.push(nameOf(d) + ': ' + Object.values(g.bad).join(', ')); else ok++;
    for (const k in sent[id]) if (!no.includes(k)) { if (fresh[id]) delete fresh[id][k]; const s = d?.all.get(k); if (s) s.value = sent[id][k] } // until they are asked again if (fresh[id] && !Object.keys(fresh[id]).length) delete fresh[id];
  }
  said = [ok ? 'Saved on ' + plural(ok, 'device') + '.' : '', ...bad.map(t => t + '.')].filter(Boolean).join(' '); stamp = Date.now(); seen = null; await load();
  if (!bad.length) { const t = said; setTimeout(() => { if (said == t) { said = ''; draw() } }, 5e3) }
};
addEventListener('DOMContentLoaded', () => { load(); find() }); // once all of the scripts are there
