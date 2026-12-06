(() => {
    if (window.__m82popup) return;
    window.__m82popup = true;
    const open = window.open;
    window.open = function (url, name, features) {
        if (typeof features === "string") features = features.split(",").filter((f) => !/^\s*(left|top|screenx|screeny)\s*=/i.test(f)).join(",");
        return open.call(this, url, name, features);
    };
})();
