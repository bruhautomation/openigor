'use strict';
/* The panels the screens show, and their editor. A panel is a layout: pages with parts, each at a place of
   its own on a page of 1280 by 800. The page of the same name that ends in " tall" is for a screen held upright: the
   same units, stretched with the glass. */
let book = null, ed = null; // what there is; the panel being edited

const PICK = {
  move: ['light', 'fan', 'media_player', 'cover', 'climate'], flip: ['switch', 'input_boolean', 'light', 'fan'], run: ['scene', 'script'],
  show: ['sensor', 'binary_sensor', 'switch', 'light', 'fan', 'media_player', 'cover', 'climate', 'lock', 'weather', 'input_number', 'number', 'select', 'input_select', 'input_boolean', 'timer', 'counter', 'sun', 'alarm_control_panel', 'input_text', 'input_datetime', 'humidifier', 'vacuum', 'water_heater', 'scene', 'script', 'calendar', 'text', 'date', 'time', 'datetime', 'valve', 'siren', 'lawn_mower', 'button', 'input_button', 'remote', 'todo', 'schedule'],
};
const KIND = { light: 'Lights', switch: 'Switches', scene: 'Scenes', script: 'Scripts', climate: 'Climate', media_player: 'Media', sensor: 'Sensors', binary_sensor: 'Sensors', cover: 'Covers', fan: 'Fans', lock: 'Locks', camera: 'Cameras', calendar: 'Calendars', weather: 'Weather', input_boolean: 'Switches', button: 'Buttons', input_button: 'Buttons', alarm_control_panel: 'Alarm', remote: 'Remotes' };
// what a part is called, how large it starts, and what it can be told
const PARTS = {
  key: ['Button', 260, 130, ['press', 'name', 'sub', 'icon', 'main', 'color', 'size', 'lamp']],
  fader: ['Slider', 165, 446, [['of', 'move', 12], 'name', 'page', 'step']],
  dial: ['Dial', 300, 330, [['of', 'move', 1], 'name', 'step']],
  switches: ['Switches', 360, 260, [['of', 'flip', 6, 'names']]],
  blind: ['Blind', 423, 250, [['of', ['cover'], 1], 'name', 'step']],
  slide: ['Lock or alarm', 423, 170, [['of', ['lock', 'alarm_control_panel'], 1], 'name']],
  thermostats: ['Thermostat', 400, 542, [['of', ['climate'], 3, 'names']]],
  media: ['Music player', 560, 300, [['of', ['media_player'], 1], 'name', 'step']],
  weather: ['Weather', 560, 320, [['of', ['weather'], 1], 'name', ['days', 'Days shown', 0, 7]]],
  calendar: ['Calendar', 460, 420, [['of', ['calendar'], 8, 'names'], 'name', ['days', 'Days ahead', 1, 31]]],
  whites: ['White tones', 719, 84, [['of', ['light'], 12]]],
  cameras: ['Cameras', 742, 542, [['of', ['camera'], 8, 'names']]],
  chart: ['Chart', 742, 542, []],
  header: ['Title and clock', 1164, 76, ['name', 'date']],
  text: ['Text', 395, 48, ['text', ['size', 'Size', 8, 200], 'bold', 'align', ['lines', 'Lines', 1, 12], 'color']],
  icon: ['Icon', 64, 64, ['icon', 'color']],
  box: ['Box', 420, 220, [['round', 'Corners', 0, 200], 'look', 'color', 'watch']],
  circle: ['Circle', 200, 200, ['look', 'color', 'watch']],
  line: ['Line', 300, 20, [['wide', 'Thickness', 1, 40], 'color', 'watch']],
  arc: ['Arc', 200, 200, [['wide', 'Thickness', 1, 60], 'color', 'watch']],
  path: ['Drawing', 100, 100, ['color', 'watch']],
};
const LEAST = { key: [150, 90], fader: [110, 260], dial: [200, 200], switches: [240, 150], blind: [280, 170], slide: [280, 110], thermostats: [340, 480], media: [340, 170], weather: [260, 170], calendar: [260, 170], cameras: [320, 220], text: [120, 32] };
const TONES = { text: 'Text', quiet: 'Quiet text', accent: 'Accent', main: 'Main', key: 'Button', key_low: 'Button, pressed', plate: 'Background', hole: 'Sunken', light_edge: 'Light edge', dark_edge: 'Dark edge', good: 'Good', bad: 'Bad', heat: 'Heat', cool: 'Cool', cap: 'Knob', main_text: 'Text on main', hole_text: 'Text in sunken' };
const DO = {
  toggle: ['Turn on or off', ['switch', 'input_boolean', 'light', 'fan', 'media_player']], on: ['Turn on', ['switch', 'input_boolean', 'light', 'fan', 'media_player']], off: ['Turn off', ['switch', 'input_boolean', 'light', 'fan', 'media_player']],
  play_pause: ['Play or pause', ['media_player']], next: ['Next track', ['media_player']], previous: ['Track before', ['media_player']], stop: ['Stop', ['media_player', 'cover']], volume_up: ['Louder', ['media_player']], volume_down: ['Quieter', ['media_player']], source: ['Choose a source', ['media_player'], 'Name of the source'],
  open: ['Open', ['cover']], close: ['Close', ['cover']], press: ['Press', ['button', 'input_button']], lock: ['Lock', ['lock']], arm: ['Turn the alarm on', ['alarm_control_panel'], 'home, away or night'], send: ['Send a command', ['remote'], 'The command'],
};
const LOOKS_ = { '': 'As the layout says', auto: 'By the time of day', gray: 'Gray', day: 'Day', evening: 'Evening', night: 'Night', medium: 'Medium', dark: 'Dark' };
const dom = id => String(id).split('.')[0];
const arr = v => v == null || v === '' ? [] : Array.isArray(v) ? v : [v];
const thing = id => book.by.get(id);
const called = (id, room) => { const t = thing(id); let n = t ? t.name : id; const r = room ?? ed?.doc.room ?? ''; if (r && n.toLowerCase().startsWith(r.toLowerCase() + ' ')) n = n.slice(r.length + 1); return n[0].toUpperCase() + n.slice(1) };
const ask = async (what, q) => { let r; try { r = await post('api/panels/' + what, q) } catch { throw { why: 'The panel does not answer.' } } if (r.ok) return r; let e; try { e = await r.json() } catch { e = { why: r.statusText } } throw e };

/* which of the two is open */
function turn(to) {
  const p = to == 'panels', w = to == 'words'; for (const [i, on] of [['t-set', !p && !w], ['t-pan', p], ['t-word', w]]) $(i).setAttribute('aria-selected', String(on));
  $('all').hidden = p || w; $('panels').hidden = !p; $('words').hidden = !w; $('sub').hidden = p || w; $('again').hidden = p || w;
  if (p) { $('bar').hidden = true; run++; seen = null; shelf() } else if (w) { $('bar').hidden = true; wordsOpen() } else draw();
}
$('t-set').onclick = () => leave() && turn('settings'); $('t-pan').onclick = () => $('panels').hidden && turn('panels'); $('t-word').onclick = () => $('words').hidden && leave() && turn('words');
const dirty = () => ed && ed.at != ed.saved;
function leave() { if (!dirty() || leave.sure) { leave.sure = false; ed = null; return true } note('This panel has changes that are not saved. Save them, or select it again to leave them behind.', true); leave.sure = true; setTimeout(() => leave.sure = false, 6e3); return false }
addEventListener('beforeunload', e => { if (dirty()) e.preventDefault() });

