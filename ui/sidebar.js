"use strict";

const $ = (s) => document.querySelector(s);
const find = $("#find");
const findbar = $("#findbar");
const count = $("#count");
const tabsEl = $("#tabs");
const pinnedEl = $("#pinned");
const closeIcon = '<svg viewBox="0 0 16 16"><path d="m4 4 8 8M12 4l-8 8"/></svg>';
const speaker = '<path d="M2.5 6h2.5l3.5-3v10L5 10H2.5z"/>';
const soundIcon = `<svg viewBox="0 0 16 16">${speaker}<path d="M11 5.5a3.5 3.5 0 0 1 0 5M12.8 3.5a6 6 0 0 1 0 9"/></svg>`;
const mutedIcon = `<svg viewBox="0 0 16 16">${speaker}<path d="m11 6 3.5 4M14.5 6 11 10"/></svg>`;

const fileIcon = '<svg viewBox="0 0 16 16"><path d="M4 2h5l3 3v9H4z"/><path d="M9 2v3h3"/></svg>';
const folderIcon = '<svg viewBox="0 0 16 16"><path d="M2 4.5h4l1.5 1.5H14v7H2z"/></svg>';
const downloadsEl = $("#downloads");
let downloads = [];

let state = { tabs: [], active: 0, engine: "google", canBack: false, canForward: false, collapsed: false, peeking: false };
let dragFrom = -1;
let folderClick = 0;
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

let rows = new Map();
let icons = new Map();
let nextRows = new Map();
let nextIcons = new Map();

const iconKey = (t) => `${t.id}|${t.icon || label(t).charAt(0)}`;

function icon(t) {
    const key = iconKey(t);
    const old = icons.get(key);
    if (old) {
        nextIcons.set(key, old);
        return old;
    }
    const el = document.createElement("span");
    nextIcons.set(key, el);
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

    li.classList.toggle("muted", t.muted);
    li.classList.toggle("split", t.split && t.id !== state.active && !!current()?.split);
    li.classList.toggle("split-on", t.split && t.id === state.active);
    li.append(icon(t), title);
    if (t.audible || t.muted) {
        const audio = document.createElement("button");
        audio.className = "audio";
        audio.title = t.muted ? "Unmute tab (⌘⇧M)" : "Mute tab (⌘⇧M)";
        audio.innerHTML = t.muted ? mutedIcon : soundIcon;
        audio.onclick = (e) => { e.stopPropagation(); send("mute", { id: t.id }); };
        li.append(audio);
    }
    li.append(close);
    li.onclick = () => send("select", { id: t.id });
    li.onauxclick = (e) => { if (e.button === 1) send("close", { id: t.id }); };
    li.ondblclick = () => send("pin", { id: t.id });
    li.oncontextmenu = (e) => { e.preventDefault(); tabMenu(t, e); };
    li.ondragstart = (e) => { dragFrom = index; e.dataTransfer.setData("text/m82-tab", String(t.id)); };
    li.ondragend = () => { dragFrom = -1; };
    li.ondragover = (e) => { e.preventDefault(); li.classList.add("drop"); };
    li.ondragleave = () => li.classList.remove("drop");
    li.ondrop = (e) => {
        e.preventDefault();
        li.classList.remove("drop");
        const id = Number(e.dataTransfer.getData("text/m82-tab"));
        if (dragFrom >= 0 && id) send("move", { id, to: t.id });
        dragFrom = -1;
    };
    return li;
}

