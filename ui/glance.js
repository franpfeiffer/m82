(() => {
    if (window.__m82glance) return;
    window.__m82glance = true;
    let veil = null;
    window.__m82dim = (on) => {
        if (!on) {
            if (veil) veil.remove();
            veil = null;
            return;
        }
        if (veil) return;
        veil = document.createElement("div");
        veil.style.cssText = "position:fixed;inset:0;z-index:2147483647;background:rgba(0,0,0,.4);-webkit-backdrop-filter:blur(3px);backdrop-filter:blur(3px)";
        document.documentElement.append(veil);
    };
    addEventListener("click", (e) => {
        if (!e.altKey || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey) return;
        const a = e.composedPath().find((n) => n instanceof HTMLAnchorElement && n.href);
        if (!a || !/^https?:/i.test(a.href)) return;
        e.preventDefault();
        e.stopImmediatePropagation();
        window.ipc && window.ipc.emit("cmd", [{ op: "glance", url: a.href }]);
    }, true);
})();
