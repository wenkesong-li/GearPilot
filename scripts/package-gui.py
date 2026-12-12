"""使用 WiX 3.14 为当前用户构建 Windows x64 MSI。"""
from pathlib import Path
import os
import shutil
import subprocess
import sys
import hashlib
import urllib.request
import zipfile


def main():
    root = Path(__file__).resolve().parent.parent
    dist = root / "dist"
    version = subprocess.check_output(
        [sys.executable, "scripts/release-package.py", "version"], cwd=root, text=True
    ).strip()
    wix = Path(os.environ.get("WIX", ".")) / "bin"
    obj = dist / "MouseControl.wixobj"
    target = dist / f"MouseControl-{version}-windows-x64.msi"
    candle = shutil.which("candle.exe") or wix / "candle.exe"
    light = shutil.which("light.exe") or wix / "light.exe"
    if not Path(candle).is_file() or not Path(light).is_file():
        # 无全局 WiX 时使用校验过的官方便携版。
        tools = root / ".cache" / "wix3141"
        tools.mkdir(parents=True, exist_ok=True)
        archive = tools / "wix314-binaries.zip"
        digest = "6ac824e1642d6f7277d0ed7ea09411a508f6116ba6fae0aa5f2c7daa2ff43d31"
        if not archive.is_file() or hashlib.sha256(archive.read_bytes()).hexdigest() != digest:
            urllib.request.urlretrieve(
                "https://github.com/wixtoolset/wix3/releases/download/wix3141rtm/wix314-binaries.zip", archive)
        if hashlib.sha256(archive.read_bytes()).hexdigest() != digest:
            raise SystemExit("WiX 工具校验失败")
        with zipfile.ZipFile(archive) as package:
            package.extractall(tools)
        candle, light = tools / "candle.exe", tools / "light.exe"
    subprocess.run([candle, "-nologo", "-arch", "x64", "-dVersion=" + version.split("-")[0],
                    "-out", obj, "installer/MouseControl.wxs"], check=True, cwd=root)
    subprocess.run([light, "-nologo", "-ext", "WixUIExtension", "-cultures:zh-cn",
                    "-out", target, obj], check=True, cwd=root)
    print(target)


if __name__ == "__main__":
    main()
