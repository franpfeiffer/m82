"use strict";

const $ = (id) => document.getElementById(id);
const send = (op, args = {}) => window.ipc && window.ipc.emit("cmd", [{ op, ...args }]);
const run = (text) => send("command", { text });
let armed = 0;

const toggle = (id, on) => {
    const b = $(id);
    b.textContent = on ? "On" : "Off";
    b.classList.toggle("on", on);
    b.onclick = () => send(id, { allow: !on });
};

const button = (text, fn, on) => {
    const b = document.createElement("button");
    b.textContent = text;
    b.classList.toggle("on", !!on);
    b.onclick = fn;
    return b;
};

const minutes = (n) => (n === 0 ? "Never" : n < 60 ? `After ${n} minutes` : `After ${n / 60} hour${n === 60 ? "" : "s"}`);

function render(st) {
    $("engines").replaceChildren(...st.engines.map((e) => button(e.name, () => send("engine", { text: e.id }), e.id === st.engine)));

    $("defaultRow").hidden = !st.canDefault;
    $("default").hidden = st.default;
    $("defaultHint").textContent = st.default ? "m82 is your default browser." : "Open links from other apps in m82.";

    $("accent").value = st.accent || getComputedStyle(document.documentElement).getPropertyValue("--accent").trim() || "#4f6bed";

    const unload = $("unload");
    unload.replaceChildren(...st.unloads.map((n) => {
        const o = document.createElement("option");
        o.value = String(n);
        o.textContent = minutes(n);
        return o;
    }));
    unload.value = String(st.unload);

    toggle("av1", st.av1);
    toggle("shared", st.shared);
    toggle("gpu", st.gpu);

    $("downloads").textContent = st.downloads;
    $("downloads").title = st.downloads;

    const controls = $("syncControls");
    if (!st.sync) {
        $("syncTitle").textContent = "Sync is off";
        $("syncHint").textContent = "Sync bookmarks, history, passwords, spaces and pinned tabs between computers.";
        controls.replaceChildren(button("Use a Server…", () => run("sync:server")), button("Use a Folder…", () => run("sync:setup")));
    } else if (st.syncLocked) {
        $("syncTitle").textContent = "Sync is paused";
        $("syncHint").textContent = st.sync;
        controls.replaceChildren(button("Enter Passphrase…", () => run("sync:unlock")), button("Turn Off", () => run("sync:off")));
    } else {
        $("syncTitle").textContent = "Sync is on";
        $("syncHint").textContent = st.sync;
        $("syncHint").title = st.sync;
        controls.replaceChildren(button("Sync Now", () => run("sync:now")), button("Turn Off", () => run("sync:off")));
    }

    $("imports").replaceChildren(...(st.imports || []).map((i) => button(i.name, () => run(i.id))));
    $("version").textContent = `m82 ${st.version || "dev"}`;
}

$("close").onclick = () => send("close");
$("unload").onchange = (e) => send("unload", { to: Number(e.target.value) });
$("default").onclick = () => run("default");
$("accent").onchange = (e) => send("accent", { text: e.target.value });
$("accentReset").onclick = () => send("accent", { text: "" });
$("downloadsChange").onclick = () => send("downloads");
$("chromium").onclick = () => { run("chromium"); send("close"); };

for (const b of document.querySelectorAll("[data-clear]")) {
    const label = b.textContent;
    b.onclick = () => {
        if (b.dataset.clear === "all" && armed !== 1) {
            armed = 1;
            b.textContent = "Click to Confirm";
            setTimeout(() => { armed = 0; b.textContent = label; }, 3000);
            return;
        }
        armed = 0;
        b.textContent = label;
        run(`clear:${b.dataset.clear}`);
    };
}

document.addEventListener("keydown", (e) => {
    if (e.key === "Escape") {
        e.preventDefault();
        send("close");
    }
});
window.addEventListener("focus", () => send("refresh"));

(function boot() {
    if (!window.ipc) return setTimeout(boot, 16);
    window.ipc.on("settings", render);
    send("ready");
})();
