"use strict";

const q = document.getElementById("q");
const title = document.getElementById("t");
let asking = false;
const send = (op, args = {}) => window.ipc && window.ipc.emit("cmd", [{ op, ...args }]);
let height = 0;

const omni = omnibox(q, document.getElementById("list"), {
    send,
    close: () => send("close"),
    rendered: () => measure(),
});

const measure = () => {
    const h = Math.ceil(document.body.getBoundingClientRect().height);
    if (h !== height) { height = h; send("height", { height: h }); }
};

const ask = (o) => {
    asking = true;
    omni.clear();
    title.hidden = false;
    title.querySelector("b").textContent = o.title || "";
    title.querySelector("span").textContent = o.message || "";
    q.type = o.secret ? "password" : "text";
    q.placeholder = o.title || "";
    q.value = "";
    q.focus();
    measure();
};

document.addEventListener("input", (e) => { if (asking) e.stopPropagation(); }, true);
document.addEventListener("keydown", (e) => {
    if (!asking || e.target !== q || e.isComposing) return;
    e.stopPropagation();
    if (e.key === "Enter") {
        e.preventDefault();
        if (q.value) send("answer", { text: q.value });
    } else if (e.key === "Escape") {
        e.preventDefault();
        send("close");
    }
}, true);

(function boot() {
    if (!window.ipc) return setTimeout(boot, 16);
    document.addEventListener("keydown", () => { if (document.activeElement !== q) q.focus(); }, true);
    window.ipc.on("open", (o) => {
        asking = false;
        title.hidden = true;
        q.type = "text";
        q.placeholder = o && o.mode === "new" ? "Open a new tab…" : "Search or enter address";
        omni.open(o && o.text, o && o.items);
    });
    window.ipc.on("ask", ask);
    window.ipc.on("results", (r) => omni.results(r));
    window.ipc.on("suggestions", (r) => omni.suggestions(r));
    send("ready");
})();
