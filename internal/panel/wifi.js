'use strict';
/* the Wi-Fi of each device: the network it is in, another one, and starting over */
const airs = {}; let airing = 0; // what each said last, and how it is shown
const bars = dbm => { const n = !dbm ? 0 : dbm > -55 ? 4 : dbm > -67 ? 3 : dbm > -78 ? 2 : 1; return el('span', { className: 'bars', role: 'img', 'aria-label': ['No signal', 'Weak signal', 'Fair signal', 'Good signal', 'Strong signal'][n] }, ...[1, 2, 3, 4].map(i => el('i', { className: i <= n ? 'on' : '' }))) };
async function airAsk(d) {
  const a = airs[d.id]; let r; try { r = await fetch('api/wifi/' + encodeURIComponent(d.id)) } catch { r = null }
  if (r?.ok) { a.is = await r.json(); a.away = false } else a.away = true;
  airShow(d);
}
async function airDo(d, what, body) {
  const a = airs[d.id]; a.bad = ''; if (a.is) a.is = { ...a.is, trouble: '', to: body?.Name, phase: { look: 'looking', again: 'again', join: 'joining' }[what] }; airShow(d);
  let r; try { r = await post('api/wifi/' + encodeURIComponent(d.id) + '/' + what, body || {}) } catch { r = null }
  if (!r?.ok) { a.bad = r ? (await r.text()).trim() : 'The panel does not answer.'; if (a.is) a.is.phase = ''; airShow(d) }
}
function airShow(d) {
  const a = airs[d.id], is = a.is, busy = !!is?.phase, strong = ['', 'Weak', 'Fair', 'Good', 'Strong'];
  const say = is?.phase == 'joining' ? ['Joining “' + is.to + '”', 'This takes up to a minute. If it does not work, the device goes back to the network it was in.'] : is?.phase == 'again' ? ['Starting the Wi-Fi again', 'This takes up to a minute.']
    : a.away ? [is ? 'Not reached just now' : 'Asking the device…', is ? 'It is asked again every few seconds.' : ''] : !is.name || !is.address ? ['Not connected', ''] : [is.name, [is.mhz > 4000 ? '5 GHz' : is.mhz ? '2.4 GHz' : '', is.signal ? is.signal + ' dBm' : '', is.address].filter(Boolean).join(' · ')];
  a.top.replaceChildren(el('div', { className: 'net' }, bars(is && !busy && !a.away ? is.signal : 0), el('span', {}, el('b', {}, say[0]), say[1] ? el('small', {}, say[1]) : null)), ...[a.bad || !busy && is?.trouble].filter(Boolean).map(t => el('p', { className: 'bad', role: 'alert' }, t)));
  for (const b of a.acts.children) b.disabled = busy || a.away;
  a.acts.firstChild.textContent = a.open ? 'Close the list' : 'Choose another network';
  a.list.hidden = !a.open; if (!a.open) { a.form.hidden = true; a.want = null }
  const near = is?.near || [], key = JSON.stringify([near, is?.name, busy, a.away]);
  if (a.open && a.key != key) {
    a.key = key;
    a.list.replaceChildren(...near.map(n => el('button', { type: 'button', disabled: busy || a.away, onclick: () => airWant(d, n) }, bars(n.signal), el('span', {}, n.name), el('small', {}, n.name == is.name ? 'In use' : n.lock ? '' : 'No password'))),
      el('p', { className: 'dim' }, is?.phase == 'looking' ? 'Looking for networks…' : near.length ? '' : 'No network was seen.'),
      el('div', { className: 'line' }, el('button', { type: 'button', className: 'soft', disabled: busy || a.away, onclick: () => airDo(d, 'look') }, 'Look again'), el('button', { type: 'button', className: 'soft', disabled: busy || a.away, onclick: () => airWant(d, { name: '', lock: true, other: true }) }, 'A hidden network')));
  }
}
// The form for the network somebody picked.
function airWant(d, n) {
  const a = airs[d.id], i = 'air-' + d.id, name = el('input', { type: 'text', id: i + 'n', maxLength: 32, required: true, autocomplete: 'off', spellcheck: false, value: n.name }), word = el('input', { type: 'password', id: i + 'p', maxLength: 64, minLength: 8, required: n.lock && !n.other, autocomplete: 'new-password' });
  const show = el('input', { type: 'checkbox', onchange: () => { word.type = show.checked ? 'text' : 'password' } });
  a.form.replaceChildren(n.other ? el('label', {}, el('span', {}, 'Name of the network'), name) : el('b', {}, n.name), ...(n.lock ? [el('label', {}, el('span', {}, 'Password'), word), el('label', { className: 'tick' }, show, 'Show the password')] : []),
    el('small', {}, 'If this does not work, ' + nameOf(d) + ' goes back to the network it is in now. In a network that Home Assistant does not reach, it is not found here any more.'),
    el('div', { className: 'line' }, el('button', { type: 'button', className: 'soft', onclick: () => { a.form.hidden = true; a.form.replaceChildren() } }, 'Cancel'), el('button', { className: 'go' }, 'Join')));
  a.form.onsubmit = e => { e.preventDefault(); const c = { Name: n.other ? name.value : n.name, Password: n.lock ? word.value : '' }; a.open = false; a.form.replaceChildren(); airDo(d, 'join', c) };
  a.form.hidden = false; (n.other ? name : n.lock ? word : a.form.querySelector('.go')).focus();
}
function wifis(sel) {
  const can = sel.filter(d => d.is.wifi), left = sel.filter(d => !d.is.wifi), old = left.filter(d => d.behind), not = left.filter(d => d.newer && !d.behind);
  return [...can.map(d => {
    const a = airs[d.id] ||= { away: true }; if (a.box) return a.box;
    a.top = el('div', { role: 'status' }); a.list = el('div', { className: 'nets', hidden: true }); a.form = el('form', { className: 'netform', hidden: true });
    a.acts = el('div', { className: 'line' }, el('button', { type: 'button', className: 'soft', onclick: () => { a.open = !a.open; a.key = ''; a.open ? airDo(d, 'look') : airShow(d) } }, 'Choose another network'), el('button', { type: 'button', className: 'soft', onclick: () => airDo(d, 'again') }, 'Restart the Wi-Fi'));
    a.box = el('section', { className: 'card air', 'aria-label': 'Wi-Fi of ' + nameOf(d) }, sel.length > 1 || devs.length > 1 ? el('h3', {}, nameOf(d)) : null, a.top, a.acts, a.list, a.form); airShow(d); return a.box;
  }), not.length ? el('p', { className: 'dim' }, 'The Wi-Fi of ' + list(not.map(nameOf)) + ' can be changed here after the update.') : null,
    old.length ? el('p', { className: 'dim' }, 'To change the Wi-Fi of ' + list(old.map(nameOf)) + ' here, a newer Igor OS is needed. That is separate from Igor, so updating Igor alone does not bring it. About shows both.') : null].filter(Boolean);
}
async function onAir(sel) {
  const mine = ++airing;
  while (mine == airing && tab == 'wifi' && !atHouse && !$('main').hidden) {
    if (!document.hidden) await Promise.all(sel.filter(d => d.is?.wifi && airs[d.id]).map(airAsk));
    await wait(3e3);
  }
}
