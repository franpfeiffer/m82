"use strict";

function omnibox(q, list, opts) {
    const searchIcon = '<svg viewBox="0 0 16 16"><circle cx="7" cy="7" r="4.5"/><path d="m10.5 10.5 3 3"/></svg>';
    const globeIcon = '<svg viewBox="0 0 16 16"><circle cx="8" cy="8" r="5.5"/><path d="M2.5 8h11M8 2.5c1.6 1.8 1.6 9.2 0 11M8 2.5c-1.6 1.8-1.6 9.2 0 11"/></svg>';
    const starIcon = '<svg viewBox="0 0 16 16"><path d="m8 2 1.8 3.8 4.2.5-3.1 2.9.8 4.1L8 11.3l-3.7 2 .8-4.1L2 6.3l4.2-.5z"/></svg>';
    const boltIcon = '<svg viewBox="0 0 16 16"><path d="M9 1.5 3.5 9H8l-1 5.5L12.5 7H8z"/></svg>';
    const kinds = { tab: "Switch to tab", history: "History", bookmark: "Bookmark", page: "Chromium", command: "Command", search: "", url: "" };
    const send = opts.send;
    let seq = 0;
    let base = [];
    let suggestions = [];
    let selected = 0;
    let pointer = { x: -1, y: -1 };
    let typed = "";
    let inline = false;

    const looksLikeURL = (s) => /^[a-z][a-z0-9+.-]*:\/\//i.test(s) || /^(chrome|about):/i.test(s) || /^[^\s]+\.[a-z]{2,}(\/|$|:|\?)/i.test(s) || /^localhost(:\d+)?/i.test(s);

    function rows() {
        const text = q.value.trim();
        const out = [];
        if (text && !(base[0] && base[0].label === "Shortcut")) out.push({ kind: looksLikeURL(text) ? "url" : "search", title: text, primary: true });
        const seen = new Set(base.map((i) => i.title.toLowerCase()));
        return out.concat(base, suggestions.filter((s) => s.title.toLowerCase() !== text.toLowerCase() && !seen.has(s.title.toLowerCase())));
    }

    function render() {
        const items = rows();
        selected = Math.min(selected, Math.max(items.length - 1, 0));
        list.replaceChildren(...items.map((it, i) => {
            const li = document.createElement("li");
            li.setAttribute("aria-selected", String(i === selected));
            const glyph = it.kind === "search" ? searchIcon : it.kind === "bookmark" ? starIcon : it.kind === "command" ? boltIcon : globeIcon;
            const main = it.primary && it.kind === "search" ? `Search “${it.title}”` : it.title || it.url;
            const sub = it.primary || it.kind === "search" || it.kind === "command" ? "" : it.url;
            li.innerHTML = `${glyph}<span class="text"><span class="main"></span><span class="sub"></span></span><span class="kind"></span>`;
            li.querySelector(".main").textContent = main;
            li.querySelector(".sub").textContent = sub;
            li.querySelector(".kind").textContent = it.label || kinds[it.kind] || "";
            li.onmousemove = (e) => {
                if (e.screenX === pointer.x && e.screenY === pointer.y) return;
                pointer = { x: e.screenX, y: e.screenY };
                if (selected !== i) { selected = i; mark(); }
            };
            li.onmousedown = (e) => { e.preventDefault(); choose(it); };
            return li;
        }));
        if (opts.rendered) opts.rendered();
    }

    function mark() {
        [...list.children].forEach((li, i) => li.setAttribute("aria-selected", String(i === selected)));
    }

    function choose(it) {
        if (!it) {
            if (!q.value.trim()) return;
            send("go", { text: q.value.trim() });
        } else if (it.kind === "tab") send("tab", { id: it.id });
        else if (it.kind === "command") send("command", { text: it.action });
        else if (it.primary || it.kind === "search") send("go", { text: it.title });
        else send("go", { url: it.url });
        if (opts.chosen) opts.chosen();
    }

    function complete(full) {
        if (!inline || !full || q.value !== typed) return;
        if (full.length <= typed.length || !full.toLowerCase().startsWith(typed.toLowerCase())) return;
        if (q.selectionStart !== typed.length || q.selectionEnd !== typed.length) return;
        q.value = typed + full.slice(typed.length);
        q.setSelectionRange(typed.length, q.value.length);
    }

    q.addEventListener("input", (e) => {
        seq++;
        typed = q.value;
        inline = !e.isComposing && !(e.inputType || "").startsWith("delete") && q.selectionStart === q.value.length;
        selected = 0;
        const t = q.value.trim().toLowerCase();
        suggestions = t ? suggestions.filter((s) => s.title.toLowerCase().startsWith(t)) : [];
        if (!t) base = [];
        render();
        send("query", { seq, text: q.value });
    });

    q.addEventListener("keydown", (e) => {
        if (e.isComposing || e.keyCode === 229) return;
        const n = list.children.length;
        if (e.key === "ArrowDown") { e.preventDefault(); if (n) { selected = (selected + 1) % n; mark(); } }
        else if (e.key === "ArrowUp") { e.preventDefault(); if (n) { selected = (selected - 1 + n) % n; mark(); } }
        else if (e.key === "Enter") { e.preventDefault(); choose(rows()[selected]); }
        else if (e.key === "Escape") {
            e.preventDefault();
            e.stopPropagation();
            if (q.selectionStart !== q.selectionEnd && q.selectionEnd === q.value.length && q.value !== typed) {
                q.value = typed;
                render();
            } else opts.close();
        }
    });

    document.addEventListener("mousemove", (e) => { if (pointer.x < 0) pointer = { x: e.screenX, y: e.screenY }; }, true);

    return {
        open(text, items) {
            seq++;
            base = items || [];
            suggestions = [];
            selected = 0;
            inline = false;
            q.value = text || "";
            typed = q.value;
            render();
            q.focus();
            q.select();
        },
        clear() {
            seq++;
            base = [];
            suggestions = [];
            list.replaceChildren();
        },
        results(r) {
            if (r.seq !== seq) return;
            base = r.items || [];
            complete(r.complete);
            render();
        },
        suggestions(r) {
            if (r.seq !== seq) return;
            suggestions = r.items || [];
            render();
        },
    };
}