function reshelve() { if (!$('panels').hidden && !ed && !$('card').open) shelf() } // the devices are known now

/* the shelf: every panel, and which screen shows which */
async function shelf() {
  ed = null; const box = $('panels'); if (!book) box.replaceChildren(el('p', { className: 'dim' }, 'Looking for panels…'));
  let r; try { r = await fetch('api/panels') } catch { r = null }
  if (!r || !r.ok) { box.replaceChildren(el('section', { className: 'card empty' }, el('h2', {}, 'Panels are not available'), el('p', { className: 'dim' }, 'Igor Hub cannot reach Home Assistant right now.'))); return }
  book = await r.json(); book.by = new Map(book.things.map(t => [t.id, t]));
  const glass = devs.filter(d => d.is?.screen), of = n => book.panels.find(p => p.used.includes(n));
  box.replaceChildren(...[
    el('div', { className: 'line' }, el('div', {}, el('h2', { style: 'font-size:1.15rem' }, 'Panels'), el('p', { className: 'dim' }, 'A panel is the pages a screen shows for a room. Several screens can share one.')), el('button', { className: 'go', onclick: fresh_ }, 'New panel')),
    glass.length ? el('section', { className: 'card on-screens', 'aria-label': 'Screens' }, ...glass.map(d => el('div', { className: 'line' }, el('label', { htmlFor: 'g-' + d.id }, nameOf(d), d.room ? el('small', {}, '  ' + d.room) : null),
      el('select', { id: 'g-' + d.id, onchange: async e => { try { await ask('give', { id: e.target.value, node: d.is.node }); shelf() } catch (x) { alert_(x.why) } } }, el('option', { value: '' }, d.all.get('cast.at')?.value ? 'From BRUH Cast' : 'No panel'), ...book.panels.map(p => el('option', { value: p.id, selected: of(d.is.node) == p }, p.name)))))) : null,
    book.panels.length ? el('div', { className: 'pl' }, ...book.panels.map(p => {
      const i = el('img', { alt: 'The first page of ' + p.name, onclick: () => edit(p) }), on = glass.filter(d => p.used.includes(d.is.node));
      ask('picture', { doc: p.doc, page: 1, w: 640, h: 400 }).then(async r => i.src = URL.createObjectURL(await r.blob())).catch(() => { });
      return el('section', { className: 'card' }, i, el('div', { className: 'line' }, el('div', {}, el('b', {}, p.name), el('small', {}, on.length ? 'On ' + list(on.map(nameOf)) : 'On no screen')), el('button', { onclick: () => edit(p) }, 'Edit')));
    })) : el('section', { className: 'card empty', style: 'margin-top:1rem' }, el('h2', {}, 'No panels yet'), el('p', { className: 'dim' }, 'Choose New panel and a room: it starts with what is in that room, and you change the rest.'))].filter(Boolean));
}
function dialog(big, ...c) { const d = $('card'); d.className = big ? 'big' : ''; d.replaceChildren(...c); d.showModal(); return d }
function alert_(t) { const d = dialog(false, el('form', { onsubmit: e => { e.preventDefault(); d.close() } }, el('p', {}, t), el('div', { className: 'end' }, el('button', { className: 'go' }, 'OK')))) }
function fresh_() {
  const names = [...new Set(book.things.map(t => t.room).filter(Boolean))].sort(), bad = el('p', { className: 'bad', role: 'alert' });
  const room = el('select', { id: 'nr', onchange: () => { if (!name.dataset.own) name.value = room.value } }, el('option', { value: '' }, 'No room'), ...names.map(r => el('option', { value: r }, r)));
  const name = el('input', { type: 'text', id: 'nn', maxLength: 40, required: true, oninput: () => name.dataset.own = 1 });
  const how = el('select', { id: 'nh' }, el('option', { value: 'room' }, 'What is in the room'), el('option', { value: 'empty' }, 'An empty page'), ...book.panels.map(p => el('option', { value: p.id }, 'A copy of ' + p.name)), el('option', { value: 'text' }, 'A layout I paste, also from BRUH Cast'));
  const go = el('button', { className: 'go' }, 'Make it');
  const d = dialog(false, el('form', {
    onsubmit: async e => {
      e.preventDefault(); go.disabled = true;
      try {
        let doc; const h = how.value;
        if (h == 'room') doc = await (await ask('starter', { room: room.value })).json(); else if (h == 'empty' || h == 'text') doc = blank(name.value); else doc = structuredClone(book.panels.find(p => p.id == h).doc);
        if (room.value) doc.room = room.value;
        d.close(); edit({ id: '', name: name.value.trim(), theme: '', doc, used: [] }); if (h == 'text') asText();
      } catch (x) { bad.textContent = x.why; go.disabled = false }
    }
  }, el('h2', {}, 'New panel'), el('label', {}, 'Room', room), el('label', {}, 'Name', name), el('label', {}, 'Start with', how), bad, el('div', { className: 'end' }, el('button', { type: 'button', onclick: () => d.close() }, 'Cancel'), go)));
}
const blank = n => ({ pages: [{ name: 'Home', parts: [{ kind: 'header', at: [58, 14, 1164, 76], name: n, date: true }] }] });

/* the editor */
const tallOf = i => { const n = ed.doc.pages[i].name + ' tall'; return ed.doc.pages.findIndex(p => p.name == n) };
const isTall = p => / tall$/.test(p.name || '');
const page = () => ed.doc.pages[ed.page], parts_ = () => page().parts ||= [];
const size = () => isTall(page()) ? [800, 1280] : [1280, 800]; // of its picture
const grow = () => isTall(page()) && ed.doc.bar ? 698 / 632 : 1; // upright, the tabs leave more room above them
function edit(p) {
  const doc = structuredClone(p.doc); doc.pages.forEach((q, i) => q.name ||= 'Page ' + (i + 1));
  ed = { id: p.id, name: p.name, theme: p.theme || '', doc, undo: p.undo, page: 0, sel: [], past: [], at: 0, saved: p.id ? 0 : -1, url: '', word: '' };
  ed.past = [snap()]; frame(); paint_();
}
const snap = () => JSON.stringify([ed.name, ed.theme, ed.doc]);
function did(keep) { // after every change
  const s = snap(); if (s != ed.past[ed.at]) { if (ed.saved > ed.at) ed.saved = -1; ed.past.length = ed.at + 1; ed.past.push(s); if (ed.past.length > 200) { ed.past.shift(); ed.saved-- } ed.at = ed.past.length - 1 }
  note(''); frame(keep); paint_();
}
function step(n) { const to = ed.at + n; if (!(to in ed.past)) return; ed.at = to;[ed.name, ed.theme, ed.doc] = JSON.parse(ed.past[to]); ed.page = Math.min(ed.page, ed.doc.pages.length - 1); ed.sel = ed.sel.filter(i => i < parts_().length); frame(); paint_() }
function note(t, bad) { const n = $('ed-said'); if (n) { n.textContent = t; n.className = 'said' + (bad ? ' bad' : ' dim') } }

