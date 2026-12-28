"use strict";
const $ = s => document.querySelector(s), $$ = s => [...document.querySelectorAll(s)];
const NAMES = { 1: "Good", 2: "Maybe", 3: "Bad" }, CLS = { 1: "good", 2: "maybe", 3: "bad" };

const many = (n, word = "photo") => `${n} ${word}${n === 1 ? "" : "s"}`;
let S = null; // the open folder
const api = (path, body) => fetch("/api/" + path, { method: "POST", body: JSON.stringify(body || {}) }).then(r => r.json());
const store = { get: k => { try { return localStorage.getItem(k); } catch { return "1"; } }, set: (k, v) => { try { localStorage.setItem(k, v); } catch {} } };

/* ---------- open a folder ---------- */
function open(r) {
  if (r.cancelled) return;
  if (r.error) {
    $("#startError").textContent = r.error;
    if (document.body.dataset.screen === "sort") toast(r.error);
    return;
  }
  $("#startError").textContent = "";
  $$("dialog[open]").forEach(d => d.close());
  S = { id: r.id, name: r.name, files: r.files, tags: r.tags || {}, stats: [], done: 0, filter: "all", view: [], at: 0, undo: [], box: null, flags: [], mid: null };
  const first = S.files.findIndex(f => !S.tags[f]);
  S.at = Math.max(first, 0);
  document.body.dataset.screen = "sort";
  $("#folder").textContent = S.name;
  $("#folder").title = S.name;
  $("#map").hidden = true;
  $("#film").replaceChildren(...S.files.map((f, i) => {
    const d = document.createElement("div");
    d.title = f;
    d.onclick = () => { closeMap(); go(i); };
    return d;
  }));
  S.files.forEach((_, i) => drawFilmMark(i));
  setFilter("all");
  if (r.skipped) toast(`${many(r.skipped, "HEIC, WEBP or TIFF file")} cannot be opened here and will stay in the folder.`, 6000);
  poll(S);
}
const openPath = path => api("open", { path }).then(open);
const choose = () => api("choose").then(open);

async function poll(s) {
  while (S === s && s.got !== s.files.length) {
    const have = Object.keys(s.stats).map(Number);
    const r = await api("stats", { have }).catch(() => null);
    if (S !== s) return;
    if (r && r.id === s.id && r.stats) {
      for (const st of r.stats) {
        s.stats[st.i] = st;
        if (st.ok) {
          const im = new Image();
          im.loading = "lazy"; im.alt = ""; im.src = `/thumb/${s.id}/${st.i}`;
          $("#film").children[st.i].prepend(im);
        }
      }
      s.done = r.done;
      s.got = Object.keys(s.stats).length;
      if (r.stats.length) { judge(); refresh(r.stats.some(st => st.i === s.at)); }
    }
    await new Promise(ok => setTimeout(ok, 500));
  }
}

/* ---------- what is wrong with a photo ---------- */
const median = a => { a = [...a].sort((x, y) => x - y); return a.length ? a[a.length >> 1] : 0; };
function judge() {
  const ok = S.stats.filter(s => s && s.ok);
  S.mid = { focus: median(ok.map(s => s.focus)), warm: median(ok.map(s => s.warm)) };
  const spread = median(ok.map(s => Math.abs(s.warm - S.mid.warm)));
  S.flags = S.files.map((_, i) => {
    const s = S.stats[i], f = {};
    if (!s || !s.ok) return f;
    f.dark = s.light < 28 || (s.light < 42 && s.shadow > 45);
    f.bright = s.burnt > 22 || s.light > 205;
    f.blurry = s.focus < Math.max(12, Math.min(30, S.mid.focus * .4)) * clamp(s.light / 50); // dark photos have less contrast to measure
    f.color = Math.abs(s.warm - S.mid.warm) > Math.max(22, spread * 4.5);
    return f;
  });
  // look-alikes: neighbours that barely differ form one group
  for (let i = 1; i < S.files.length; i++) {
    if (!S.stats[i] || S.stats[i].alike > .42) continue;
    const g = S.flags[i - 1].group || (S.flags[i - 1].group = [i - 1]);
    g.push(i);
    S.flags[i].group = g;
    S.flags[i].alike = S.flags[i - 1].alike = true;
  }
}

