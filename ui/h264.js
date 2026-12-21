const VP9 = "vp09.00.40.08";

const PRIMARIES = { 1: "bt709", 5: "bt470bg", 6: "smpte170m", 9: "bt2020" };
const TRANSFER = { 1: "bt709", 6: "smpte170m", 13: "iec61966-2-1", 16: "pq", 18: "hlg" };
const MATRICES = { 1: "bt709", 5: "bt470bg", 6: "smpte170m", 9: "bt2020-ncl" };

const s32 = (b, o) => u32(b, o) | 0;
const u64 = (b, o) => u32(b, o) * 4294967296 + u32(b, o + 4);
const scale = (b, box) => u32(b, box.body + (b[box.body] === 1 ? 20 : 12));

const table = (b, stbl) => {
    const stsz = child(b, stbl, "stsz"), stsc = child(b, stbl, "stsc"), stts = child(b, stbl, "stts");
    const stco = child(b, stbl, "stco"), co64 = child(b, stbl, "co64"), ctts = child(b, stbl, "ctts");
    const fixed = u32(b, stsz.body + 4), n = u32(b, stsz.body + 8);
    const chunks = stco
        ? Array.from({ length: u32(b, stco.body + 4) }, (_, i) => u32(b, stco.body + 8 + i * 4))
        : Array.from({ length: u32(b, co64.body + 4) }, (_, i) => u64(b, co64.body + 8 + i * 8));
    const runs = Array.from({ length: u32(b, stsc.body + 4) }, (_, i) => [u32(b, stsc.body + 8 + i * 12) - 1, u32(b, stsc.body + 12 + i * 12)]);
    const samples = [];
    for (let r = 0; r < runs.length; r++) {
        const last = r + 1 < runs.length ? runs[r + 1][0] : chunks.length;
        for (let c = runs[r][0]; c < last; c++) {
            let o = chunks[c];
            for (let k = 0; k < runs[r][1] && samples.length < n; k++) {
                const size = fixed || u32(b, stsz.body + 12 + samples.length * 4);
                samples.push({ offset: o, size, dts: 0, cts: 0, duration: 0 });
                o += size;
            }
        }
    }
    let i = 0, t = 0;
    for (let e = 0, m = u32(b, stts.body + 4); e < m; e++) {
        const count = u32(b, stts.body + 8 + e * 8), delta = u32(b, stts.body + 12 + e * 8);
        for (let k = 0; k < count && i < samples.length; k++, i++) {
            samples[i].dts = samples[i].cts = t;
            samples[i].duration = delta;
            t += delta;
        }
    }
    if (ctts) {
        i = 0;
        for (let e = 0, m = u32(b, ctts.body + 4); e < m; e++) {
            const count = u32(b, ctts.body + 8 + e * 8), off = s32(b, ctts.body + 12 + e * 8);
            for (let k = 0; k < count && i < samples.length; k++, i++) {
                samples[i].cts += off;
            }
        }
    }
    return samples.slice(0, i || samples.length);
};

const shift = (b, trak, timescale, movie) => {
    const elst = path(b, trak, "edts", "elst");
    if (!elst) {
        return 0;
    }
    const v1 = b[elst.body] === 1, size = v1 ? 20 : 12;
    let delay = 0;
    for (let e = 0, n = u32(b, elst.body + 4); e < n; e++) {
        const o = elst.body + 8 + e * size, dur = v1 ? u64(b, o) : u32(b, o), media = v1 ? s32(b, o + 12) : s32(b, o + 4);
        if (media === -1) {
            delay += dur;
        } else {
            return media - delay * timescale / movie;
        }
    }
    return 0;
};

const demux = (b) => {
    let moov = null;
    for (let o = 0; o < b.length;) {
        const h = header(b, o, b.length);
        if (!h) {
            break;
        }
        if (h.type === "moov") {
            moov = h;
        }
        o = h.end;
    }
    if (!moov) {
        throw new Error("mp4: no moov");
    }
    const movie = scale(b, child(b, moov, "mvhd"));
    const out = { duration: 0 };
    for (let o = moov.body; o < moov.end;) {
        const trak = header(b, o, moov.end);
        o = trak.end;
        const mdia = trak.type === "trak" && child(b, trak, "mdia"), stbl = mdia && path(b, mdia, "minf", "stbl");
        const stsd = stbl && child(b, stbl, "stsd"), entry = stsd && header(b, stsd.body + 8, stsd.end);
        if (!entry) {
            continue;
        }
        const mdhd = child(b, mdia, "mdhd"), timescale = scale(b, mdhd);
        const kind = tag(b, child(b, mdia, "hdlr").body + 8);
        const track = () => {
            const samples = table(b, stbl);
            const end = samples.length ? samples[samples.length - 1].dts + samples[samples.length - 1].duration : 0;
            out.duration = Math.max(out.duration, end / timescale);
            return { timescale, samples, shift: shift(b, trak, timescale, movie) };
        };
        if (kind === "vide" && !out.video && (entry.type === "avc1" || entry.type === "avc3")) {
            const avcC = child(b, entry, "avcC", 78), tkhd = child(b, trak, "tkhd");
            if (avcC) {
                out.video = { ...track(), avcC: b.slice(avcC.body, avcC.end), matrix: b.slice(tkhd.body + (b[tkhd.body] === 1 ? 52 : 40)).subarray(0, 36) };
            }
        } else if (kind === "soun" && !out.audio && entry.type === "mp4a") {
            try {
                const asc = audioConfig(b, entry);
                new AACDecoder(asc);
                out.audio = { ...track(), asc };
            } catch {
            }
        }
    }
    return out;
};

