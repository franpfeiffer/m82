"use strict";

const $ = (id) => document.getElementById(id);
const send = (op, args = {}) => window.ipc && window.ipc.emit("cmd", [{ op, ...args }]);

const el = (tag, cls, text) => {
    const e = document.createElement(tag);
    if (cls) e.className = cls;
    if (text !== undefined) e.textContent = text;
    return e;
};

const size = (b) => !b ? "—" : b >= 1 << 30 ? `${(b / (1 << 30)).toFixed(2)} GB` : `${Math.round(b / (1 << 20))} MB`;

function hint(r) {
    const parts = [r.host];
    if (r.active) parts.push("current tab");
    if (r.shared > 1) parts.push(`process shared by ${r.shared} tabs`);
    if (r.pid) parts.push(`pid ${r.pid}`);
    return parts.filter(Boolean).join(" · ");
}

function render(rows) {
    if (!rows || !rows.length) {
        $("rows").replaceChildren(el("div", "empty", "No awake tabs."));
        return;
    }
    $("rows").replaceChildren(...rows.map((r) => {
        const row = el("div", "row");
        const label = el("div", "label");
        label.append(el("span", "", r.title || r.host), el("span", "hint", hint(r)));
        label.title = r.title;
        const unload = el("button", "", "Unload");
        unload.onclick = () => send("unload", { id: r.id });
        row.append(label, el("span", "num", size(r.mem)), el("span", "num", r.pid ? `${r.cpu.toFixed(0)}%` : "—"), unload);
        return row;
    }));
}

$("close").onclick = () => send("close");

document.addEventListener("keydown", (e) => {
    if (e.key === "Escape") {
        e.preventDefault();
        send("close");
    }
});

(function boot() {
    if (!window.ipc) return setTimeout(boot, 16);
    window.ipc.on("tasks", render);
    send("ready");
})();