/* ---------- filters ---------- */
const FILTERS = [
  ["all", "All"], ["todo", "Not marked"], null,
  ["dark", "Dark"], ["bright", "Bright"], ["blurry", "Blurry"], ["color", "Odd colour"], ["alike", "Look-alikes"], null,
  ["1", "Good"], ["2", "Maybe"], ["3", "Bad"],
];
function matches(i, f) {
  if (f === "all") return true;
  if (f === "todo") return !S.tags[S.files[i]];
  if (f === "box") return S.box.has(i);
  if (NAMES[f]) return S.tags[S.files[i]] === f;
  return !!(S.flags[i] || {})[f];
}
function setFilter(f) {
  S.filter = f;
  S.view = S.files.map((_, i) => i).filter(i => matches(i, f));
  if (!S.view.length) { S.filter = "all"; S.view = S.files.map((_, i) => i); }
  if (!S.view.includes(S.at)) S.at = S.view.find(i => !S.tags[S.files[i]]) ?? S.view[0];
  $$("#film div").forEach((d, i) => { d.hidden = !S.view.includes(i); });
  show();
}
function drawFilters() {
  const count = f => S.files.reduce((n, _, i) => n + matches(i, f), 0);
  const list = S.box ? [...FILTERS.slice(0, 2), ["box", "Map selection"], ...FILTERS.slice(2)] : FILTERS;
  const nav = $("#filters");
  nav.replaceChildren(...list.map(x => {
    if (!x) return document.createElement("hr");
    const b = document.createElement("button"), n = count(x[0]);
    b.innerHTML = `${x[1]} <b>${n}</b>`;
    b.setAttribute("aria-pressed", S.filter === x[0]);
    b.disabled = !n;
    if (NAMES[x[0]]) b.className = "dot " + CLS[x[0]];
    b.onclick = () => { closeMap(); setFilter(x[0]); };
    return b;
  }));
  const side = $("#bulk");
  side.replaceChildren();
  if (S.stats.length && S.done < S.files.length) { side.style.paddingRight = "12px"; side.textContent = `Checking photos: ${S.done} of ${S.files.length}`; }
  else if (S.filter !== "all") {
    side.style = "";
    side.append(`Mark all ${S.view.length} as`);
    for (const t of "123") {
      const b = document.createElement("button");
      b.textContent = NAMES[t]; b.className = CLS[t];
      b.onclick = () => { mark(S.view, t); toast(`${many(S.view.length)} marked ${NAMES[t]}. Backspace to undo.`); show(); };
      side.append(b);
    }
  }
}
function refresh(current) {
  if (!["all", "todo", "1", "2", "3", "box"].includes(S.filter)) {
    S.view = S.files.map((_, i) => i).filter(i => matches(i, S.filter) || i === S.at);
    $$("#film div").forEach((d, i) => { d.hidden = !S.view.includes(i); });
  }
  drawFilters(); drawGauges(); drawNote();
  if (current) drawHist();
  if (!$("#map").hidden) drawMap();
}

