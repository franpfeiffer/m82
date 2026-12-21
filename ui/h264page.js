const proto = HTMLMediaElement.prototype;
const SRC = Object.getOwnPropertyDescriptor(proto, "src");
const CURRENT = Object.getOwnPropertyDescriptor(proto, "currentSrc");
const PLAY = proto.play;
const CAN = proto.canPlayType;
const SET = Element.prototype.setAttribute;
const VIDEO = 'video/mp4; codecs="vp09.00.40.08"';
const AUDIO = 'audio/mp4; codecs="opus"';
const state = new WeakMap();
let module, script;

const compile = () => module = module || WebAssembly.compile(Uint8Array.from(atob(WASM), (c) => c.charCodeAt(0)));

const drop = (v) => {
    const s = state.get(v);
    if (s) {
        state.delete(v);
        s.worker && s.worker.terminate();
        s.url && URL.revokeObjectURL(s.url);
    }
};

const fail = (v, s) => {
    s.failed = true;
    s.worker && s.worker.terminate();
    SRC.set.call(v, s.src);
};

const feed = (v, s, ms) => {
    const sb = {}, queue = { video: [], audio: [] };
    let done = false;
    const pump = () => {
        if (ms.readyState !== "open") {
            return;
        }
        for (const k in sb) {
            if (!sb[k].updating && queue[k].length) {
                sb[k].appendBuffer(queue[k].shift());
            }
        }
        if (done && Object.keys(sb).every((k) => !sb[k].updating && !queue[k].length)) {
            ms.endOfStream();
        }
    };
    s.worker.onmessage = ({ data: m }) => {
        if (m.type === "tracks") {
            ms.duration = m.duration;
            sb.video = ms.addSourceBuffer(VIDEO);
            if (m.audio) {
                sb.audio = ms.addSourceBuffer(AUDIO);
            }
            Object.values(sb).forEach((b) => b.addEventListener("updateend", pump));
        } else if (m.type === "error") {
            console.warn("m82 h264:", m.message);
            if (sb.video) {
                done = true;
                s.worker.terminate();
            } else {
                fail(v, s);
            }
        } else if (m.type === "done") {
            done = true;
            s.worker.terminate();
        } else {
            queue[m.type].push(m.data);
        }
        pump();
    };
};

const rescue = (v) => {
    let s = state.get(v);
    if (s) {
        return s.ready;
    }
    s = { src: SRC.get.call(v) || CURRENT.get.call(v) };
    state.set(v, s);
    s.ready = (async () => {
        const [buf, mod] = await Promise.all([fetch(s.src).then((r) => r.arrayBuffer()), compile()]);
        if (state.get(v) !== s) {
            return;
        }
        script = script || URL.createObjectURL(new Blob([WORKER], { type: "text/javascript" }));
        s.worker = new Worker(script);
        const ms = new MediaSource();
        s.url = URL.createObjectURL(ms);
        ms.addEventListener("sourceopen", () => {
            feed(v, s, ms);
            s.worker.postMessage({ buf, module: mod }, [buf]);
        }, { once: true });
        SRC.set.call(v, s.url);
    })();
    s.ready.catch((e) => {
        console.warn("m82 h264:", e);
        if (state.get(v) === s) {
            fail(v, s);
        }
    });
    return s.ready;
};

const unsupported = (v) => v instanceof HTMLVideoElement && v.error && v.error.code === MediaError.MEDIA_ERR_SRC_NOT_SUPPORTED;
const rescuable = (v) => {
    const s = state.get(v);
    return !(s && s.failed) && /^(blob|https?):/.test(SRC.get.call(v) || CURRENT.get.call(v) || "");
};

const catcher = (e) => {
    const v = e.target;
    if (unsupported(v) && rescuable(v)) {
        e.stopImmediatePropagation();
        rescue(v);
    }
};
const watched = new WeakSet();
const watch = (v) => {
    if (!watched.has(v)) {
        watched.add(v);
        v.addEventListener("error", catcher, true);
    }
};
addEventListener("error", catcher, true);

Object.defineProperty(proto, "src", {
    configurable: true,
    enumerable: true,
    get() {
        const s = state.get(this);
        return s && !s.failed ? s.src : SRC.get.call(this);
    },
    set(u) {
        drop(this);
        watch(this);
        SRC.set.call(this, u);
    },
});

Object.defineProperty(proto, "currentSrc", {
    configurable: true,
    enumerable: true,
    get() {
        const s = state.get(this);
        return s && !s.failed ? s.src : CURRENT.get.call(this);
    },
});

proto.setAttribute = function (name, value) {
    if (String(name).toLowerCase() === "src") {
        drop(this);
        watch(this);
    }
    return SET.call(this, name, value);
};

proto.play = function () {
    const v = this;
    return PLAY.call(v).catch((e) => {
        if (e && e.name === "NotSupportedError" && unsupported(v) && rescuable(v)) {
            return rescue(v).then(() => PLAY.call(v));
        }
        throw e;
    });
};

proto.canPlayType = function (t) {
    const r = CAN.call(this, t);
    return !r && /^video\/mp4/i.test(t) && /avc[13]|mp4a/i.test(t) ? "probably" : r;
};
