((user, pass) => {
    const visible = (el) => el.offsetParent !== null || el.getClientRects().length > 0;
    const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value").set;
    const set = (el, v) => {
        if (!el || el.value || !v) return;
        setter.call(el, v);
        el.dispatchEvent(new Event("input", { bubbles: true }));
        el.dispatchEvent(new Event("change", { bubbles: true }));
    };
    const pw = [...document.querySelectorAll("input[type=password]")].find(visible);
    let field = null;
    for (const el of document.querySelectorAll("input")) {
        if (el === pw) break;
        if (visible(el) && (el.type === "email" || /^(text|tel|)$/.test(el.type))) field = el;
    }
    if (!pw) {
        const a = document.activeElement;
        if (a && a.tagName === "INPUT" && visible(a) && (a.type === "email" || /^(text|tel|)$/.test(a.type))) field = a;
    }
    set(field, user);
    set(pw, pass);
})