/* ---------- show a photo ---------- */
const url = i => `/photo/${S.id}/${i}`;
const ahead = new Map();
function show() {
  unzoom();
  const f = S.files[S.at], tag = S.tags[f];
  $("#photo").src = url(S.at);
  $("#photo").alt = f;
  $("#caption").textContent = `${S.view.indexOf(S.at) + 1} / ${S.view.length}   ${f}`;
  stamp(tag, false);
  $("#film .now")?.classList.remove("now");
  const cell = $("#film").children[S.at];
  cell.classList.add("now");
  $("#film").scrollLeft = cell.offsetLeft - $("#film").clientWidth / 2 + 49;
  for (const step of [1, 2, -1]) { // have the neighbours ready
    const n = S.view[S.view.indexOf(S.at) + step];
    if (n !== undefined && !ahead.has(url(n))) { const im = new Image(); im.src = url(n); ahead.set(url(n), im); }
  }
  while (ahead.size > 6) ahead.delete(ahead.keys().next().value);
  drawBar(); drawFilters(); drawHist(); drawGauges(); drawNote();
}
$("#photo").onerror = () => S && toast("This photo cannot be opened. You can still mark it.");
function stamp(tag, draw) {
  const s = $("#stamp");
  s.setAttribute("class", "mark " + (tag ? `on ${CLS[tag]} ${draw ? "draw" : ""}` : ""));
  if (tag) s.innerHTML = $("#m" + tag).innerHTML; // own copy, so the stroke can be animated
  s.setAttribute("viewBox", "0 0 100 100");
}
function drawFilmMark(i) {
  const cell = $("#film").children[i], tag = S.tags[S.files[i]];
  cell.querySelector("svg")?.remove();
  if (tag) cell.insertAdjacentHTML("beforeend", `<svg class="mark ${CLS[tag]}" viewBox="0 0 100 100"><use href="#m${tag}"/></svg>`);
}
function drawBar() {
  const n = { 1: 0, 2: 0, 3: 0 };
  Object.values(S.tags).forEach(t => n[t]++);
  $$("#bar i").forEach((e, k) => { e.style.width = n[k + 1] / S.files.length * 100 + "%"; });
  const left = S.files.length - n[1] - n[2] - n[3];
  $("#left").textContent = left ? `${left} left` : "All marked";
  return { ...n, left };
}
function go(i) { S.at = i; pending = null; show(); }
function step(d) {
  const n = S.view[S.view.indexOf(S.at) + d];
  if (n !== undefined) go(n);
}

/* ---------- marks ---------- */
let pending = null, saving = Promise.resolve();
function mark(list, tag) {
  S.undo.push({ at: S.at, old: list.map(i => [i, S.tags[S.files[i]]]) });
  list.forEach(i => { S.tags[S.files[i]] = tag; drawFilmMark(i); });
  save();
}
function save() {
  const tags = { ...S.tags };
  saving = saving.then(() => api("tags", { tags })).then(r => r.error && toast(r.error, 6000)).catch(() => {});
}
function press(tag) {
  if (pending) { const p = pending; pending = null; p(); }
  mark([S.at], tag);
  stamp(tag, true);
  const b = $(`#keys [data-tag="${tag}"]`);
  b.classList.remove("hit"); void b.offsetWidth; b.classList.add("hit");
  drawBar();
  const next = () => {
    const n = S.view[S.view.indexOf(S.at) + 1];
    if (n !== undefined) return go(n);
    const { left } = drawBar();
    drawFilters();
    if (!left) toast("Every photo is marked. Press Enter to finish.", 4000);
    else toast(S.filter === "all" ? `Last photo. ${left} not marked yet: click "Not marked" to see them.` : `End of this list. Click "Not marked" to continue.`, 4000);
  };
  const mine = pending = () => next();
  setTimeout(() => { if (pending === mine) { pending = null; next(); } }, 170); // long enough to see the mark
}
function undo() {
  const u = S.undo.pop();
  if (!u) return toast("Nothing to undo.");
  pending = null;
  u.old.forEach(([i, t]) => { if (t) S.tags[S.files[i]] = t; else delete S.tags[S.files[i]]; drawFilmMark(i); });
  save();
  if (!S.view.includes(u.at)) setFilter("all");
  go(u.at);
}