let drawing = 0, soon;
function paint_() { clearTimeout(soon); soon = setTimeout(paintNow, 180) }
async function paintNow() {
  if (!ed) return; const me = ++drawing, [w, h] = size();
  try {
    const b = await (await ask('picture', { doc: ed.doc, page: ed.page + 1, w, h })).blob(); if (me != drawing || !ed) return;
    if (ed.url) URL.revokeObjectURL(ed.url); ed.url = URL.createObjectURL(b); const i = $('ed-pic'); if (i) { i.src = ed.url; i.hidden = false }
    if ($('ed-said')?.dataset.draw) { note(''); delete $('ed-said').dataset.draw }
  } catch (x) { if (me == drawing && ed) { note(x.why, true); $('ed-said').dataset.draw = 1 } }
}
const iconB = (d, t, f, off) => el('button', { className: 'icon', title: t, 'aria-label': t, onclick: f, disabled: !!off }, icon(d));
function frame(keep) {
  const at = document.activeElement?.id, scroll = document.querySelector('.ed-side')?.scrollTop, y = scrollY, pg = ed.doc.pages, here = pg[ed.page];
  const base = isTall(here) ? Math.max(0, pg.findIndex(p => p.name + ' tall' == here.name)) : ed.page, tall = tallOf(base), [w, h] = size();
  const top = el('div', { className: 'ed-top' }, el('button', { onclick: () => leave() && shelf() }, '← Panels'),
    el('input', { type: 'text', id: 'ed-name', maxLength: 40, value: ed.name, 'aria-label': 'Name of the panel', onchange: e => { ed.name = e.target.value.trim() || ed.name; did() } }),
    el('select', { id: 'ed-look', 'aria-label': 'Look', title: 'Look', onchange: e => { ed.theme = e.target.value; did() } }, ...Object.entries(LOOKS_).map(([v, n]) => el('option', { value: v, selected: v == ed.theme }, n))),
    iconB('M9 7L4 12l5 5M4 12h11a5 5 0 0 1 0 10h-3', 'Undo', () => step(-1), !ed.at), iconB('M15 7l5 5-5 5M20 12H9a5 5 0 0 0 0 10h3', 'Redo', () => step(1), ed.at == ed.past.length - 1),
    el('span', { className: 'gap' }), el('button', { onclick: asText }, 'Edit as text'), ed.id ? el('button', { onclick: more }, 'More') : null, el('button', { className: 'go', id: 'ed-save', disabled: !dirty(), onclick: save }, dirty() ? 'Save' : 'Saved'));
  const tabs = el('div', { className: 'pages', role: 'group', 'aria-label': 'Pages' }, ...pg.map((p, i) => isTall(p) && pg.some(q => q.name + ' tall' == p.name) ? null : el('button', { 'aria-pressed': String(i == base), onclick: () => go(i) }, p.name)).filter(Boolean),
    el('button', { title: 'Another page', 'aria-label': 'Another page', disabled: pg.length > 15, onclick: () => { let n = 2; while (pg.some(p => p.name == 'Page ' + n)) n++; pg.push({ name: 'Page ' + n, parts: [{ kind: 'header', at: [58, 14, 1164, 76], name: 'Page ' + n, date: true }] }); ed.page = pg.length - 1; ed.sel = []; did() } }, '+'),
    el('span', { className: 'gap' }), el('button', { 'aria-pressed': String(!isTall(here)), onclick: () => go(base) }, 'Wide'),
    el('button', { 'aria-pressed': String(isTall(here)), title: tall < 0 ? 'Make a version of this page for a screen held upright' : '', disabled: tall < 0 && pg.length > 15, onclick: () => tall < 0 ? upright(base) : go(tall) }, tall < 0 ? '+ Upright' : 'Upright'));
  const stage = el('div', { className: 'board', id: 'stage', tabIndex: 0, 'aria-label': 'The page. Select a part to change it; arrow keys move it.', style: `aspect-ratio:${w}/${h}`, onpointerdown: e => { if (e.target == stage) { ed.sel = []; frame() } } }, el('img', { id: 'ed-pic', alt: '', hidden: !ed.url, ...(ed.url ? { src: ed.url } : {}) }));
  const pc = v => Array.isArray(v) ? Math.max(...v) : v, lo = v => Array.isArray(v) ? Math.min(...v) : v;
  if (ed.doc.bar) stage.append(el('div', { className: 'pt bar' + (ed.sel[0] == 'bar' ? ' on' : ''), title: 'Tabs', style: pos(isTall(here) ? [58, 712 / grow(), 1164, 72 / grow()] : [58, 645, 1164, 125]), onpointerdown: e => { e.stopPropagation(); ed.sel = ['bar']; frame() } }));
  parts_().forEach((p, i) => { const a = p.at || [0, 0, 100, 100], on = ed.sel.includes(i); stage.append(el('div', { className: 'pt' + (on ? ' on' : ''), 'data-i': i, title: title(p), style: pos([lo(a[0]), lo(a[1]), pc(a[2]), pc(a[3])]), onpointerdown: e => grab(e, i) }, ...(on && ed.sel.length == 1 && !a.some(Array.isArray) ? ['', 'e', 's'].map(c => el('i', { className: c, onpointerdown: e => grab(e, i, c || 'se') })) : []))) });
  const wide = w > h ? '100%' : 'min(100%, 27rem)';
  $('panels').replaceChildren(top, el('div', { className: 'ed' }, el('div', {}, tabs, el('div', { className: 'board-wrap', style: 'width:' + wide }, stage), el('p', { className: 'said dim', id: 'ed-said', role: 'status' }, keep || '')), el('div', { className: 'ed-side' }, ...inspector())));
  if (at) $(at)?.focus({ preventScroll: true }); if (scroll) document.querySelector('.ed-side').scrollTop = scroll; scrollTo(0, y);
}
const pos = a => `left:${a[0] / 12.8}%;top:${a[1] * grow() / 8}%;width:${a[2] / 12.8}%;height:${a[3] * grow() / 8}%`;
const title = p => (PARTS[p.kind]?.[0] || p.kind) + (p.name ? ': ' + p.name : p.text ? ': ' + p.text : arr(p.of)[0] ? ': ' + called(arr(p.of)[0]) : '');
function go(i) { ed.page = i; ed.sel = []; ed.url = ''; frame(); paint_() }
function upright(i) {
  const p = ed.doc.pages[i]; ed.doc.pages.push({ ...structuredClone(p), name: p.name + ' tall', parts: p.parts || [] }); ed.page = ed.doc.pages.length - 1; ed.sel = []; ed.url = ''; did('The upright version starts as this page, stretched. What you change here stays here.');
}

