const OPUS = 'audio/mp4; codecs="opus"';
const aac = (t) => /^\s*audio\/mp4/i.test(String(t)) && /mp4a\.40\.2\b/i.test(String(t));
const MS = window.MediaSource;
if (MS && window.SourceBuffer) {
    const sbp = SourceBuffer.prototype, state = new WeakMap();
    const busy = () => new DOMException("The SourceBuffer is still processing an append.", "InvalidStateError");
    const supported = MS.isTypeSupported.bind(MS);
    const convert = (t) => aac(t) && typeof AudioEncoder === "function" && !supported(t) && supported(OPUS);
    MS.isTypeSupported = (t) => supported(t) || convert(t);
    const add = MS.prototype.addSourceBuffer;
    MS.prototype.addSourceBuffer = function (t) {
        if (!convert(t)) {
            return add.call(this, t);
        }
        const sb = add.call(this, OPUS);
        state.set(sb, new Transcoder());
        return sb;
    };
    const change = sbp.changeType;
    sbp.changeType = function (t) {
        if (convert(t)) {
            change.call(this, OPUS);
            state.set(this, new Transcoder());
            return;
        }
        state.delete(this);
        return change.call(this, t);
    };
    const updating = Object.getOwnPropertyDescriptor(sbp, "updating").get;
    Object.defineProperty(sbp, "updating", {
        configurable: true,
        enumerable: true,
        get() {
            const s = state.get(this);
            return !!(s && s.busy) || updating.call(this);
        },
    });
    const append = sbp.appendBuffer;
    sbp.appendBuffer = function (data) {
        const s = state.get(this);
        if (!s) {
            return append.call(this, data);
        }
        if (s.busy || updating.call(this)) {
            throw busy();
        }
        const view = ArrayBuffer.isView(data) ? new Uint8Array(data.buffer, data.byteOffset, data.byteLength) : new Uint8Array(data);
        const gen = s.gen;
        s.busy = true;
        s.push(view.slice()).then((out) => {
            if (s.gen !== gen) {
                return;
            }
            s.busy = false;
            try {
                append.call(this, out);
            } catch (e) {
                console.warn("m82: aac append", e);
            }
        }, (e) => {
            if (s.gen !== gen) {
                return;
            }
            s.busy = false;
            console.warn("m82: aac", e);
            this.dispatchEvent(new Event("error"));
            this.dispatchEvent(new Event("updateend"));
        });
    };
    const abort = sbp.abort;
    sbp.abort = function () {
        const s = state.get(this);
        if (!s) {
            return abort.call(this);
        }
        const was = s.busy;
        s.gen++;
        s.busy = false;
        s.reset();
        abort.call(this);
        if (was) {
            this.dispatchEvent(new Event("abort"));
            this.dispatchEvent(new Event("updateend"));
        }
    };
    const remove = sbp.remove;
    sbp.remove = function (a, b) {
        const s = state.get(this);
        if (s && s.busy) {
            throw busy();
        }
        return remove.call(this, a, b);
    };
    const mc = navigator.mediaCapabilities;
    if (mc && mc.decodingInfo) {
        const info = mc.decodingInfo.bind(mc);
        mc.decodingInfo = (c) => c && c.audio && convert(c.audio.contentType) ? info({ ...c, audio: { ...c.audio, contentType: OPUS } }) : info(c);
    }
    const play = HTMLMediaElement.prototype.canPlayType;
    HTMLMediaElement.prototype.canPlayType = function (t) {
        return play.call(this, t) || (convert(t) ? "probably" : "");
    };
}