/* ---------- zoom ---------- */
let mouse = { x: .5, y: .45 };
function unzoom() { $("#stage").classList.remove("zoom"); $("#photo").style = ""; }
function toggleZoom() {
  const on = !$("#stage").classList.contains("zoom");
  if (!on || !$("#photo").naturalWidth) return unzoom();
  closeMap();
  $("#stage").classList.add("zoom");
  pan();
}
function pan() {
  const im = $("#photo"), st = $("#stage"), k = devicePixelRatio || 1;
  const w = Math.max(im.naturalWidth / k, st.clientWidth), h = w * im.naturalHeight / im.naturalWidth;
  const put = (size, room, m) => size <= room ? (room - size) / 2 : -(size - room) * m;
  im.style.cssText = `width:${w}px;height:${h}px;left:${put(w, st.clientWidth, mouse.x)}px;top:${put(h, st.clientHeight, mouse.y)}px`;
}
$("#stage").onmousemove = e => {
  const r = $("#stage").getBoundingClientRect();
  mouse = { x: (e.clientX - r.left) / r.width, y: (e.clientY - r.top) / r.height };
  if ($("#stage").classList.contains("zoom")) pan();
};
$("#photo").onclick = toggleZoom;

/* ---------- light and colour panel ---------- */
function canvas(c) {
  const k = devicePixelRatio || 1, w = c.clientWidth, h = c.clientHeight;
  c.width = w * k; c.height = h * k;
  const g = c.getContext("2d");
  g.scale(k, k);
  return [g, w, h];
}
function drawHist() {
  const [g, w, h] = canvas($("#hist")), s = S.stats[S.at];
  if (!s || !s.ok) return;
  g.globalCompositeOperation = "lighter";
  ["#c9413a", "#3f9d55", "#3f6fd1"].forEach((c, k) => {
    g.fillStyle = c;
    g.beginPath(); g.moveTo(0, h);
    s.hist[k].forEach((v, i, a) => g.lineTo(i / (a.length - 1) * w, h - v / 100 * (h - 6)));
    g.lineTo(w, h); g.fill();
  });
}
const clamp = v => Math.min(1, Math.max(0, v));
const GAUGES = [
  { name: "Light", pos: s => clamp(s.light / 220), bar: ["#0d0d0c", "#8d8b85", "#ffffff"], word: (s, f) => f.dark ? "Dark" : f.bright ? "Too bright" : s.light < 60 ? "Low" : s.light > 160 ? "High" : "Balanced" },
  { name: "Colour", pos: s => clamp((s.warm + 65) / 130), bar: ["#4b86d9", "#a9a7a0", "#e39a45"], word: s => s.warm < -8 ? "Cool" : s.warm > 12 ? "Warm" : "Neutral" },
  { name: "Focus", pos: s => clamp(Math.log10(Math.max(s.focus, 3) / 3) / 2.4), bar: ["#3a3a38", "#8d8b85", "#efeeea"], word: (s, f) => f.blurry ? "Blurry" : s.focus < S.mid.focus * .55 ? "Soft" : "Sharp" },
];
$("#gauges").innerHTML = GAUGES.map(g => `<div class="gauge"><span>${g.name}</span><b></b><canvas></canvas></div>`).join("");
function drawGauges() {
  const me = S.stats[S.at];
  $$(".gauge").forEach((el, k) => {
    const G = GAUGES[k], [g, w, h] = canvas(el.querySelector("canvas"));
    el.querySelector("b").textContent = me && me.ok ? G.word(me, S.flags[S.at] || {}) : "";
    const grad = g.createLinearGradient(0, 0, w, 0);
    G.bar.forEach((c, i, a) => grad.addColorStop(i / (a.length - 1), c));
    g.fillStyle = grad; g.fillRect(0, h - 6, w, 4);
    g.fillStyle = "rgba(239,238,234,.16)"; // every photo in the folder is one faint line
    S.stats.forEach(s => { if (s && s.ok) g.fillRect(G.pos(s) * (w - 2), 5, 1.5, h - 13); });
    if (me && me.ok) { g.fillStyle = "#efeeea"; g.fillRect(G.pos(me) * (w - 3), 0, 3, h); }
  });
  $("#advice").textContent = advice();
}
function advice() {
  const s = S.stats[S.at], f = S.flags[S.at] || {};
  if (!s) return "Checking this photo…";
  if (!s.ok) return "This photo could not be checked.";
  const out = [];
  if (f.dark) out.push(s.shadow > 15 ? `Very dark: ${Math.round(s.shadow)}% is black.` : "Very dark.");
  if (f.bright) out.push(s.burnt > 5 ? `Too bright: ${Math.round(s.burnt)}% has lost all detail.` : "Very bright.");
  if (f.blurry) out.push("Nothing in it looks sharp. Press Z to check.");
  if (f.color) out.push(`Much ${s.warm > S.mid.warm ? "warmer" : "cooler"} than your other photos.`);
  return out.join(" ") || "Light, colour and focus look normal.";
}
function drawNote() {
  const g = (S.flags[S.at] || {}).group;
  if (!g) { $("#note").textContent = ""; return; }
  const best = g.reduce((a, b) => S.stats[b].focus > S.stats[a].focus ? b : a);
  $("#note").textContent = `Look-alike ${g.indexOf(S.at) + 1} of ${g.length}` + (best === S.at ? ", the sharpest one" : "");
}

