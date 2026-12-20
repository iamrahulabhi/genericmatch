"""Build the browser binary and copy the JavaScript runtime from the same Go SDK."""
from pathlib import Path
import gzip
import os
import shutil
import subprocess


def compress(source, destination):
    with source.open("rb") as input_file, destination.open("wb") as output_file:
        with gzip.GzipFile(filename="", mode="wb", fileobj=output_file, mtime=0) as archive:
            shutil.copyfileobj(input_file, archive)

ROOT = Path(__file__).resolve().parents[2]
OUT = ROOT / "web" / "public"
OUT.mkdir(exist_ok=True)
sdk = Path(subprocess.check_output(["go", "env", "GOROOT"], text=True).strip())
for relative in ("lib/wasm/wasm_exec.js", "misc/wasm/wasm_exec.js"):
    runtime = sdk / relative
    if runtime.is_file():
        break
else:
    raise SystemExit("Could not find wasm_exec.js in the installed Go SDK.")
subprocess.run(
    ["go", "build", "-o", str(OUT / "engine.wasm"), "./wasm"],
    cwd=ROOT, env={**os.environ, "GOOS": "js", "GOARCH": "wasm"}, check=True,
)
shutil.copyfile(runtime, OUT / "wasm_exec.js")
compress(OUT / "engine.wasm", OUT / "engine.wasm.gz")
index = ROOT / "data" / "processed" / "index.json"
if index.is_file():
    compress(index, OUT / "index.json.gz")
    (OUT / "index.json").unlink(missing_ok=True)

for filename in ("kendras.json", "pincodes.json"):
    locator_data = ROOT / "data" / "processed" / filename
    if locator_data.is_file():
        shutil.copyfile(locator_data, OUT / filename)