class H264 {
    constructor(module, extra) {
        const view = () => new DataView(this.x.memory.buffer);
        const wasi = {
            fd_write: (fd, iov, n, out) => {
                let t = 0;
                for (let i = 0; i < n; i++) {
                    t += view().getUint32(iov + i * 8 + 4, true);
                }
                view().setUint32(out, t, true);
                return 0;
            },
            fd_read: (fd, iov, n, out) => (view().setUint32(out, 0, true), 0),
            fd_close: () => 0,
            fd_seek: () => 0,
            fd_fdstat_get: () => 0,
            clock_time_get: (id, prec, out) => (view().setBigUint64(out, BigInt(Math.round(performance.now() * 1e6)), true), 0),
            environ_sizes_get: (count, size) => (view().setUint32(count, 0, true), view().setUint32(size, 0, true), 0),
            environ_get: () => 0,
        };
        this.x = new WebAssembly.Instance(module, { env: { emscripten_notify_memory_growth: () => {} }, wasi_snapshot_preview1: wasi }).exports;
        this.x._initialize();
        const p = this.copy(extra), r = this.x.h264_open(p, extra.length);
        this.x.free(p);
        if (r < 0) {
            throw new Error("h264: open " + r);
        }
    }
    copy(data) {
        const p = this.x.malloc(data.length);
        new Uint8Array(this.x.memory.buffer, p, data.length).set(data);
        return p;
    }
    send(data, time) {
        const p = this.copy(data);
        this.x.h264_send(p, data.length, time);
        this.x.free(p);
    }
    flush() {
        this.x.h264_send(0, 0, 0);
    }
    *frames() {
        for (let p; (p = this.x.h264_receive());) {
            const w = this.x.h264_width(), h = this.x.h264_height(), c = this.x.h264_color(), guess = h >= 720 ? 1 : 6;
            const pick = (v, names) => names[v] ? v : guess;
            this.color = [pick(c & 255, PRIMARIES), pick(c >> 8 & 255, TRANSFER), pick(c >> 16 & 255, MATRICES), c >> 24 & 1];
            const [pr, tr, mx, full] = this.color;
            const colorSpace = { primaries: PRIMARIES[pr], transfer: TRANSFER[tr], matrix: MATRICES[mx], fullRange: !!full };
            yield new VideoFrame(new Uint8Array(this.x.memory.buffer, p, w * h * 3 / 2), { format: "I420", codedWidth: w, codedHeight: h, timestamp: this.x.h264_pts(), colorSpace });
        }
    }
    close() {
        this.x.h264_close();
    }
}

const vp9Init = (w, h, matrix, [pr, tr, mx, range]) => bytes(
    box("ftyp", "iso6", be(4, 0), "iso6", "mp41"),
    box("moov",
        full("mvhd", 0, 0, zeros(8), be(4, 1000), zeros(4), be(4, 0x10000), be(2, 0x100), zeros(10), MATRIX, zeros(24), be(4, 2)),
        box("trak",
            full("tkhd", 0, 3, zeros(8), be(4, 1), zeros(16), zeros(8), matrix, be(4, w * 65536), be(4, h * 65536)),
            box("mdia",
                full("mdhd", 0, 0, zeros(8), be(4, 1000000), zeros(4), be(2, 0x55c4), zeros(2)),
                full("hdlr", 0, 0, zeros(4), "vide", zeros(12), "m82", zeros(1)),
                box("minf",
                    full("vmhd", 0, 1, zeros(8)),
                    box("dinf", full("dref", 0, 0, be(4, 1), full("url ", 0, 1))),
                    box("stbl",
                        full("stsd", 0, 0, be(4, 1), box("vp09", zeros(6), be(2, 1), zeros(16), be(2, w), be(2, h), be(4, 0x480000), be(4, 0x480000), zeros(4), be(2, 1), zeros(32), be(2, 0x18), be(2, 0xffff),
                            full("vpcC", 1, 0, be(1, 0), be(1, 40), be(1, 0x82 | range), be(1, pr), be(1, tr), be(1, mx), be(2, 0)))),
                        full("stts", 0, 0, zeros(4)),
                        full("stsc", 0, 0, zeros(4)),
                        full("stsz", 0, 0, zeros(8)),
                        full("stco", 0, 0, zeros(4)))))),
        box("mvex", full("trex", 0, 0, be(4, 1), be(4, 1), zeros(12)))));