/* ---------- light map: every photo as a dot, dark to bright and cool to warm ---------- */
let drag = null;
const mapPos = (s, w, h) => [50 + GAUGES[0].pos(s) * (w - 100), h - 50 - GAUGES[1].pos(s) * (h - 100)];
function drawMap() {
  const [g, w, h] = canvas($("#map canvas"));
  g.strokeStyle = "#3a3a38"; g.strokeRect(50, 50, w - 100, h - 100);
  g.font = "500 16px Barlow"; g.fillStyle = "#b3b1aa";
  g.fillText("Dark", 50, h - 24); g.textAlign = "right"; g.fillText("Bright", w - 50, h - 24);
  g.textAlign = "center"; g.fillText("Drag a box around the photos you want to see", w / 2, 32);
  g.save(); g.translate(30, h - 50); g.rotate(-Math.PI / 2);
  g.textAlign = "left"; g.fillText("Cool", 0, 0); g.textAlign = "right"; g.fillText("Warm", h - 100, 0); g.restore();
  S.stats.forEach((s, i) => {
    if (!s || !s.ok) return;
    const [x, y] = mapPos(s, w, h), t = S.tags[S.files[i]];
    g.beginPath(); g.arc(x, y, i === S.at ? 11 : 8, 0, 7);
    g.fillStyle = s.color; g.fill();
    g.lineWidth = t || i === S.at ? 2.5 : 1;
    g.strokeStyle = i === S.at ? "#fff" : t ? getComputedStyle($("#bar ." + CLS[t])).getPropertyValue("--c") : "#8d8b85";
    g.stroke();
  });
  if (drag && drag.x1 !== undefined) {
    g.fillStyle = "rgba(239,238,234,.12)"; g.strokeStyle = "#efeeea"; g.lineWidth = 1.5;
    g.fillRect(drag.x0, drag.y0, drag.x1 - drag.x0, drag.y1 - drag.y0);
    g.strokeRect(drag.x0, drag.y0, drag.x1 - drag.x0, drag.y1 - drag.y0);
  }
}
function closeMap() { $("#map").hidden = true; drag = null; }
function toggleMap() { unzoom(); $("#map").hidden = !$("#map").hidden; if (!$("#map").hidden) drawMap(); }
const near = e => {
  const c = $("#map canvas");
  let best = -1, d = 15;
  S.stats.forEach((s, i) => {
    if (!s || !s.ok) return;
    const [x, y] = mapPos(s, c.clientWidth, c.clientHeight), r = Math.hypot(x - e.offsetX, y - e.offsetY);
    if (r < d) { d = r; best = i; }
  });
  return best;
};
$("#map canvas").onpointerdown = e => { drag = { x0: e.offsetX, y0: e.offsetY }; e.target.setPointerCapture(e.pointerId); };
$("#map canvas").onpointermove = e => {
  const tip = $("#mapTip");
  if (drag) { drag.x1 = e.offsetX; drag.y1 = e.offsetY; tip.hidden = true; drawMap(); return; }
  const i = near(e);
  tip.hidden = i < 0;
  if (i < 0) return;
  const src = `/thumb/${S.id}/${i}`;
  if (!tip.firstElementChild.src.endsWith(src)) tip.firstElementChild.src = src;
  tip.lastElementChild.textContent = S.files[i];
  tip.style.left = Math.min(e.offsetX + 16, e.target.clientWidth - 184) + "px";
  tip.style.top = Math.max(8, Math.min(e.offsetY - 60, e.target.clientHeight - 150)) + "px";
};
$("#map canvas").onpointerup = e => {
  const d = drag; drag = null;
  $("#mapTip").hidden = true;
  if (!d || d.x1 === undefined || Math.hypot(d.x1 - d.x0, d.y1 - d.y0) < 8) {
    const i = near(e);
    if (i >= 0) { closeMap(); if (!S.view.includes(i)) setFilter("all"); go(i); } else drawMap();
    return;
  }
  const c = e.target, box = new Set();
  S.stats.forEach((s, i) => {
    if (!s || !s.ok) return;
    const [x, y] = mapPos(s, c.clientWidth, c.clientHeight);
    if (x >= Math.min(d.x0, d.x1) && x <= Math.max(d.x0, d.x1) && y >= Math.min(d.y0, d.y1) && y <= Math.max(d.y0, d.y1)) box.add(i);
  });
  if (!box.size) { drawMap(); return toast("No photos in that box."); }
  S.box = box;
  closeMap();
  setFilter("box");
};

