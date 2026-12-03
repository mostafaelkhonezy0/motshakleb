#!/usr/bin/env python3
"""Load the built Chromium extension in real Chrome (or any Chromium browser) and check Ctrl/Cmd + \\.

Usage: python3 tests/chromium_test.py [browser-binary]   (run scripts/build-extensions.py first)
Needs: pip install websocket-client
"""
import http.server, json, os, subprocess, sys, tempfile, threading, time, urllib.request
import websocket

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
EXT = os.path.join(ROOT, "dist", "chromium")
PAGE = b"<!doctype html><meta charset=utf-8><input id=a><textarea id=b></textarea><div id=c contenteditable></div>"
CASES = [("uvfdm", "\u0639\u0631\u0628\u064a\u0629"), ("hgsghl", "\u0627\u0644\u0633\u0644\u0627\u0645"), ("\u0639\u0631\u0628\u064a\u0629", "uvfdm")]


class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200); self.send_header("Content-Type", "text/html; charset=utf-8"); self.end_headers(); self.wfile.write(PAGE)
    def log_message(self, *a): pass


class Cdp:
    def __init__(self, url): self.ws = websocket.create_connection(url); self.n = 0
    def __call__(self, method, **params):
        self.n += 1
        self.ws.send(json.dumps({"id": self.n, "method": method, "params": params}))
        while True:
            r = json.loads(self.ws.recv())
            if r.get("id") == self.n: return r
    def ev(self, expr): return self("Runtime.evaluate", expression=expr, returnByValue=True)["result"]["result"].get("value")


def main():
    binary = sys.argv[1] if len(sys.argv) > 1 else "google-chrome"
    srv = http.server.HTTPServer(("127.0.0.1", 0), H)
    threading.Thread(target=srv.serve_forever, daemon=True).start()
    port = 9411
    prof = tempfile.mkdtemp()
    p = subprocess.Popen([binary, "--headless=new", "--no-sandbox", "--disable-gpu", "--remote-debugging-port=%d" % port,
                          "--enable-unsafe-extension-debugging", "--user-data-dir=" + prof, "about:blank"],
                         stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    fails = 0
    try:
        for _ in range(40):
            try:
                v = json.load(urllib.request.urlopen("http://127.0.0.1:%d/json/version" % port)); break
            except Exception: time.sleep(0.5)
        b = Cdp(v["webSocketDebuggerUrl"])
        r = b("Extensions.loadUnpacked", path=EXT)
        print("loadUnpacked:", r.get("result") or r.get("error"))
        for mod_name, mod in (("Ctrl", 2), ("Cmd", 4)):
            for el_id in ("a", "b", "c"):
                for src, want in CASES:
                    req = urllib.request.Request("http://127.0.0.1:%d/json/new?http://127.0.0.1:%d/" % (port, srv.server_port), method="PUT")
                    pg = json.load(urllib.request.urlopen(req)); time.sleep(0.7)
                    c = Cdp(pg["webSocketDebuggerUrl"])
                    c.ev("document.getElementById('%s').focus()" % el_id)
                    c("Input.insertText", text=src)
                    c("Input.dispatchKeyEvent", type="rawKeyDown", modifiers=mod, key="\\", code="Backslash", windowsVirtualKeyCode=220)
                    c("Input.dispatchKeyEvent", type="keyUp", modifiers=mod, key="\\", code="Backslash", windowsVirtualKeyCode=220)
                    time.sleep(0.4)
                    got = c.ev("(e=>e.value!==undefined?e.value:e.textContent)(document.getElementById('%s'))" % el_id)
                    ok = got == want; fails += 0 if ok else 1
                    print("PASS" if ok else "FAIL", "chromium", mod_name, el_id, repr(src), "->", repr(got))
                    c.ws.close()
                    urllib.request.urlopen("http://127.0.0.1:%d/json/close/%s" % (port, pg["id"]))
    finally:
        p.kill()
    print("failures:", fails)
    return 1 if fails else 0


if __name__ == "__main__":
    sys.exit(main())
