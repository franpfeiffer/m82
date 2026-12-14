((user, pass) => {
    const visible = (el) => el.offsetParent !== null || el.getClientRects().length > 0;
    const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value").set;
    const set = (el, v) => {
        if (!el || !v || el.value === v) return;
        setter.call(el, v);
        el.dispatchEvent(new Event("input", { bubbles: true, composed: true }));
        el.dispatchEvent(new Event("change", { bubbles: true }));
        el.dispatchEvent(new KeyboardEvent("keyup", { bubbles: true, composed: true }));
    };
    const all = [];
    const walk = (r) => {
        for (const el of r.querySelectorAll("*")) {
            if (el.tagName === "INPUT") all.push(el);
            if (el.shadowRoot) walk(el.shadowRoot);
        }
    };
    walk(document);
    const texty = (el) => el.type === "email" || /^(text|tel|)$/.test(el.type);
    const pw = all.find((el) => el.type === "password" && visible(el));
    let field = null;
    for (const el of all) {
        if (el === pw) break;
        if (visible(el) && texty(el)) field = el;
    }
    if (!pw) {
        let a = document.activeElement;
        while (a && a.shadowRoot && a.shadowRoot.activeElement) a = a.shadowRoot.activeElement;
        if (a && a.tagName === "INPUT" && visible(a) && texty(a)) field = a;
    }
    set(field, user);
    set(pw, pass);
})
