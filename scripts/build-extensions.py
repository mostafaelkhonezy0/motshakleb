#!/usr/bin/env python3
"""Build the browser extension packages from chrome-extension/ into dist/.

  motshakleb-chrome-extension.zip  Chromium (Chrome, Edge, Brave, Opera, Vivaldi, Arc...), manifest v3
  motshakleb-firefox.xpi           Firefox, manifest v2 (works without extra host-permission prompts)
  safari-src/                      the source the Safari converter uses (manifest v3, no service worker key issues)
"""
import json, os, shutil, sys, zipfile

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SRC = os.path.join(ROOT, "chrome-extension")
DIST = os.path.join(ROOT, "dist")
FILES = ["content.js", "background.js", "popup.html", "icon16.png", "icon48.png", "icon128.png"]


def load_manifest():
    with open(os.path.join(SRC, "manifest.json"), encoding="utf-8") as f:
        return json.load(f)


def firefox_manifest(m):
    ff = {
        "manifest_version": 2,
        "name": m["name"],
        "version": m["version"],
        "description": m["description"],
        "icons": m["icons"],
        "browser_action": m["action"],
        "content_scripts": m["content_scripts"],
        "permissions": ["contextMenus", "activeTab", "<all_urls>"],
        "background": {"scripts": ["background.js"], "persistent": False},
        "commands": m["commands"],
        "browser_specific_settings": {
            "gecko": {"id": "motshakleb@mostafaelkhonezy0.github.io", "strict_min_version": "91.0"}
        },
    }
    return ff


def write_zip(path, manifest):
    with zipfile.ZipFile(path, "w", zipfile.ZIP_DEFLATED) as z:
        z.writestr("manifest.json", json.dumps(manifest, ensure_ascii=False, indent=2))
        for name in FILES:
            z.write(os.path.join(SRC, name), name)


def main():
    shutil.rmtree(DIST, ignore_errors=True)
    os.makedirs(DIST)
    m = load_manifest()
    write_zip(os.path.join(DIST, "motshakleb-chrome-extension.zip"), m)
    write_zip(os.path.join(DIST, "motshakleb-firefox.xpi"), firefox_manifest(m))
    # unpacked copies for tests and the Safari converter
    for name, man in (("chromium", m), ("firefox", firefox_manifest(m)), ("safari", m)):
        d = os.path.join(DIST, name)
        os.makedirs(d)
        with open(os.path.join(d, "manifest.json"), "w", encoding="utf-8") as f:
            json.dump(man, f, ensure_ascii=False, indent=2)
        for fn in FILES:
            shutil.copy(os.path.join(SRC, fn), d)
    print("built:", sorted(os.listdir(DIST)))


if __name__ == "__main__":
    sys.exit(main())