const vp9Fragment = (seq, chunks) => {
    const trun = full("trun", 0, 0x701, be(4, chunks.length), zeros(4), chunks.map((c) => [be(4, c.duration), be(4, c.data.length), be(4, c.key ? 0x2000000 : 0x1010000)]));
    const moof = box("moof", full("mfhd", 0, 0, be(4, seq)), box("traf", full("tfhd", 0, 0x20000, be(4, 1)), full("tfdt", 1, 0, be(8, chunks[0].time)), trun));
    moof.set(be(4, moof.length + 8), moof.length - trun.length + 16);
    return bytes(moof, box("mdat", chunks.map((c) => c.data)));
};

const videoTrack = async (b, v, module, post, duration) => {
    const dec = new H264(module, v.avcC);
    const rate = v.samples.reduce((n, s) => n + s.size, 0) * 8 / Math.max(duration, 0.1);
    const fps = v.samples.length / Math.max(duration, 0.1);
    let enc = null, failed = null, seq = 0, key = -Infinity, pending = [];
    const emit = (end) => {
        if (!pending.length) {
            return;
        }
        pending.forEach((c, i) => {
            c.duration = Math.max(1, (i + 1 < pending.length ? pending[i + 1].time : end) - c.time);
        });
        post("video", vp9Fragment(++seq, pending));
        pending = [];
    };
    const encode = async (f) => {
        if (!enc) {
            enc = new VideoEncoder({
                output: (chunk) => {
                    const data = new Uint8Array(chunk.byteLength);
                    chunk.copyTo(data);
                    const time = Math.max(0, chunk.timestamp);
                    if (chunk.type === "key") {
                        emit(time);
                    }
                    pending.push({ time, data, key: chunk.type === "key", length: chunk.duration });
                },
                error: (e) => {
                    failed = e;
                },
            });
            enc.configure({ codec: VP9, width: f.codedWidth, height: f.codedHeight, bitrate: Math.max(800000, Math.round(rate * 1.5)), framerate: fps, latencyMode: "realtime" });
            post("video", vp9Init(f.codedWidth, f.codedHeight, v.matrix, dec.color));
        }
        const k = f.timestamp - key >= 2000000;
        if (k) {
            key = f.timestamp;
        }
        enc.encode(f, { keyFrame: k });
        f.close();
        while (enc.encodeQueueSize > 4 && !failed) {
            await new Promise((r) => enc.addEventListener("dequeue", r, { once: true }));
        }
        if (failed) {
            throw failed;
        }
    };
    for (const s of v.samples) {
        dec.send(b.subarray(s.offset, s.offset + s.size), Math.round((s.cts - v.shift) * 1e6 / v.timescale));
        for (const f of dec.frames()) {
            await encode(f);
        }
    }
    dec.flush();
    for (const f of dec.frames()) {
        await encode(f);
    }
    dec.close();
    if (!enc) {
        throw new Error("h264: no frames");
    }
    await enc.flush();
    enc.close();
    const last = pending[pending.length - 1];
    emit(last ? last.time + (last.length || 1e6 / fps) : 0);
};

const audioTrack = async (b, a, post) => {
    const tr = new Transcoder();
    tr.init = { timescale: a.timescale };
    tr.decoder = new AACDecoder(a.asc);
    post("audio", opusInit(tr.decoder.channels));
    for (let i = 0; i < a.samples.length; i += 128) {
        const batch = a.samples.slice(i, i + 128);
        const frag = await tr.fragment(batch[0].dts, batch.map((s) => ({ data: b.subarray(s.offset, s.offset + s.size), duration: s.duration })));
        if (frag.length) {
            post("audio", frag);
        }
    }
};

onmessage = async ({ data }) => {
    const post = (type, d) => postMessage({ type, data: d }, d ? [d.buffer] : []);
    try {
        const b = new Uint8Array(data.buf), m = demux(b);
        if (!m.video) {
            throw new Error("mp4: no h264");
        }
        postMessage({ type: "tracks", duration: m.duration, audio: !!m.audio });
        await Promise.all([videoTrack(b, m.video, data.module, post, m.duration), m.audio && audioTrack(b, m.audio, post)]);
        post("done");
    } catch (e) {
        postMessage({ type: "error", message: String(e && e.stack || e) });
    }
};