/* ---------- finish ---------- */
const counts = n => [1, 2, 3].map(t => `<li class="${CLS[t]}"><b>${n[t]}</b>${NAMES[t]}</li>`).join("");
function finish() {
  const n = drawBar();
  if (n.left === S.files.length) return toast("Nothing is marked yet. Press 1, 2 or 3 first.");
  $("#ask .count").innerHTML = counts(n);
  $("#askRest").textContent = (n.left ? `${many(n.left)} not marked: ${n.left === 1 ? "it stays where it is" : "they stay where they are"}. ` : "") + "Nothing is deleted.";
  $("#ask").showModal();
}
async function move() {
  $("#go").disabled = true;
  await saving;
  $("#photo").removeAttribute("src"); ahead.clear();
  const r = await api("finish", { tags: S.tags }).catch(() => ({ error: "Something went wrong. Your photos are still in the folder." }));
  $("#go").disabled = false;
  $("#ask").close();
  if (r.error) { show(); return toast(r.error, 6000); }
  $("#done .count").innerHTML = counts({ 1: r.good, 2: r.maybe, 3: r.bad });
  $("#doneText").textContent = r.errors.length
    ? `${many(r.errors.length, "file")} could not be moved:\n` + r.errors.slice(0, 5).join("\n")
    : `They are inside "${S.name}", in the folders Good, Maybe and Bad.`;
  $("#unmove").disabled = false;
  $("#done").showModal();
}
function home() { S = null; ahead.clear(); $("#photo").removeAttribute("src"); $$("dialog[open]").forEach(d => d.close()); document.body.dataset.screen = "start"; }
$("#go").onclick = move;
$("#reveal").onclick = () => api("reveal");
$("#again").onclick = home;
$("#unmove").onclick = async () => {
  const tags = S.tags;
  const r = await api("undo");
  if (r.errors.length) { $("#doneText").textContent = "Some files could not be moved back:\n" + r.errors.slice(0, 5).join("\n"); return; }
  const o = await api("open", { path: r.path });
  o.tags = tags;
  open(o);
  if (S) { save(); toast("Photos are back, and your marks are kept."); }
};
$("#done").oncancel = e => { e.preventDefault(); home(); };