/* moving and sizing */
function grab(e, i, how) {
  if (e.button) return; e.stopPropagation(); e.preventDefault(); $('stage').focus({ preventScroll: true });
  if (e.shiftKey && !how) { ed.sel = ed.sel.includes(i) ? ed.sel.filter(x => x != i) : [...ed.sel.filter(x => x != 'bar'), i]; frame(); return }
  const was = ed.sel.includes(i); if (!was) { ed.sel = [i]; frame() }
  const st = $('stage'), box = st.getBoundingClientRect(), w = 1280, h = 800, k = w / box.width, l = h / box.height / grow(), ids = ed.sel.filter(x => x != 'bar'), from = ids.map(j => structuredClone(parts_()[j].at)), els = ids.map(j => st.querySelector(`[data-i="${j}"]`));
  const lines = { x: [58, w / 2, w - 58], y: [96, ed.doc.bar ? 632 : 760] }; parts_().forEach((p, j) => { if (ids.includes(j) || p.at.some(Array.isArray)) return; const [x, y, a, b] = p.at; lines.x.push(x, x + a, x + a / 2); lines.y.push(y, y + b, y + b / 2) });
  const main = from[ids.indexOf(i)], flat = main.map(v => Array.isArray(v) ? v[0] : v); let moved = false, dx = 0, dy = 0;
  const snapTo = (edges, on) => { let best = null; for (const v of edges) for (const o of on) { const d = o - v; if (Math.abs(d) < 7 && (!best || Math.abs(d) < Math.abs(best[0]))) best = [d, o] } return best };
  const move = m => {
    dx = (m.clientX - e.clientX) * k; dy = (m.clientY - e.clientY) * l; if (!moved && Math.hypot(m.clientX - e.clientX, m.clientY - e.clientY) < 4) return; moved = true;
    st.querySelectorAll('.guide').forEach(g => g.remove()); let gx, gy;
    if (!m.altKey) {
      gx = snapTo(how ? (how != 's' ? [flat[0] + flat[2] + dx] : []) : [flat[0] + dx, flat[0] + flat[2] + dx, flat[0] + flat[2] / 2 + dx], lines.x); gy = snapTo(how ? (how != 'e' ? [flat[1] + flat[3] + dy] : []) : [flat[1] + dy, flat[1] + flat[3] + dy, flat[1] + flat[3] / 2 + dy], lines.y);
      if (gx) { dx += gx[0]; st.append(el('div', { className: 'guide', style: `left:${gx[1] / w * 100}%;top:0;bottom:0;width:1px` })) } if (gy) { dy += gy[0]; st.append(el('div', { className: 'guide', style: `top:${gy[1] * grow() / 8}%;left:0;right:0;height:1px` })) }
    }
    dx = Math.round(dx); dy = Math.round(dy);
    ids.forEach((j, n) => {
      const a = from[n], add = (v, d) => Array.isArray(v) ? v.map(x => x + d) : v + d, s = els[n];
      const to = how ? [a[0], a[1], how == 's' ? a[2] : Math.max(20, a[2] + dx), how == 'e' ? a[3] : Math.max(20, a[3] + dy)] : [add(a[0], dx), add(a[1], dy), a[2], a[3]]; parts_()[j].at = to;
      const f = to.map(v => Array.isArray(v) ? Math.max(...v) : v); s.setAttribute('style', pos(f));
      if (!how && ed.url && a.every(v => !Array.isArray(v))) { s.classList.add('moving'); s.style.backgroundImage = `url(${ed.url})`; s.style.backgroundSize = box.width + 'px ' + box.height + 'px'; s.style.backgroundPosition = `${-a[0] / k}px ${-a[1] / l}px` }
    });
  };
  const up = () => { removeEventListener('pointermove', move); removeEventListener('pointerup', up); removeEventListener('pointercancel', up); st.querySelectorAll('.guide').forEach(g => g.remove()); if (moved) did(); else if (was && ids.length > 1) { ed.sel = [i]; frame() } };
  addEventListener('pointermove', move); addEventListener('pointerup', up); addEventListener('pointercancel', up);
}
let held = [];
addEventListener('keydown', e => {
  if (!ed || $('card').open || $('panels').hidden || /INPUT|SELECT|TEXTAREA/.test(document.activeElement?.tagName)) return;
  const c = e.ctrlKey || e.metaKey, k = e.key.toLowerCase(), ids = ed.sel.filter(x => x != 'bar'), l = parts_();
  const arrow = { arrowleft: [-1, 0], arrowright: [1, 0], arrowup: [0, -1], arrowdown: [0, 1] }[k];
  if (c && k == 'z') step(e.shiftKey ? 1 : -1); else if (c && k == 'y') step(1); else if (c && k == 's') save();
  else if (c && k == 'v' && held.length) add(held.map(p => structuredClone(p)), true);
  else if (!ids.length) return;
  else if (arrow) { for (const i of ids) l[i].at = l[i].at.map((v, j) => j > 1 ? v : Array.isArray(v) ? v.map(x => x + arrow[j] * (e.shiftKey ? 10 : 1)) : v + arrow[j] * (e.shiftKey ? 10 : 1)); did() }
  else if (k == 'delete' || k == 'backspace') gone(); else if (k == 'escape') { ed.sel = []; frame() } else if (c && k == 'c') { held = ids.map(i => structuredClone(l[i])); return } else if (c && k == 'd') add(ids.map(i => structuredClone(l[i])), true); else return;
  e.preventDefault();
});
function gone() { const s = ed.sel; page().parts = parts_().filter((_, i) => !s.includes(i)); ed.sel = []; did() }
// a new part goes where there is room, else on top in the middle
function add(ps, moved) {
  const l = parts_(), w = 1280, foot = ed.doc.bar ? 632 : 760, side = 58;
  if (moved) for (const p of ps) p.at = p.at.map((v, j) => j > 1 || Array.isArray(v) ? v : v + 24);
  else {
    const x0 = Math.min(...ps.map(p => p.at[0])), y0 = Math.min(...ps.map(p => p.at[1])); let bw = Math.max(...ps.map(p => p.at[0] + p.at[2])) - x0, bh = Math.max(...ps.map(p => p.at[1] + p.at[3])) - y0;
    if (ps.length == 1) { bw = ps[0].at[2] = Math.min(bw, w - 2 * side) }
    const full = l.filter(p => !p.at.some(Array.isArray)).map(p => p.at), free = (x, y) => full.every(a => x + bw <= a[0] || a[0] + a[2] <= x || y + bh <= a[1] || a[1] + a[3] <= y); let at = null;
    const least = ps.length == 1 && LEAST[ps[0].kind], look = () => { for (let y = 96; y + bh <= foot; y += 4) for (let x = side; x + bw <= w - side + 1; x += 6) if (free(x, y)) return [x, y] };
    at = look(); if (!at && least) for (const k of [.85, .7, .55, 0]) { // smaller, where that makes it fit
      const a = [bw, bh]; bw = Math.max(least[0], Math.round(ps[0].at[2] * k)); bh = Math.max(least[1], Math.round(ps[0].at[3] * k));
      if (at = look()) { ps[0].at[2] = bw; ps[0].at[3] = bh; break } [bw, bh] = a;
    }
    at ||= [Math.round((w - bw) / 2), Math.max(98, Math.round((foot - bh) / 2))]; for (const p of ps) { p.at[0] += at[0] - x0; p.at[1] += at[1] - y0 }
  }
  l.push(...ps); ed.sel = ps.map((_, i) => l.length - ps.length + i); did();
}
const made = (kind, more = {}) => ({ kind, at: [0, 0, PARTS[kind][1], PARTS[kind][2]], ...more });
// the part that suits a thing best
function partFor(t) {
  const n = called(t.id).slice(0, 40), k = t.kind;
  if (k == 'light') return [made('fader', { of: t.id, name: n })];
  if (['switch', 'input_boolean', 'fan'].includes(k)) return [made('key', { name: n, do: 'toggle', of: t.id })];
  if (['scene', 'script'].includes(k)) return [made('key', { name: n, run: t.id })];
  if (['button', 'input_button'].includes(k)) return [made('key', { name: n, do: 'press', of: t.id })];
  const one = { media_player: 'media', climate: 'thermostats', cover: 'blind', lock: 'slide', alarm_control_panel: 'slide', camera: 'cameras', weather: 'weather', calendar: 'calendar' }[k];
  if (one) return [made(one, { of: t.id, ...(['media', 'blind', 'slide'].includes(one) ? { name: n } : {}) })];
  return [{ kind: 'box', at: [0, 0, 260, 130], round: 20, color: 'key' }, { kind: 'text', at: [20, 14, 220, 32], text: n, size: 20, color: 'quiet' }, { kind: 'text', at: [20, 50, 220, 64], text: `{${t.id}}`, size: 42, bold: true }];
}