function folderGroup(f) {
    const li = document.createElement("li");
    li.className = "folder";
    li.classList.toggle("collapsed", !!f.collapsed);
    const head = document.createElement("div");
    head.className = "head";
    head.innerHTML = `<svg class="chev" viewBox="0 0 16 16"><path d="m6 4 4 4-4 4"/></svg>${folderIcon}`;
    if (f.id === renamingFolder) {
        const input = document.createElement("input");
        input.value = f.name;
        input.spellcheck = false;
        const done = (keep) => {
            if (renamingFolder !== f.id) return;
            renamingFolder = 0;
            render();
            if (keep) send("renameFolder", { id: f.id, text: input.value });
            else send("content");
        };
        input.onkeydown = (e) => {
            if (e.key === "Enter") done(true);
            else if (e.key === "Escape") done(false);
        };
        input.onblur = () => done(true);
        input.onclick = (e) => e.stopPropagation();
        setTimeout(() => { input.focus(); input.select(); }, 0);
        head.append(input);
    } else {
        const name = document.createElement("span");
        name.className = "title";
        name.textContent = f.name;
        head.append(name);
    }
    const count = document.createElement("span");
    count.className = "count";
    head.append(count);
    head.onclick = () => {
        clearTimeout(folderClick);
        folderClick = setTimeout(() => send("toggleFolder", { id: f.id }), 250);
    };
    head.ondblclick = (e) => { e.preventDefault(); clearTimeout(folderClick); renamingFolder = f.id; render(); };
    head.oncontextmenu = (e) => { e.preventDefault(); folderMenu(f, e); };
    head.ondragover = (e) => { if (dragFrom >= 0) { e.preventDefault(); head.classList.add("drop"); } };
    head.ondragleave = () => head.classList.remove("drop");
    head.ondrop = (e) => {
        e.preventDefault();
        head.classList.remove("drop");
        const id = Number(e.dataTransfer.getData("text/m82-tab"));
        dragFrom = -1;
        if (id) send("addToFolder", { id, to: f.id });
    };
    const list = document.createElement("ul");
    list.className = "children";
    li.append(head, list);
    return { el: li, list, count, n: 0 };
}

function folderMenu(f, e) {
    showMenu([
        { text: f.collapsed ? "Expand" : "Collapse", run: () => send("toggleFolder", { id: f.id }) },
        { text: "Rename Folder", run: () => { renamingFolder = f.id; render(); } },
        { text: "Ungroup Tabs", run: () => send("ungroup", { id: f.id }) },
        "-",
        { text: "Close All Tabs in Folder", run: () => send("closeFolder", { id: f.id }) },
    ], e);
}

const accents = ["#ff4433", "#ff8a00", "#ffd000", "#3ddc84", "#00c2d1", "#3d8bff", "#7c5cff", "#c86bff", "#ff4fa3", "#ffffff", "#a0a0a0", "#ff6b6b"];

function hsl(h) {
    const f = (n) => { const k = (n + h / 30) % 12; const v = .5 - .5 * Math.max(-1, Math.min(k - 3, 9 - k, 1)); return Math.round(v * 255).toString(16).padStart(2, "0"); };
    return `#${f(0)}${f(8)}${f(4)}`;
}

function applyAccent() {
    const c = state.accent || "";
    for (const k of ["--red", "--accent"]) {
        if (c) document.documentElement.style.setProperty(k, c);
        else document.documentElement.style.removeProperty(k);
    }
    const hex = $("#hex");
    if (document.activeElement !== hex) hex.value = c;
    document.querySelectorAll("#swatches button").forEach((b) => b.setAttribute("aria-pressed", String(b.dataset.c === c)));
}

