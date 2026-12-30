# 构建时从本仓库最新 plugins-* Release 下载作者 .lpp 插件包并校验 SHA256。
import hashlib
import os
import time
import json
import pathlib
import urllib.request

headers = {"Accept": "application/vnd.github+json", "User-Agent": "litepan-build"}
token = os.environ.get("GITHUB_TOKEN", "").strip()
if token:
    headers["Authorization"] = f"Bearer {token}"
req = urllib.request.Request(
    "https://api.github.com/repos/workerspages/LitePan/releases?per_page=20",
    headers=headers,
)
for attempt in range(5):
    try:
        releases = json.load(urllib.request.urlopen(req))
        break
    except urllib.error.HTTPError as e:
        if e.code not in (403, 429) or attempt == 4:
            raise
        print(f"GitHub API {e.code}, retry in {15 * (attempt + 1)}s")
        time.sleep(15 * (attempt + 1))
rel = next((r for r in releases if r["tag_name"].startswith("plugins-") and not r["draft"]), None)
if rel is None:
    raise SystemExit("no plugins-* release found")
print("plugins release:", rel["tag_name"])
count = 0
for asset in rel["assets"]:
    if not asset["name"].endswith(".lpp"):
        continue
    data = urllib.request.urlopen(asset["browser_download_url"]).read()
    digest = asset.get("digest") or ""
    if digest.startswith("sha256:") and hashlib.sha256(data).hexdigest() != digest[7:]:
        raise SystemExit(f"sha256 mismatch: {asset['name']}")
    pathlib.Path("/dist", asset["name"]).write_bytes(data)
    print("downloaded", asset["name"], len(data))
    count += 1
if count == 0:
    raise SystemExit("no .lpp assets in release")