/* the side: what is selected, or what can be added */
function inspector() {
  const l = parts_(), s = ed.sel;
  if (s[0] == 'bar') return [barForm()];
  if (!s.length) return [adder(), pageForm()];
  const tools = el('div', { className: 'line' }, el('span', {}, iconB('M12 19V5M6 11l6-6 6 6', 'To the front', () => { const m = l.filter((_, i) => s.includes(i)); page().parts = [...l.filter((_, i) => !s.includes(i)), ...m]; ed.sel = m.map((_, i) => l.length - m.length + i); did() }),
    iconB('M12 5v14M6 13l6 6 6-6', 'To the back', () => { const m = l.filter((_, i) => s.includes(i)); page().parts = [...m, ...l.filter((_, i) => !s.includes(i))]; ed.sel = m.map((_, i) => i); did() }),
    iconB('M9 9h11v11H9zM15 9V4H4v11h5', 'Copy', () => add(s.map(i => structuredClone(l[i])), true)), iconB('M5 7h14M10 7V4h4v3M7 7l1 13h8l1-13', 'Delete', gone)), el('button', { className: 'link', onclick: () => { ed.sel = []; frame() } }, 'Done'));
  if (s.length > 1) return [el('section', { className: 'card form' }, el('h2', {}, plural(s.length, 'part') + ' selected'), tools, el('small', {}, 'Drag one to move them all. Shift and a click adds or removes one.'))];
  const p = l[s[0]], [name, , , f] = PARTS[p.kind] || [p.kind, 0, 0, [['of', 'move', 1], 'name']];
  return [el('section', { className: 'card form', 'aria-label': name }, el('h2', {}, name), tools, ...f.flatMap(x => field(p, x)),
    p.kind == 'chart' ? el('small', {}, 'Which lines a chart shows is changed under Edit as text.') : null, whenField(p),
    el('div', { className: 'f' }, el('span', {}, 'Place and size'), p.at.some(Array.isArray) ? el('small', {}, 'It moves with a value. Change that under Edit as text.') : el('div', { className: 'four' }, ...['Left', 'Top', 'Width', 'Height'].map((t, j) => el('input', { type: 'number', id: 'at' + j, 'aria-label': t, title: t, value: p.at[j], onchange: e => { p.at[j] = +e.target.value || 0; did() } })))))].filter(Boolean);
}
const put = (p, k, v) => { if (k == 'do' && !/^volume_/.test(v)) delete p.step; v === '' || v == null || v === false ? delete p[k] : p[k] = v; did() };
const lab = (t, c, flat) => el('label', { className: flat ? 'flat' : '' }, el('span', {}, t), c);
function field(p, x) {
  if (Array.isArray(x) && x[0] == 'of') return [ofField(p, x)];
  if (Array.isArray(x)) { const v = p[x[0]]; return [lab(x[1], Array.isArray(v) ? el('small', {}, 'Follows a value') : el('input', { type: 'number', id: 'p-' + x[0], min: x[2], max: x[3], value: v ?? '', style: 'width:5rem;background:var(--bg);border:1px solid var(--line);border-radius:8px;padding:.35rem', onchange: e => put(p, x[0], e.target.value === '' ? '' : Math.min(x[3], Math.max(x[2], +e.target.value))) }), true)] }
  switch (x) {
    case 'name': return [lab('Name', el('input', { type: 'text', id: 'p-name', maxLength: 40, value: p.name || '', placeholder: arr(p.of)[0] ? called(arr(p.of)[0]) : '', onchange: e => put(p, 'name', e.target.value.trim()) }))];
    case 'sub': return [lab('Small line below', el('input', { type: 'text', id: 'p-sub', maxLength: 60, value: p.sub || '', onchange: e => put(p, 'sub', e.target.value.trim()) }))];
    case 'text': return [lab('Text', el('input', { type: 'text', id: 'p-text', maxLength: 200, value: p.text || '', onchange: e => put(p, 'text', e.target.value) })), el('button', { onclick: () => choose('Show a value', PICK.show, 1, [], ([id]) => put(p, 'text', (p.text && !/^Text$/.test(p.text) ? p.text + ' ' : '') + `{${id}}`)) }, 'Add a value from Home Assistant')];
    case 'date': return [lab('Show the date', el('input', { type: 'checkbox', id: 'p-date', checked: !!p.date, onchange: e => put(p, 'date', e.target.checked) }), true)];
    case 'main': return [lab('Stand out', el('input', { type: 'checkbox', id: 'p-main', checked: !!p.main, onchange: e => put(p, 'main', e.target.checked) }), true)];
    case 'bold': return [lab('Bold', el('input', { type: 'checkbox', id: 'p-bold', checked: !!p.bold, onchange: e => put(p, 'bold', e.target.checked) }), true)];
    case 'size': return [lab('Letter size', el('input', { type: 'range', id: 'p-size', min: 16, max: 90, value: p.size || 30, onchange: e => put(p, 'size', +e.target.value) }), true)];
    case 'align': return [sel(p, 'align', 'Stands', { '': 'Left', middle: 'Middle', end: 'Right' })];
    case 'look': return [sel(p, 'look', 'Surface', { '': 'Flat', raised: 'Raised', sunk: 'Sunk' })];
    case 'page': return [sel(p, 'page', 'A tap opens', { '': 'Nothing', ...pageNames() })];
    case 'lamp': return [sel(p, 'lamp', 'Lights up', { '': 'When it is on', none: 'Never', ...(p.lamp && p.lamp != 'none' ? { [p.lamp]: 'With ' + called(p.lamp) } : {}) })];
    case 'icon': { const i = el('input', { type: 'text', id: 'p-icon', maxLength: 64, value: p.icon || '', placeholder: 'mdi:lamp', onchange: e => { let v = e.target.value.trim().toLowerCase(); if (v && !v.includes(':')) v = 'mdi:' + v.replaceAll(' ', '-'); put(p, 'icon', v) } }); return [el('label', {}, el('span', {}, 'Icon'), i, el('small', {}, 'A Material Design icon’s name, like mdi:sofa'))] }
    case 'color': return [colorField(p)];
    case 'watch': return p.of ? [el('div', { className: 'f' }, el('span', {}, 'Follows'), things(p, 'of', PICK.show, 1))] : [];
    case 'press': return pressField(p);
    case 'step': return [stepField(p)];
  }
  return [];
}
const stepField = p => lab('Steps', el('select', { id: 'p-step', title: 'A finger moved a little to the side always goes in steps of 1%. What each screen has is chosen in its settings, under Buttons and gestures.', onchange: e => put(p, 'step', +e.target.value || '') }, ...[['', 'As the screen has it'], ...[1, 5, 10, 20, 25, 50].map(n => [n, n + '%'])].map(([v, n]) => el('option', { value: v, selected: v == (p.step ?? '') }, n))));
const pageNames = () => Object.fromEntries(ed.doc.pages.filter(q => !isTall(q)).map(q => [q.name, q.name]));
const sel = (p, k, t, o) => lab(t, el('select', { id: 'p-' + k, onchange: e => put(p, k, e.target.value) }, ...Object.entries(o).map(([v, n]) => el('option', { value: v, selected: v == (p[k] ?? '') }, n))));
function colorField(p) {
  const v = p.color; if (Array.isArray(v)) return lab('Color', el('small', {}, 'Changes with a value'));
  const own = String(v)[0] == '#';
  return el('div', { className: 'f' }, el('label', { htmlFor: 'p-color' }, 'Color'), el('span', { style: 'display:flex;gap:.5rem' }, el('select', { id: 'p-color', onchange: e => put(p, 'color', e.target.value == '#' ? '#4fd6a0' : e.target.value) }, el('option', { value: '' }, 'Usual'), ...Object.entries(TONES).map(([k, n]) => el('option', { value: k, selected: k == v }, n)), el('option', { value: '#', selected: own }, 'My own')), own ? el('input', { type: 'color', value: v, 'aria-label': 'My own color', style: 'width:3rem;height:2.3rem;padding:0;border:0;background:none', onchange: e => put(p, 'color', e.target.value) }) : null));
}
const kindsOf = k => Array.isArray(k) ? k : PICK[k];
function things(p, k, kinds, most, names) {
  const l = arr(p[k]), store = v => { p[k] = v.length == 1 && most != 0 ? v[0] : v; if (!v.length) delete p[k]; did() };
  return el('div', { className: 'things' }, ...l.map((id, i) => el('span', { title: id }, names && l.length > 0 ? el('input', { type: 'text', id: 'n-' + i, maxLength: 30, 'aria-label': 'Name for ' + called(id), value: arr(p.names)[i] || '', placeholder: called(id), onchange: e => { const n = l.map((_, j) => arr(p.names)[j] || ''); n[i] = e.target.value.trim(); if (n.some(Boolean)) p.names = n.map((x, j) => x || called(l[j]).slice(0, 30)); else delete p.names; did() } }) : el('span', {}, called(id), thing(id) ? null : el('small', { className: 'bad' }, ' not there now')),
    el('button', { className: 'icon', 'aria-label': 'Take away ' + called(id), onclick: () => { if (Array.isArray(p.names)) { p.names.splice(i, 1); if (!p.names.length) delete p.names } store(l.filter((_, j) => j != i)) } }, '×'))),
    l.length < most || most == 1 ? el('button', { onclick: () => choose('Choose', kinds, most, most == 1 ? [] : l, v => { if (names && Array.isArray(p.names)) p.names = v.map((id, j) => l.includes(id) ? p.names[l.indexOf(id)] || called(id) : called(id)); store(v) }) }, l.length ? most == 1 ? 'Choose another' : 'Add or remove' : 'Choose…') : null);
}
const ofField = (p, x) => el('div', { className: 'f' }, el('span', {}, x[2] == 1 ? 'Works' : 'Works together'), things(p, 'of', kindsOf(x[1]), x[2], !!x[3]));
function whenField(p) {
  const w = p.when, k = w ? Object.keys(w)[0] : '', q = { of: w ? w[k] : [] };
  const set = (kind, of) => { if (kind) p.when = { [kind]: arr(of) }; else delete p.when; did() };
  return el('div', { className: 'f' }, el('label', { htmlFor: 'p-when' }, 'Shown'), el('select', { id: 'p-when', onchange: e => { const v = e.target.value; if (!v) set(''); else if (arr(q.of).length) set(v, q.of); else choose('Shown ' + (v == 'any' ? 'while one of these is on' : 'while none of these is on'), PICK.show, 12, [], of => set(v, of), () => frame()) } }, ...[['', 'Always'], ['any', 'While one of these is on'], ['none', 'While none of these is on']].map(([v, n]) => el('option', { value: v, selected: v == k }, n))),
    k ? el('div', { className: 'things' }, ...arr(q.of).map(id => el('span', {}, el('span', {}, called(id)))), el('button', { onclick: () => choose('Choose', PICK.show, 12, arr(q.of), of => set(of.length ? k : '', of)) }, 'Add or remove')) : null);
}
function pressField(p) {
  const how = p.run == 'now' ? 'now' : ['run', 'page', 'do', 'set', 'match'].find(k => p[k] != null) || 'run', clear = () => { for (const k of ['run', 'page', 'do', 'set', 'match', 'of', 'with', 'step']) delete p[k] };
  const start = v => { // it is changed once there is something to do
    if (v == 'page') { clear(); p.page = Object.keys(pageNames())[0]; did() } else if (v == 'now') { clear(); p.run = 'now'; did() }
    else if (v == 'run') choose('Scene or script', PICK.run, 1, [], ([id]) => { clear(); p.run = id; p.name ||= called(id); did() }, () => frame());
    else if (v == 'do') choose('What does it work?', [...new Set(Object.values(DO).flatMap(d => d[1]))], 1, [], ([id]) => { clear(); p.of = id; p.do = Object.keys(DO).find(k => DO[k][1].includes(dom(id))); if (dom(id) == 'alarm_control_panel') p.with = 'home'; did() }, () => frame());
    else choose(v == 'set' ? 'Set which ones?' : 'Which lights?', v == 'set' ? ['light', 'fan', 'media_player', 'switch', 'input_boolean'] : ['light'], v == 'set' ? 20 : 12, [], of => { if (v == 'match' && of.length < 2) { frame(); note('Choose at least two lights.', true); return } clear(); p[v] = v == 'set' ? Object.fromEntries(of.map(id => [id, 100])) : of; did() }, () => frame());
  };
  const out = [lab('A tap', el('select', { id: 'p-how', onchange: e => start(e.target.value) }, ...[['run', 'Runs a scene or script'], ['do', 'Controls a device'], ['page', 'Opens a page'], ['set', 'Sets several to a level'], ['match', 'Brings lights to one level'], ['now', 'Runs what suits the time of day']].map(([v, n]) => el('option', { value: v, selected: v == how }, n))))];
  if (how == 'run') out.push(el('div', { className: 'f' }, things(p, 'run', PICK.run, 1)));
  if (how == 'page') out.push(sel(p, 'page', 'Page', pageNames()));
  if (how == 'do') {
    const id = arr(p.of)[0], d = String(p.do), o = Object.fromEntries(Object.entries(DO).filter(([, v]) => !id || v[1].includes(dom(id))).map(([k, v]) => [k, v[0]])); if (p.do === true) p.do = 'on'; if (p.do === false) p.do = 'off';
    out.push(el('div', { className: 'f' }, things(p, 'of', DO[d] && ['on', 'off', 'lock'].includes(d) ? DO[d][1] : [...new Set(Object.values(DO).flatMap(v => v[1]))], ['on', 'off', 'lock'].includes(d) ? 12 : 1)), sel(p, 'do', 'What', o));
    if (/^volume_/.test(d)) out.push(stepField(p));
    if (DO[d]?.[2]) out.push(lab(DO[d][2], el('input', { type: 'text', id: 'p-with', value: p.with || '', onchange: e => put(p, 'with', e.target.value.trim()) })));
  }
  if (how == 'set') out.push(el('div', { className: 'things' }, ...Object.entries(p.set).map(([id, v]) => el('span', {}, el('span', {}, called(id)), el('input', { type: 'number', min: 0, max: 100, value: v, 'aria-label': 'Level of ' + called(id), onchange: e => { p.set[id] = Math.min(100, Math.max(0, +e.target.value || 0)); did() } }), '%')), el('button', { onclick: () => choose('Set which ones?', ['light', 'fan', 'media_player', 'switch', 'input_boolean'], 20, Object.keys(p.set), of => { if (of.length) p.set = Object.fromEntries(of.map(i => [i, p.set[i] ?? 100])); did() }) }, 'Add or remove')));
  if (how == 'match') out.push(el('div', { className: 'f' }, things(p, 'match', ['light'], 12)));
  if (p.wait) out.push(el('small', {}, `Counts down ${p.wait} seconds first. Change that under Edit as text.`));
  return out;
}
function adder() {
  const hits = el('div', { className: 'picks short' }), fill = () => rowsOf(hits, find_(ed.word, null, 60), t => add(partFor(t)));
  const q = el('input', { type: 'search', id: 'ed-word', placeholder: 'A light, scene, room…', 'aria-label': 'Search your home', style: 'width:100%', value: ed.word, oninput: e => { ed.word = e.target.value; fill() } }); fill();
  return el('section', { className: 'card form', 'aria-label': 'Add' }, el('h2', {}, 'Add from your home'), q, hits, el('h2', {}, 'Or a building block'), el('div', { className: 'blocks' }, ...Object.entries(PARTS).filter(([k]) => !['arc', 'path', 'chart', 'line'].includes(k)).map(([k, [n, , , f]]) => el('button', {
    onclick: () => {
      const of = f.find(x => Array.isArray(x) && x[0] == 'of');
      if (of) choose(n, kindsOf(of[1]), of[2], [], v => add([made(k, { of: v.length == 1 ? v[0] : v, ...(f.includes('name') && v.length == 1 && k != 'weather' ? { name: called(v[0]).slice(0, 40) } : {}) })]));
      else if (k == 'key') choose('What does the button do?', [...PICK.run, 'switch', 'input_boolean', 'light', 'fan', 'media_player', 'button', 'input_button'], 1, [], ([id]) => add([made('key', { name: called(id).slice(0, 40), ...(PICK.run.includes(dom(id)) ? { run: id } : { do: DO.press[1].includes(dom(id)) ? 'press' : 'toggle', of: id }) })]));
      else add([made(k, { header: { name: page().name, date: true }, text: { text: 'Text', size: 28 }, icon: { icon: 'mdi:home', color: 'accent' }, box: { round: 20, color: 'key' }, circle: { color: 'hole', look: 'sunk' } }[k])]);
    }
  }, n))));
}
function pageForm() {
  const pg = ed.doc.pages, p = page(), i = ed.page, tall = isTall(p), under = { '': 'Its own page', ...Object.fromEntries(Object.entries(pageNames()).filter(([k]) => k != p.name)) };
  const rename = v => { v = v.trim().replace(/ tall$/i, '').slice(0, 30); if (!v || pg.some(q => q.name == v)) return did('Each page needs a name of its own.'); const was = p.name, swap = q => { for (const k of ['page', 'under']) if (q[k] == was) q[k] = v }; for (const q of pg) { swap(q); (q.parts || []).forEach(swap); if (q.name == was + ' tall') q.name = v + ' tall' } for (const t of ed.doc.bar || []) { t.page ??= t.name; swap(t) } p.name = v; did() };
  const shift = d => { const q = pg.splice(i, 1)[0]; pg.splice(i + d, 0, q); ed.page = i + d; did() };
  return el('section', { className: 'card form', 'aria-label': 'Page' }, el('h2', {}, tall ? 'This page, upright' : 'This page'), tall ? null : lab('Name', el('input', { type: 'text', id: 'pg-name', maxLength: 30, value: p.name, onchange: e => rename(e.target.value) })),
    tall ? null : lab('Belongs to', el('select', { id: 'pg-under', onchange: e => put(p, 'under', e.target.value) }, ...Object.entries(under).map(([v, n]) => el('option', { value: v, selected: v == (p.under || '') }, v ? 'Opened from ' + n : n)))),
    el('div', { className: 'line' }, tall ? el('span') : el('span', {}, iconB('M15 6l-6 6 6 6', 'Earlier', () => shift(-1), !i), iconB('M9 6l6 6-6 6', 'Later', () => shift(1), i > pg.length - 2)),
      el('button', { className: 'link bad', disabled: pg.length < 2, onclick: () => { const n = p.name; ed.doc.pages = pg.filter(q => q != p && q.name != n + ' tall'); if (ed.doc.bar) { ed.doc.bar = ed.doc.bar.filter(t => (t.page || t.name) != n); if (ed.doc.bar.length < 2) delete ed.doc.bar } for (const q of ed.doc.pages) { if (q.under == n) delete q.under; q.parts = (q.parts || []).filter(x => x.page != n || x.kind == 'fader') .map(x => { if (x.page == n) delete x.page; return x }) } ed.page = Math.max(0, Math.min(i, ed.doc.pages.length - 1) - 1); ed.url = ''; did('The page is gone, with the buttons that opened it. Undo brings it back.') } }, 'Delete this page')),
    ed.doc.bar ? el('button', { onclick: () => { ed.sel = ['bar']; frame() } }, 'Tabs at the bottom') : el('button', { disabled: Object.keys(pageNames()).length < 2, title: 'With two pages or more', onclick: () => { const ic = ['mdi:home', 'mdi:tune-vertical', 'mdi:thermostat', 'mdi:music', 'mdi:lightbulb', 'mdi:view-grid', 'mdi:calendar', 'mdi:cctv']; ed.doc.bar = Object.keys(pageNames()).filter(n => !pg.find(q => q.name == n).under).slice(0, 8).map((n, j) => ({ name: n.slice(0, 20), page: n, icon: ic[j] })); if (ed.doc.bar.length < 2) { delete ed.doc.bar; note('Tabs need two pages that are not opened from another.', true); return } ed.sel = ['bar']; did() } }, 'Add tabs at the bottom'),
    el('label', {}, 'Room', el('select', { id: 'pg-room', onchange: e => put(ed.doc, 'room', e.target.value) }, el('option', { value: '' }, 'None'), ...[...new Set([...book.things.map(t => t.room).filter(Boolean), ...(ed.doc.room ? [ed.doc.room] : [])])].sort().map(r => el('option', { value: r, selected: r == ed.doc.room }, r)))));
}
function barForm() {
  const b = ed.doc.bar;
  return el('section', { className: 'card form', 'aria-label': 'Tabs' }, el('div', { className: 'line' }, el('h2', {}, 'Tabs at the bottom'), el('button', { className: 'link', onclick: () => { ed.sel = []; frame() } }, 'Done')),
    ...b.map((t, i) => el('div', { className: 'f', style: 'border-top:1px solid var(--line);padding-top:.6rem' }, el('input', { type: 'text', id: 'b-n' + i, maxLength: 20, value: t.name || '', 'aria-label': 'Name', onchange: e => { t.page ??= t.name; put(t, 'name', e.target.value.trim()) } }),
      el('select', { id: 'b-p' + i, 'aria-label': 'Opens', onchange: e => put(t, 'page', e.target.value) }, ...Object.keys(pageNames()).map(n => el('option', { value: n, selected: n == (t.page || t.name) }, 'Opens ' + n))),
      t.text ? el('small', {}, 'Shows ' + t.text) : el('input', { type: 'text', id: 'b-i' + i, value: t.icon || '', 'aria-label': 'Icon', placeholder: 'mdi:home', onchange: e => { let v = e.target.value.trim().toLowerCase(); if (v && !v.includes(':')) v = 'mdi:' + v.replaceAll(' ', '-'); if (v) put(t, 'icon', v); else frame() } }),
      el('div', { className: 'line' }, el('span', {}, iconB('M12 19V5M6 11l6-6 6 6', 'Earlier', () => { b.splice(i - 1, 0, b.splice(i, 1)[0]); did() }, !i), iconB('M12 5v14M6 13l6 6 6-6', 'Later', () => { b.splice(i + 1, 0, b.splice(i, 1)[0]); did() }, i == b.length - 1)), el('button', { className: 'link', onclick: () => { b.splice(i, 1); if (b.length < 2) { delete ed.doc.bar; ed.sel = [] } did() } }, 'Remove')))),
    el('button', { disabled: b.length > 7, onclick: () => { const n = Object.keys(pageNames()), f = n.find(x => !b.some(t => (t.page || t.name) == x)) || n[0]; b.push({ name: f.slice(0, 20), page: f, icon: 'mdi:view-grid' }); did() } }, 'Another tab'),
    el('button', { className: 'link bad', onclick: () => { delete ed.doc.bar; ed.sel = []; did() } }, 'Remove all tabs'));
}