$("#swatches").replaceChildren(...accents.map((c) => {
    const b = document.createElement("button");
    b.style.background = c;
    b.dataset.c = c;
    b.title = c;
    b.onclick = () => send("accent", { text: c });
    return b;
}));
$("#hue").oninput = (e) => send("accent", { text: hsl(+e.target.value) });
$("#hex").oninput = (e) => { if (/^#[0-9a-fA-F]{6}$/.test(e.target.value)) send("accent", { text: e.target.value }); };
$("#accentReset").onclick = () => send("accent", { text: "" });
$("#accentClose").onclick = () => { $("#accentPicker").hidden = true; };

function render() {
    applyAccent();
    const pinned = document.createDocumentFragment();
    const normal = document.createDocumentFragment();
    const folders = new Map((state.folders || []).map((f) => [f.id, f]));
    const groups = new Map();
    const split = !!current()?.split;
    const keep = renamingFolder && tabsEl.querySelector(".folder input");
    const cached = (t, i) => {
        const key = JSON.stringify([t, i, state.active, split]);
        const r = rows.get(t.id);
        const ik = iconKey(t);
        if (r && r.key === key && icons.has(ik)) nextIcons.set(ik, icons.get(ik));
        const li = r && r.key === key ? r.li : row(t, i);
        nextRows.set(t.id, { key, li });
        return li;
    };
    state.tabs.forEach((t, i) => {
        if (t.pinned) { pinned.append(cached(t, i)); return; }
        if (t.space !== state.space) return;
        if (keep) {
            if (rows.has(t.id)) nextRows.set(t.id, rows.get(t.id));
            if (icons.has(iconKey(t))) nextIcons.set(iconKey(t), icons.get(iconKey(t)));
            return;
        }
        const f = t.folder && folders.get(t.folder);
        if (!f) { normal.append(cached(t, i)); return; }
        let g = groups.get(f.id);
        if (!g) { g = folderGroup(f); groups.set(f.id, g); normal.append(g.el); }
        g.n++;
        g.count.textContent = g.n;
        if (!f.collapsed || t.id === state.active) g.list.append(cached(t, i));
    });
    rows = nextRows;
    icons = nextIcons;
    nextRows = new Map();
    nextIcons = new Map();
    renderSpaces();
    document.body.classList.toggle("private", state.space === -1);
    pinnedEl.replaceChildren(pinned);
    if (!keep) tabsEl.replaceChildren(normal);

    $("#back").disabled = !state.canBack;
    $("#forward").disabled = !state.canForward;
    $("#collapse").setAttribute("aria-pressed", String(state.collapsed));
    $("#resize").hidden = state.collapsed && !state.peeking;
    if (state.collapsed && !state.peeking) endEdit(false);
    document.querySelectorAll("#engines button").forEach((b) => {
        b.setAttribute("aria-checked", String(b.dataset.engine === state.engine));
    });
    const t = current();
    $("#host").textContent = t && t.url ? host(t.url) : "Search or enter address";
    const p = state.prompt;
    $("#prompt").hidden = !p;
    if (p) {
        $("#promptHost").textContent = p.host;
        $("#promptList").replaceChildren(...p.labels.map((l) => { const li = document.createElement("li"); li.textContent = l; return li; }));
        $("#allow").onclick = () => send("permission", { id: p.id, allow: true });
        $("#block").onclick = () => send("permission", { id: p.id, allow: false });
    }
    const star = $("#star");
    star.hidden = !t || !t.url || !/^https?:|^file:/.test(t.url);
    star.setAttribute("aria-pressed", String(!!state.bookmarked));
    star.title = state.bookmarked ? "Remove bookmark (⌘D)" : "Bookmark (⌘D)";
    const sv = state.save;
    $("#savepw").hidden = !sv;
    if (sv) {
        $("#pwTitle").textContent = sv.update ? `Update password for ${sv.host}?` : `Save password for ${sv.host}?`;
        $("#pwUser").textContent = `${sv.user || "No username"} · ••••••••`;
        $("#pwSave").textContent = sv.update ? "Update" : "Save";
        $("#pwSave").onclick = () => send("savePassword", { id: sv.id, mode: "save" });
        $("#pwLater").onclick = () => send("savePassword", { id: sv.id, mode: "dismiss" });
        $("#pwNever").onclick = () => send("savePassword", { id: sv.id, mode: "never" });
    }
    const fl = state.fill;
    $("#fillpw").hidden = !fl;
    if (fl) {
        $("#fillTitle").textContent = `Sign in to ${fl.host}?`;
        $("#fillUsers").replaceChildren(...fl.users.map((u, i) => {
            const b = document.createElement("button");
            b.textContent = `${u || "No username"} · ••••••••`;
            b.onclick = () => send("fillPassword", { id: i });
            return b;
        }));
        $("#fillLater").onclick = () => send("fillPassword", { id: -1 });
    }
    $("#notices").replaceChildren(...(state.notices || []).map((n) => {
        const el = document.createElement("div");
        el.className = "notice";
        const head = document.createElement("div");
        head.className = "head";
        const text = document.createElement("span");
        text.textContent = n.text;
        const x = document.createElement("button");
        x.className = "x";
        x.title = "Dismiss";
        x.innerHTML = closeIcon;
        x.onclick = () => send("notice", { id: n.id, allow: false });
        head.append(text, x);
        el.append(head);
        if (n.code) {
            const code = document.createElement("code");
            code.textContent = n.code;
            el.append(code);
        }
        if (n.action) {
            const b = document.createElement("button");
            b.className = "act";
            b.textContent = n.action;
            b.onclick = () => send("notice", { id: n.id, allow: true });
            el.append(b);
        }
        return el;
    }));
    const zoom = $("#zoom");
    zoom.hidden = !state.zoom || state.zoom === 100;
    zoom.textContent = `${state.zoom}%`;
}

function size(n) {
    if (n < 1024) return `${n} B`;
    const units = ["KB", "MB", "GB", "TB"];
    let i = -1;
    do { n /= 1024; i++; } while (n >= 1024 && i < units.length - 1);
    return `${n < 10 ? n.toFixed(1) : Math.round(n)} ${units[i]}`;
}

function info(d) {
    if (d.state === "done") return `${size(d.total || d.received)} · Done`;
    if (d.state === "canceled") return "Canceled";
    const total = d.total > 0 ? ` of ${size(d.total)}` : "";
    const speed = d.speed > 0 ? ` · ${size(d.speed)}/s` : "";
    return `${size(d.received)}${total}${speed}`;
}

function renderDownloads() {
    downloadsEl.replaceChildren(...downloads.map((d) => {
        const li = document.createElement("li");
        li.className = `dl ${d.state}`;
        li.title = d.path;
        const lead = document.createElement("span");
        lead.className = "file";
        if (d.state === "progress") {
            const ring = document.createElement("span");
            ring.className = d.total > 0 ? "ring" : "ring unknown";
            ring.style.setProperty("--p", d.total > 0 ? Math.floor((100 * d.received) / d.total) : 0);
            lead.append(ring);
        } else lead.innerHTML = fileIcon;
        const meta = document.createElement("span");
        meta.className = "meta";
        const name = document.createElement("span");
        name.className = "name";
        name.textContent = d.name;
        const sub = document.createElement("span");
        sub.className = "info";
        sub.textContent = info(d);
        meta.append(name, sub);
        li.append(lead, meta);
        const act = (op, glyph, title) => {
            const b = document.createElement("button");
            b.innerHTML = glyph;
            b.title = title;
            b.onclick = (e) => { e.stopPropagation(); send("download", { mode: op, download: d.id }); };
            li.append(b);
        };
        if (d.state === "done") act("reveal", folderIcon, "Show in folder");
        if (d.state === "progress") act("cancel", closeIcon, "Cancel");
        else act("remove", closeIcon, "Remove from list");
        if (d.state === "done") li.onclick = () => send("download", { mode: "open", download: d.id });
        return li;
    }));
}

const spacesEl = $("#spaces");
const menuEl = $("#menu");
const plusIcon = '<svg viewBox="0 0 16 16"><path d="M8 3v10M3 8h10"/></svg>';
let renaming = 0;
let renamingFolder = 0;

function renderSpaces() {
    if (renaming && spacesEl.querySelector("input")) return;
    const items = (state.spaces || []).map((w) => {
        if (w.id === renaming) {
            const input = document.createElement("input");
            input.value = w.name;
            input.spellcheck = false;
            const done = (keep) => {
                if (renaming !== w.id) return;
                renaming = 0;
                render();
                if (keep) send("renameSpace", { id: w.id, text: input.value });
                else send("content");
            };
            input.onkeydown = (e) => {
                if (e.key === "Enter") done(true);
                else if (e.key === "Escape") done(false);
            };
            input.onblur = () => done(true);
            setTimeout(() => { input.focus(); input.select(); }, 0);
            return input;
        }
        const b = document.createElement("button");
        if (w.private) {
            b.textContent = w.name;
        } else {
            b.className = "n";
            b.textContent = (state.spaces || []).indexOf(w) + 1;
        }
        b.title = w.private ? "Private tabs aren't saved to history (⌘⇧N)" : `${w.name} (⌃${b.textContent})`;
        b.classList.toggle("private", !!w.private);
        b.setAttribute("aria-current", String(w.id === state.space));
        b.onclick = () => send("space", { id: w.id });
        b.ondblclick = () => { if (!w.private) { renaming = w.id; render(); } };
        b.oncontextmenu = (e) => { e.preventDefault(); spaceMenu(w, e); };
        b.ondragover = (e) => { if (dragFrom >= 0 && !w.private && !state.tabs[dragFrom]?.private) { e.preventDefault(); b.classList.add("drop"); } };
        b.ondragleave = () => b.classList.remove("drop");
        b.ondrop = (e) => {
            e.preventDefault();
            b.classList.remove("drop");
            const id = Number(e.dataTransfer.getData("text/m82-tab"));
            dragFrom = -1;
            if (id) send("moveSpace", { id, to: w.id });
        };
        return b;
    });
    const add = document.createElement("button");
    add.id = "addSpace";
    add.title = "New workspace";
    add.innerHTML = plusIcon;
    add.onclick = () => send("newSpace");
    spacesEl.replaceChildren(...items, add);
    spacesEl.querySelector('[aria-current="true"]')?.scrollIntoView({ inline: "nearest" });
}

function showMenu(entries, e) {
    menuEl.replaceChildren(...entries.map((x) => {
        if (x === "-") return document.createElement("hr");
        if (x.label) { const d = document.createElement("div"); d.className = "label"; d.textContent = x.label; return d; }
        const b = document.createElement("button");
        b.textContent = x.text;
        b.onclick = () => { hideMenu(); x.run(); };
        return b;
    }));
    menuEl.hidden = false;
    const r = menuEl.getBoundingClientRect();
    menuEl.style.left = `${Math.max(4, Math.min(e.clientX, innerWidth - r.width - 4))}px`;
    menuEl.style.top = `${Math.max(4, Math.min(e.clientY, innerHeight - r.height - 4))}px`;
}

function hideMenu() {
    menuEl.hidden = true;
}

function tabMenu(t, e) {
    const entries = [];
    if (!t.private) entries.push({ text: t.pinned ? "Unpin Tab" : "Pin Tab", run: () => send("pin", { id: t.id }) });
    entries.push(
        { text: t.muted ? "Unmute Tab" : "Mute Tab", run: () => send("mute", { id: t.id }) },
        { text: "Duplicate Tab", run: () => send("duplicate", { id: t.id }) },
    );
    const sameSpace = (state.folders || []).filter((f) => f.space === t.space && f.id !== t.folder);
    if (t.folder) entries.push({ text: "Remove from Folder", run: () => send("leaveFolder", { id: t.id }) });
    else entries.push({ text: "New Folder with Tab", run: () => send("newFolder", { id: t.id }) });
    if (sameSpace.length && !t.pinned) sameSpace.forEach((f) => entries.push({ text: `Add to “${f.name}”`, run: () => send("addToFolder", { id: t.id, to: f.id }) }));
    if (t.split) entries.push({ text: "Exit Split View", run: () => send("unsplit") });
    else if (t.id !== state.active && state.active) entries.push({ text: "Split with Current Tab", run: () => send("split", { id: t.id }) });
    const others = t.private ? [] : (state.spaces || []).filter((w) => !w.private && (t.pinned || w.id !== t.space));
    if (others.length) {
        entries.push("-", { label: "Move to" });
        others.forEach((w) => entries.push({ text: w.name, run: () => send("moveSpace", { id: t.id, to: w.id }) }));
    }
    entries.push("-");
    if (!t.asleep) entries.push({ text: "Unload Tab", run: () => send("unload", { id: t.id }) });
    entries.push({ text: "Close Tab", run: () => send("close", { id: t.id, mode: "force" }) });
    showMenu(entries, e);
}

function spaceMenu(w, e) {
    if (w.private) return showMenu([{ text: "Close All Private Tabs", run: () => send("deleteSpace", { id: w.id }) }], e);
    const entries = [{ text: "Rename", run: () => { renaming = w.id; render(); } }];
    if (w.private || (state.spaces || []).filter((x) => !x.private).length > 1) entries.push({ text: "Delete Workspace", run: () => send("deleteSpace", { id: w.id }) });
    entries.push("-", { text: "New Workspace", run: () => send("newSpace") });
    showMenu(entries, e);
}

document.addEventListener("mousedown", () => send("dismiss"), true);
if (/Linux/.test(navigator.userAgent)) {
    document.documentElement.addEventListener("mouseenter", () => { if (state.collapsed && !state.peeking) send("peek", { allow: true }); });
    document.documentElement.addEventListener("mouseleave", (e) => {
        if (!state.peeking || e.clientX > 0 && e.clientX < innerWidth - 1 && e.clientY > 0 && e.clientY < innerHeight - 1) return;
        send("peek", { allow: false });
    });
}
document.addEventListener("mousedown", (e) => { if (!menuEl.hidden && !menuEl.contains(e.target)) hideMenu(); }, true);
document.addEventListener("keydown", (e) => { if (e.key === "Escape") hideMenu(); });
window.addEventListener("blur", hideMenu);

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

const omniEl = $("#omni");
const urlEl = $("#url");
const omni = omnibox(urlEl, $("#results"), { send, close: () => endEdit(true), chosen: () => endEdit(false) });

function startEdit() {
    hideMenu();
    findbar.hidden = true;
    find.value = "";
    lastFind = "";
    count.textContent = "";
    if (omniEl.hidden) {
        $("#address").hidden = true;
        omniEl.hidden = false;
        send("urlbar", { allow: true });
    }
    const t = current();
    omni.open(t && t.url ? t.url : "", []);
}

function endEdit(refocus) {
    if (omniEl.hidden) return;
    omniEl.hidden = true;
    $("#address").hidden = false;
    omni.clear();
    send("urlbar", { allow: false, mode: refocus ? "focus" : "" });
}

urlEl.addEventListener("blur", () => endEdit(false));
$("#address").onclick = startEdit;
$("#zoom").onclick = (e) => { e.stopPropagation(); send("zoomReset"); };
$("#star").onclick = (e) => { e.stopPropagation(); send("bookmark"); };
$("#back").onclick = () => send("back");
$("#forward").onclick = () => send("forward");
$("#reload").onclick = () => send("reload");
$("#collapse").onclick = () => send("toggleSidebar");
if (/Windows/.test(navigator.userAgent)) {
    $("#winctl").hidden = false;
    $("#winMin").onclick = () => send("window", { mode: "minimize" });
    $("#winMax").onclick = () => send("window", { mode: "maximize" });
    $("#winClose").onclick = () => send("window", { mode: "close" });
    const header = $("header");
    header.addEventListener("mousedown", (e) => { if (e.button === 0 && e.detail === 1 && !e.target.closest("button, #engines")) send("window", { mode: "drag" }); });
    header.addEventListener("dblclick", (e) => { if (!e.target.closest("button, #engines")) send("window", { mode: "maximize" }); });
}
document.querySelectorAll("#engines button").forEach((b) => {
    b.onclick = () => send("engine", { engine: b.dataset.engine });
});
document.querySelectorAll("footer [data-page]").forEach((b) => {
    b.onclick = () => send("page", { url: b.dataset.page });
});

(function boot() {
    if (!window.ipc) return setTimeout(boot, 16);
    window.ipc.on("state", (s) => { state = s; render(); });
    window.ipc.on("downloads", (d) => { downloads = d || []; renderDownloads(); });
    window.ipc.on("extensions", (list) => {
        $("#exts").replaceChildren(...(list || []).map((x) => {
            const b = document.createElement("button");
            b.title = x.name;
            if (x.icon) { const img = new Image(); img.src = x.icon; b.append(img); } else b.textContent = x.name.charAt(0).toUpperCase();
            b.onclick = () => send("extension", { text: x.id });
            return b;
        }));
    });
    window.ipc.on("renameFolder", (id) => { renamingFolder = id; render(); });
    window.ipc.on("find", () => openFind());
    window.ipc.on("urlbar", startEdit);
    window.ipc.on("results", (r) => omni.results(r));
    window.ipc.on("suggestions", (r) => omni.suggestions(r));
    window.ipc.on("accentPicker", () => { $("#accentPicker").hidden = false; });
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

const resizeEl = $("#resize");
let resizing = null;
resizeEl.addEventListener("pointerdown", (e) => {
    if (e.button !== 0) return;
    e.preventDefault();
    resizeEl.setPointerCapture(e.pointerId);
    resizing = { x: e.screenX, w: innerWidth, next: 0, frame: 0 };
});
resizeEl.addEventListener("pointermove", (e) => {
    if (!resizing) return;
    resizing.next = Math.round(resizing.w + resizing.x - e.screenX);
    if (resizing.frame) return;
    resizing.frame = requestAnimationFrame(() => {
        if (!resizing) return;
        resizing.frame = 0;
        send("sidebarWidth", { width: resizing.next });
    });
});
const endResize = () => {
    if (!resizing) return;
    if (resizing.next) send("sidebarWidth", { width: resizing.next, mode: "done" });
    resizing = null;
};
resizeEl.addEventListener("pointerup", endResize);
resizeEl.addEventListener("pointercancel", endResize);
resizeEl.addEventListener("dblclick", () => send("sidebarWidth", { width: 260, mode: "done" }));
