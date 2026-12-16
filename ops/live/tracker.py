"""Minimal BitTorrent tracker on 127.0.0.1:6969 for local-only test
transfers: every client that announces gets the other clients back."""
import http.server, socket, struct, urllib.parse

peers = {}


def bencode(x):
    if isinstance(x, int):
        return b"i%de" % x
    if isinstance(x, bytes):
        return b"%d:%s" % (len(x), x)
    if isinstance(x, dict):
        return b"d" + b"".join(bencode(k.encode()) + bencode(v) for k, v in sorted(x.items())) + b"e"


class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        q = urllib.parse.parse_qs(urllib.parse.urlparse(self.path).query, keep_blank_values=True, encoding="latin-1")
        h = q["info_hash"][0]
        me = ("127.0.0.1", int(q["port"][0]))
        peers.setdefault(h, set()).add(me)
        others = b"".join(socket.inet_aton(ip) + struct.pack(">H", p) for ip, p in peers[h] if (ip, p) != me)
        body = bencode({"interval": 30, "peers": others})
        self.send_response(200)
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *a):
        pass


http.server.HTTPServer(("127.0.0.1", 6969), H).serve_forever()