/* ---------- help ---------- */
function help() {
  $("#help [data-close]").textContent = S ? "Back to sorting" : "Got it";
  $("#help").showModal();
  const [g, w, h] = canvas($("#miniMap"));
  for (let i = 0; i < 46; i++) { // a small drawing of the light map
    const a = (i * .618) % 1, b = (i * .414 + .1) % 1, dark = a < .27;
    g.beginPath(); g.arc(14 + a * (w - 28), 12 + b * (h - 24), 4, 0, 7);
    g.fillStyle = dark ? "#55534e" : `hsl(${30 + b * 190} 32% ${35 + a * 40}%)`; g.fill();
  }
  g.strokeStyle = "#efeeea"; g.setLineDash([4, 3]); g.strokeRect(7, 7, w * .29, h - 14);
}
$("#guide1").onclick = $("#guide2").onclick = help;
$$("[data-close]").forEach(b => { b.onclick = () => b.closest("dialog").close(); });
$("#help").onclose = () => store.set("pick123-help", "1");

/* ---------- buttons, keys, drop ---------- */
$("#choose").onclick = choose;
$("#back").onclick = () => saving.then(home);
$("#finish").onclick = finish;
$("#mapBtn").onclick = toggleMap;
$("#undo").onclick = undo;
$("#zoom").onclick = toggleZoom;
$$("#keys [data-tag]").forEach(b => { b.onclick = () => press(b.dataset.tag); });
document.addEventListener("click", e => { if (e.target.closest("button") && !e.target.closest("dialog")) document.activeElement.blur(); });

addEventListener("keydown", e => {
  if (e.ctrlKey || e.altKey || e.metaKey) return;
  const dlg = $("dialog[open]");
  if (dlg) {
    if (e.key === "Enter" && dlg.id === "ask" && !e.repeat) { e.preventDefault(); if (!$("#go").disabled) move(); }
    return;
  }
  const k = e.key.toLowerCase();
  if (k === "h" || e.key === "?") return help();
  if (!S) return;
  if ("123".includes(k) && k.length === 1) { if (!e.repeat) { closeMap(); press(k); } }
  else if (k === "arrowright" || k === "arrowleft") step(k === "arrowright" ? 1 : -1);
  else if (k === "backspace") undo();
  else if (k === "z") toggleZoom();
  else if (k === "l") toggleMap();
  else if (k === "escape") { closeMap(); unzoom(); }
  else if (k === "enter" && !e.repeat && document.activeElement.tagName !== "BUTTON") finish();
  else return;
  e.preventDefault();
});
let dropOut;
addEventListener("dragover", e => { e.preventDefault(); document.body.classList.add("drop"); clearTimeout(dropOut); dropOut = setTimeout(() => document.body.classList.remove("drop"), 200); });
addEventListener("drop", e => e.preventDefault());
addEventListener("resize", () => { if (S) { drawHist(); drawGauges(); if (!$("#map").hidden) drawMap(); if ($("#stage").classList.contains("zoom")) pan(); } });
addEventListener("contextmenu", e => e.preventDefault());

let toastOut;
function toast(msg, ms = 2600) {
  $("#toast").textContent = msg;
  $("#toast").classList.add("on");
  clearTimeout(toastOut);
  toastOut = setTimeout(() => $("#toast").classList.remove("on"), ms);
}

window.runtime?.OnFileDrop?.((x, y, paths) => { if (paths.length) saving.then(() => openPath(paths[0])); }, false);
api("start").then(async r => {
  if (r.path) await openPath(r.path);
  if (!store.get("pick123-help")) help();
});
