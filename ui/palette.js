"use strict";

const q = document.getElementById("q");
const send = (op, args = {}) => window.ipc && window.ipc.emit("cmd", [{ op, ...args }]);
let height = 0;

const omni = omnibox(q, document.getElementById("list"), {
    send,
    close: () => send("close"),
    rendered: () => {
        const h = Math.ceil(document.body.getBoundingClientRect().height);
        if (h !== height) { height = h; send("height", { height: h }); }
    },
});

(function boot() {
    if (!window.ipc) return setTimeout(boot, 16);
    document.addEventListener("keydown", () => { if (document.activeElement !== q) q.focus(); }, true);
    window.ipc.on("open", (o) => {
        q.placeholder = o && o.mode === "new" ? "Open a new tab…" : "Search or enter address";
        omni.open(o && o.text, o && o.items);
    });
    window.ipc.on("results", (r) => omni.results(r));
    window.ipc.on("suggestions", (r) => omni.suggestions(r));
    send("ready");
})();
