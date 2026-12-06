(() => {
    if (window.__m82pw || !window.ipc) return;
    window.__m82pw = true;
    const send = (op, args) => window.ipc.emit("cmd", [Object.assign({ op }, args)]);
    const visible = (el) => el.offsetParent !== null || el.getClientRects().length > 0;
    const userish = (el) => el.tagName === "INPUT" && (el.type === "email" || /^(text|tel|)$/.test(el.type) && /user|mail|login|name|account|id/i.test(`${el.name} ${el.id} ${el.autocomplete}`));
    const userFor = (pw, root) => {
        let found = null;
        for (const el of (root || document).querySelectorAll("input")) {
            if (el === pw) break;
            if (visible(el) && (el.type === "email" || /^(text|tel|)$/.test(el.type))) found = el;
        }
        return found;
    };
    const capture = (root) => {
        root = root || document;
        const filled = [...root.querySelectorAll("input[type=password]")].filter((e) => e.value);
        const pw = filled.find((e) => e.autocomplete === "new-password") || filled[filled.length - 1];
        if (pw) {
            const user = userFor(pw, pw.form || document);
            send("credential", { user: user ? user.value : "", pass: pw.value });
            return;
        }
        const user = [...root.querySelectorAll("input")].find((e) => userish(e) && e.value && visible(e));
        if (user) send("credential", { user: user.value, pass: "" });
    };
    document.addEventListener("submit", (e) => capture(e.target), true);
    document.addEventListener("click", (e) => {
        const b = e.target.closest && e.target.closest("button, input[type=submit], [role=button]");
        if (b) capture(b.form || b.closest("form") || document);
    }, true);
    document.addEventListener("keydown", (e) => {
        if (e.key === "Enter" && e.target.tagName === "INPUT") capture(e.target.form || document);
    }, true);
    let audible = false;
    const playing = () => [...document.querySelectorAll("video, audio")].some((m) => !m.paused && !m.ended && !m.muted && m.volume > 0);
    const media = () => {
        const on = playing();
        if (on !== audible) send("audible", { allow: (audible = on) });
    };
    for (const ev of ["playing", "pause", "ended", "volumechange", "emptied"]) document.addEventListener(ev, media, true);
    media();
    document.addEventListener("focusin", (e) => {
        const t = e.target;
        if (t.tagName === "INPUT" && (t.type === "password" || userish(t))) send("fill", {});
    }, true);
})();
