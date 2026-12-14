(() => {
    if (window.__m82pw || !window.ipc) return;
    window.__m82pw = true;
    const send = (op, args) => window.ipc.emit("cmd", [Object.assign({ op }, args)]);
    const visible = (el) => el.offsetParent !== null || el.getClientRects().length > 0;
    const userish = (el) => el.tagName === "INPUT" && (el.type === "email" || /^(text|tel|)$/.test(el.type) && /user|mail|login|name|account|id/i.test(`${el.name} ${el.id} ${el.autocomplete}`));
    const inputs = (root) => {
        const out = [];
        const walk = (r) => {
            for (const el of r.querySelectorAll("*")) {
                if (el.tagName === "INPUT") out.push(el);
                if (el.shadowRoot) walk(el.shadowRoot);
            }
        };
        walk(root);
        return out;
    };
    const source = (e) => e.composedPath()[0] || e.target;
    const focused = () => {
        let a = document.activeElement;
        while (a && a.shadowRoot && a.shadowRoot.activeElement) a = a.shadowRoot.activeElement;
        return a;
    };
    const userFor = (pw, root) => {
        let found = null;
        for (const el of inputs(root || document)) {
            if (el === pw) break;
            if (visible(el) && (el.type === "email" || /^(text|tel|)$/.test(el.type))) found = el;
        }
        return found;
    };
    const capture = (root) => {
        root = root || document;
        const all = inputs(root);
        const filled = all.filter((e) => e.type === "password" && e.value);
        const pw = filled.find((e) => e.autocomplete === "new-password") || filled[filled.length - 1];
        if (pw) {
            const user = userFor(pw, pw.form || document);
            send("credential", { user: user ? user.value : "", pass: pw.value });
            return;
        }
        const user = all.find((e) => userish(e) && e.value && visible(e));
        if (user) send("credential", { user: user.value, pass: "" });
    };
    document.addEventListener("submit", (e) => capture(e.target), true);
    document.addEventListener("click", (e) => {
        const t = source(e);
        const b = t.closest && t.closest("button, input[type=submit], [role=button]");
        if (b) capture(b.form || b.closest("form") || document);
    }, true);
    document.addEventListener("keydown", (e) => {
        const t = source(e);
        if (e.key === "Enter" && t.tagName === "INPUT") capture(t.form || document);
    }, true);
    let audible = false;
    const playing = () => [...document.querySelectorAll("video, audio")].some((m) => !m.paused && !m.ended && !m.muted && m.volume > 0);
    const media = () => {
        const on = playing();
        if (on !== audible) send("audible", { allow: (audible = on) });
    };
    for (const ev of ["playing", "pause", "ended", "volumechange", "emptied"]) document.addEventListener(ev, media, true);
    media();
    const offer = (t) => {
        if (t && t.tagName === "INPUT" && (t.type === "password" || userish(t))) send("fill", {});
    };
    document.addEventListener("focusin", (e) => offer(source(e)), true);
    offer(focused());
})();
