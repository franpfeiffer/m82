import base64, json, os, socket, struct, sys, urllib.parse, urllib.request


def target(port, which):
    def match(u):
        d = urllib.parse.unquote(u)
        if which == "sidebar":
            return u.startswith("data:") and 'id="tabs"' in d
        if which == "palette":
            return u.startswith("data:") and 'id="q"' in d
        if which == "glancebar":
            return u.startswith("data:") and 'id="expand"' in d
        if which == "settings":
            return u.startswith("data:") and '<title>m82 Settings</title>' in d
        if which == "tasks":
            return u.startswith("data:") and '<title>m82 Task Manager</title>' in d
        return not u.startswith(("data:", "devtools")) and which in u
    pages = json.load(urllib.request.urlopen(f"http://127.0.0.1:{port}/json"))
    return next(t for t in pages if t["type"] == "page" and match(t["url"]))


def call(port, which, method, params):
    t = target(port, which)
    host, path = t["webSocketDebuggerUrl"].split("//", 1)[1].split("/", 1)
    h, p = host.split(":")
    s = socket.create_connection((h, int(p)))
    s.settimeout(10)
    key = base64.b64encode(os.urandom(16)).decode()
    s.sendall(f"GET /{path} HTTP/1.1\r\nHost: {host}\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: {key}\r\nSec-WebSocket-Version: 13\r\nOrigin: http://127.0.0.1:{port}\r\n\r\n".encode())
    buf = b""
    while b"\r\n\r\n" not in buf:
        buf += s.recv(4096)
    data = json.dumps({"id": 1, "method": method, "params": params}).encode()
    mask = os.urandom(4)
    n = len(data)
    if n < 126:
        hdr = bytes([0x81, 0x80 | n])
    elif n < 65536:
        hdr = bytes([0x81, 0x80 | 126]) + struct.pack(">H", n)
    else:
        hdr = bytes([0x81, 0x80 | 127]) + struct.pack(">Q", n)
    s.sendall(hdr + mask + bytes(b ^ mask[i % 4] for i, b in enumerate(data)))

    def rx(k):
        o = b""
        while len(o) < k:
            o += s.recv(k - len(o))
        return o

    while True:
        _, b2 = rx(2)
        k = b2 & 0x7F
        if k == 126:
            k = struct.unpack(">H", rx(2))[0]
        elif k == 127:
            k = struct.unpack(">Q", rx(8))[0]
        m = json.loads(rx(k))
        if m.get("id") == 1:
            return m.get("result", m.get("error"))


def main():
    if len(sys.argv) < 4:
        sys.exit("usage: cdp.py PORT sidebar|palette|<url part> EXPR | PORT TARGET -m METHOD JSON")
    port, which = sys.argv[1], sys.argv[2]
    try:
        if sys.argv[3] == "-m":
            print(json.dumps(call(port, which, sys.argv[4], json.loads(sys.argv[5] if len(sys.argv) > 5 else "{}"))))
        else:
            r = call(port, which, "Runtime.evaluate", {"expression": sys.argv[3], "returnByValue": True})
            print(json.dumps(r.get("result", {}).get("value", r)))
    except StopIteration:
        sys.exit("no matching target")
    except OSError as e:
        sys.exit(f"cannot reach 127.0.0.1:{port}: {e}")


main()
