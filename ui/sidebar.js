"use strict";

const $ = (s) => document.querySelector(s);
const find = $("#find");
const findbar = $("#findbar");
const count = $("#count");
const tabsEl = $("#tabs");
const pinnedEl = $("#pinned");
const closeIcon = '<svg viewBox="0 0 16 16"><path d="m4 4 8 8M12 4l-8 8"/></svg>';

let state = { tabs: [], active: 0, engine: "google", canBack: false, canForward: false, collapsed: false, peeking: false };
let dragFrom = -1;
let lastFind = "";
let match = { ordinal: 0, total: 0 };

const send = (op, args = {}) => window.ipc && window.ipc.emit("cmd", [{ op, ...args }]);

function current() {
  return state.tabs.find((t) => t.id === state.active);
}

function label(t) {
  return t.title || t.url || "New Tab";
}

function host(u) {
  try {
    const x = new URL(u);
    return x.protocol.startsWith("http") ? x.host.replace(/^www\./, "") + (x.pathname === "/" ? "" : x.pathname) : u;
  } catch {
    return u;
  }
}

function icon(t) {
  const el = document.createElement("span");
  el.className = "icon";
  const letter = () => { el.textContent = label(t).charAt(0).toUpperCase(); };
  if (t.icon) {
    const img = new Image();
    img.src = t.icon;
    img.onerror = () => { img.remove(); letter(); };
    el.append(img);
  } else {
    letter();
  }
  return el;
}

function row(t, index) {
  const li = document.createElement("li");
  li.className = "tab";
  li.classList.toggle("active", t.id === state.active);
  li.classList.toggle("asleep", t.asleep);
  li.classList.toggle("loading", t.loading);
  li.title = `${label(t)}\n${t.url}`;
  li.draggable = true;

  const title = document.createElement("span");
  title.className = "title";
  title.textContent = label(t);

  const close = document.createElement("button");
  close.className = "close";
  close.innerHTML = closeIcon;
  close.onclick = (e) => { e.stopPropagation(); send("close", { id: t.id }); };

  li.append(icon(t), title, close);
  li.onclick = () => send("select", { id: t.id });
  li.onauxclick = (e) => { if (e.button === 1) send("close", { id: t.id }); };
  li.ondblclick = () => send("pin", { id: t.id });
  li.ondragstart = () => { dragFrom = index; };
  li.ondragover = (e) => { e.preventDefault(); li.classList.add("drop"); };
  li.ondragleave = () => li.classList.remove("drop");
  li.ondrop = (e) => {
    e.preventDefault();
    li.classList.remove("drop");
    if (dragFrom >= 0) send("move", { from: dragFrom, to: index });
    dragFrom = -1;
  };
  return li;
}

function render() {
  const pinned = document.createDocumentFragment();
  const normal = document.createDocumentFragment();
  state.tabs.forEach((t, i) => (t.pinned ? pinned : normal).append(row(t, i)));
  pinnedEl.replaceChildren(pinned);
  tabsEl.replaceChildren(normal);

  $("#back").disabled = !state.canBack;
  $("#forward").disabled = !state.canForward;
  $("#collapse").setAttribute("aria-pressed", String(state.collapsed));
  document.querySelectorAll("#engines button").forEach((b) => {
    b.setAttribute("aria-checked", String(b.dataset.engine === state.engine));
  });
  const t = current();
  $("#host").textContent = t && t.url ? host(t.url) : "Search or enter address";
}

function openFind() {
  findbar.hidden = false;
  find.focus();
  find.select();
}

function closeFind() {
  findbar.hidden = true;
  find.value = "";
  lastFind = "";
  count.textContent = "";
  send("findStop");
}

function findStep(forward) {
  const text = find.value;
  if (!text) return;
  if (text !== lastFind) match = { ordinal: 0, total: 0 };
  send("find", { text, forward });
  lastFind = text;
}

$("#findbar").onsubmit = (e) => { e.preventDefault(); findStep(true); };
find.oninput = () => {
  if (!find.value) { lastFind = ""; count.textContent = ""; send("find", { text: "" }); return; }
  findStep(true);
};
find.onkeydown = (e) => {
  if (e.key === "Escape") { closeFind(); return; }
  if (e.key === "Enter" && e.shiftKey) { e.preventDefault(); findStep(false); }
};
$("#findPrev").onclick = () => findStep(false);
$("#findNext").onclick = () => findStep(true);
$("#findClose").onclick = closeFind;

$("#address").onclick = () => send("palette", { mode: "url" });
$("#new").onclick = () => send("palette", { mode: "new" });
$("#back").onclick = () => send("back");
$("#forward").onclick = () => send("forward");
$("#reload").onclick = () => send("reload");
$("#collapse").onclick = () => send("toggleSidebar");
document.querySelectorAll("#engines button").forEach((b) => {
  b.onclick = () => send("engine", { engine: b.dataset.engine });
});
document.querySelectorAll("footer [data-page]").forEach((b) => {
  b.onclick = () => send("page", { url: b.dataset.page });
});

(function boot() {
  if (!window.ipc) return setTimeout(boot, 16);
  window.ipc.on("state", (s) => { state = s; render(); });
  window.ipc.on("find", () => openFind());
  window.ipc.on("findStep", (forward) => { if (findbar.hidden) openFind(); else findStep(forward); });
  window.ipc.on("findResult", (r) => {
    const [ordinal, total] = r || [0, 0];
    if (total >= 0) match.total = total;
    if (ordinal > 0) match.ordinal = ordinal;
    if (!match.total) match.ordinal = 0;
    count.textContent = find.value ? `${match.ordinal}/${match.total}` : "";
  });
  send("ready");
})();
