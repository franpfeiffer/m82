const MAX = 1_900_000;
const ID = /^[0-9a-f]{64}$/;
const DEVICE = /^[0-9a-f]{1,64}$/;
let ready;

function setup(db) {
    ready ??= db.batch([
        db.prepare("CREATE TABLE IF NOT EXISTS spaces (id TEXT PRIMARY KEY, auth TEXT NOT NULL)"),
        db.prepare("CREATE TABLE IF NOT EXISTS blobs (space TEXT NOT NULL, device TEXT NOT NULL, updated INTEGER NOT NULL, data BLOB NOT NULL, PRIMARY KEY (space, device))"),
    ]).catch((e) => { ready = undefined; throw e; });
    return ready;
}

async function sha(text) {
    const h = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(text));
    return [...new Uint8Array(h)].map((b) => b.toString(16).padStart(2, "0")).join("");
}

const fail = (status, text) => new Response(text, { status });

export default {
    async fetch(request, env) {
        const db = env.DB || Object.values(env).find((v) => v && typeof v.prepare === "function" && typeof v.batch === "function");
        if (!db) return fail(500, "bind a D1 database to this Worker");
        const parts = new URL(request.url).pathname.split("/").filter(Boolean);
        if (parts.length === 0) return new Response("m82 sync server");
        const [v, space, device] = parts;
        if (v !== "v1" || !ID.test(space || "") || parts.length > 3 || (device !== undefined && !DEVICE.test(device))) return fail(404, "not found");
        const token = (request.headers.get("Authorization") || "").replace(/^Bearer /, "");
        if (!ID.test(token)) return fail(401, "missing token");
        await setup(db);
        const auth = await sha(token);
        const row = await db.prepare("SELECT auth FROM spaces WHERE id = ?").bind(space).first();
        if (row && row.auth !== auth) return fail(403, "wrong passphrase");

        if (request.method === "GET" && !device) {
            const { results } = await db.prepare("SELECT device AS d, updated AS u FROM blobs WHERE space = ?").bind(space).run();
            return Response.json(results);
        }
        if (request.method === "GET") {
            const blob = await db.prepare("SELECT data FROM blobs WHERE space = ? AND device = ?").bind(space, device).first();
            if (!blob) return fail(404, "not found");
            return new Response(new Uint8Array(blob.data), { headers: { "Content-Type": "application/octet-stream" } });
        }
        if (request.method === "PUT" && device) {
            const body = await request.arrayBuffer();
            if (body.byteLength === 0 || body.byteLength > MAX) return fail(413, "too big");
            const stmts = [];
            if (!row) stmts.push(db.prepare("INSERT OR IGNORE INTO spaces (id, auth) VALUES (?, ?)").bind(space, auth));
            stmts.push(db.prepare("INSERT INTO blobs (space, device, updated, data) VALUES (?, ?, ?, ?) ON CONFLICT (space, device) DO UPDATE SET updated = MAX(excluded.updated, blobs.updated + 1), data = excluded.data").bind(space, device, Date.now(), body));
            await db.batch(stmts);
            return new Response("ok");
        }
        return fail(405, "method not allowed");
    },
};