/* choosing things */
function find_(word, kinds, most) {
  const w = word.toLowerCase().split(/\s+/).filter(Boolean), room = (ed?.doc.room || '').toLowerCase(), rank = t => (room && t.room.toLowerCase() == room ? 0 : 1);
  const all = book.things.filter(t => (!kinds || kinds.includes(t.kind)) && (w.length || kinds || KIND[t.kind]) && w.every(x => (t.name + ' ' + t.room + ' ' + t.id + ' ' + (KIND[t.kind] || '')).toLowerCase().includes(x)));
  return all.sort((a, b) => rank(a) - rank(b) || (a.room || '~').localeCompare(b.room || '~') || a.name.localeCompare(b.name)).slice(0, most);
}
function rowsOf(box, l, pick, on) {
  const out = []; let room = null;
  for (const t of l) { if (t.room !== room) { room = t.room; out.push(el('h3', {}, room || 'No room')) } out.push(el('button', { type: 'button', title: t.id, ...(on ? { 'aria-pressed': String(on.includes(t.id)) } : {}), onclick: () => pick(t) }, on ? el('input', { type: 'checkbox', checked: on.includes(t.id), tabIndex: -1, style: 'pointer-events:none' }) : null, el('span', {}, t.name, el('small', {}, KIND[t.kind]?.replace(/(?<=ch)es$|s$/, '') || t.kind.replaceAll('_', ' '))))) }
  box.replaceChildren(...(out.length ? out : [el('p', { className: 'dim', style: 'padding:.6rem .8rem' }, 'Nothing found.')]));
}
function choose(what, kinds, most, have, then, not) {
  let on = [...have], word = '', ok = false; const box = el('div', { className: 'picks' });
  const fill = () => { const y = box.scrollTop; rowsOf(box, find_(word, kinds, 200), t => { if (most == 1) { ok = true; d.close(); then([t.id]) } else { on = on.includes(t.id) ? on.filter(x => x != t.id) : on.length < most ? [...on, t.id] : on; fill() } }, most == 1 ? null : on); box.scrollTop = y; if (go) { go.textContent = on.length ? 'Use ' + on.length : 'Use'; go.disabled = !on.length && !have.length } };
  const go = most == 1 ? null : el('button', { className: 'go' }, 'Use');
  const d = dialog(false, el('form', { onsubmit: e => { e.preventDefault(); if (go) { ok = true; d.close(); then(on) } } }, el('h2', {}, what), el('input', { type: 'search', placeholder: 'Name or room', 'aria-label': 'Search', oninput: e => { word = e.target.value; box.scrollTop = 0; fill() } }), box, el('div', { className: 'end' }, el('button', { type: 'button', onclick: () => d.close() }, 'Cancel'), go)));
  d.onclose = () => { d.onclose = null; if (!ok && not) not() }; fill();
}

