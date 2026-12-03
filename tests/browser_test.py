#!/usr/bin/env python3
"""Load the built extension in real browsers and check that Ctrl + \\ fixes text.

Usage: python3 tests/browser_test.py firefox   (run scripts/build-extensions.py first)
Needs: pip install selenium, plus Firefox (and geckodriver) installed.
Chromium browsers are tested by tests/chromium_test.py (Chrome 137+ ignores --load-extension, so it uses CDP).
"""
import http.server, os, sys, threading, time
from selenium import webdriver
from selenium.webdriver.common.by import By
from selenium.webdriver.common.keys import Keys
from selenium.webdriver.common.action_chains import ActionChains

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
DIST = os.path.join(ROOT, "dist")
PAGE = b"<!doctype html><meta charset=utf-8><input id=a><textarea id=b></textarea><div id=c contenteditable></div>"
CASES = [("uvfdm", "\u0639\u0631\u0628\u064a\u0629"), ("hgsghl", "\u0627\u0644\u0633\u0644\u0627\u0645"), ("\u0639\u0631\u0628\u064a\u0629", "uvfdm")]


class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200); self.send_header("Content-Type", "text/html; charset=utf-8"); self.end_headers(); self.wfile.write(PAGE)
    def log_message(self, *a): pass


def make_driver(kind):
    if kind == "firefox":
        o = webdriver.FirefoxOptions(); o.add_argument("-headless")
        d = webdriver.Firefox(options=o)
        d.install_addon(os.path.join(DIST, "motshakleb-firefox.xpi"), temporary=True)
        return d
    raise SystemExit("only firefox is supported here; see tests/chromium_test.py")


def main():
    kind = sys.argv[1]
    srv = http.server.HTTPServer(("127.0.0.1", 0), H)
    threading.Thread(target=srv.serve_forever, daemon=True).start()
    d = make_driver(kind)
    fails = 0
    try:
        for mod_name, mod in (("Ctrl", Keys.CONTROL), ("Cmd", Keys.COMMAND)):
            for el_id in ("a", "b", "c"):
                for src, want in CASES:
                    d.get("http://127.0.0.1:%d/" % srv.server_port)
                    time.sleep(0.4)
                    el = d.find_element(By.ID, el_id)
                    el.click()
                    el.send_keys(src)
                    ActionChains(d).key_down(mod).send_keys("\\").key_up(mod).perform()
                    time.sleep(0.3)
                    got = el.get_attribute("value") if el_id != "c" else el.text
                    ok = got == want
                    fails += 0 if ok else 1
                    print(("PASS" if ok else "FAIL"), kind, mod_name, el_id, repr(src), "->", repr(got))
    finally:
        d.quit()
    print("failures:", fails)
    return 1 if fails else 0


if __name__ == "__main__":
    sys.exit(main())
