"use strict";

const send = (op, args = {}) => window.ipc && window.ipc.emit("cmd", [{ op, ...args }]);

document.getElementById("expand").onclick = () => send("expand");
document.getElementById("close").onclick = () => send("close");

(function boot() {
    if (!window.ipc) return setTimeout(boot, 16);
    window.ipc.on("glance", (g) => {
        document.getElementById("title").textContent = g.title || g.host;
        document.getElementById("host").textContent = g.title ? g.host : "";
    });
    send("ready");
})();