/* text, saving, and the rest */
async function asText() {
  let t = ''; try { t = await (await ask('text', { doc: ed.doc })).json() } catch (x) { note(x.why, true); return }
  const a = el('textarea', { spellcheck: false, value: t, 'aria-label': 'The layout' }), bad = el('p', { className: 'bad', role: 'alert' });
  const d = dialog(true, el('form', {
    onsubmit: async e => {
      e.preventDefault(); try { const doc = await (await ask('read', { text: a.value })).json(); if (!Array.isArray(doc.pages) || !doc.pages.length) throw { why: 'It needs `pages:` with at least one page.' }; doc.pages.forEach((q, i) => q.name ||= 'Page ' + (i + 1)); ed.doc = doc; ed.page = Math.min(ed.page, doc.pages.length - 1); ed.sel = []; ed.url = ''; d.close(); did() } catch (x) { bad.textContent = x.why || String(x) }
    }
  }, el('h2', {}, 'The layout as text'), el('small', {}, 'The same format as BRUH Cast: a layout copied from there can be pasted here.'), a, bad, el('div', { className: 'end' }, el('button', { type: 'button', onclick: () => d.close() }, 'Cancel'), el('button', { className: 'go' }, 'Use it'))));
}
async function save() {
  if (!dirty()) return; const at = ed.at, mine = ed; $('ed-save').disabled = true;
  try {
    const j = await (await ask('save', { id: ed.id, name: ed.name, theme: ed.theme, doc: ed.doc })).json(); if (ed != mine) return; const first = !ed.id; ed.id = j.panel.id; ed.undo = j.panel.undo; ed.saved = at; book.panels = [...book.panels.filter(p => p.id != ed.id), j.panel];
    const on = devs.filter(d => d.is && j.panel.used.includes(d.is.node)); frame(j.warn ? 'Saved. ' + j.warn : on.length ? 'Saved. ' + list(on.map(nameOf)) + (on.length == 1 ? ' shows' : ' show') + ' it now.' : 'Saved.'); if (first && !on.length) showOn();
  } catch (x) { if (ed != mine) return; if (x.page) { ed.page = x.page - 1; ed.sel = x.part ? [x.part - 1] : []; ed.url = '' } frame(); paint_(); note(x.why, true) }
}
function showOn() {
  const l = devs.filter(d => d.is?.screen); if (!l.length) return; const boxes = l.map(d => el('input', { type: 'checkbox', value: d.is.node, checked: d.room && d.room == ed.doc.room }));
  const d = dialog(false, el('form', { onsubmit: async e => { e.preventDefault(); try { for (const b of boxes) if (b.checked) await ask('give', { id: ed.id, node: b.value }) } catch (x) { note(x.why, true) } d.close() } }, el('h2', {}, 'Show it on'), ...l.map((x, i) => el('label', { className: 'flat', style: 'display:flex;gap:.7rem;align-items:center' }, boxes[i], el('span', {}, nameOf(x), x.room ? el('small', {}, '  ' + x.room) : null))), el('div', { className: 'end' }, el('button', { type: 'button', onclick: () => d.close() }, 'Not now'), el('button', { className: 'go' }, 'Show it'))));
}
function more() {
  let sure = false; const del = el('button', { type: 'button', className: 'bad', onclick: async () => { if (!sure) { sure = true; del.textContent = 'Yes, delete ' + ed.name; return } try { await ask('remove', { id: ed.id }); d.close(); ed = null; shelf() } catch (x) { note(x.why, true); d.close() } } }, 'Delete this panel');
  const d = dialog(false, el('div', { className: 'form', style: 'padding:0' }, el('h2', {}, ed.name), el('button', { onclick: () => { d.close(); showOn() } }, 'Show it on a screen'), el('button', { disabled: !ed.undo, onclick: async () => { try { const p = await (await ask('undo', { id: ed.id })).json(); d.close(); edit(p) } catch (x) { note(x.why, true); d.close() } } }, 'Go back to what was saved before'), del, el('div', { className: 'end' }, el('button', { onclick: () => d.close() }, 'Close'))));
}
