"""给 Windows 构建产物补充文件属性，保留现有图标资源。"""
from pathlib import Path
import ctypes
import struct
import subprocess
import sys


def _wide(text):
    return (text + "\0").encode("utf-16le")


def _aligned(data):
    return data + b"\0" * (-len(data) % 4)


def _block(name, value=b"", children=(), *, text=False):
    header = _aligned(bytes(6) + _wide(name))
    raw = header + value
    for child in children:
        raw = _aligned(raw) + child
    length = len(value) // 2 if text else len(value)
    return struct.pack("<HHH", len(raw), length, int(text)) + raw[6:]


def version_resource(version, filename):
    numeric = version.split("-", 1)[0]
    major, minor, patch = map(int, numeric.split("."))
    if any(not 0 <= part <= 65535 for part in (major, minor, patch)):
        raise ValueError("版本号超出 Windows 文件属性可用范围")
    ms, ls = major << 16 | minor, patch << 16
    fixed = struct.pack("<13I", 0xFEEF04BD, 0x10000, ms, ls, ms, ls, 0x3F,
                        2 if "-" in version else 0, 0x40004, 1, 0, 0, 0)
    fields = {
        "ProductName": "Mouse Control",
        "FileDescription": "Mouse Control CLI" if filename == "RazerBattery.exe" else "Mouse Control",
        "FileVersion": version,
        "ProductVersion": version,
        "OriginalFilename": filename,
    }
    strings = [_block(k, _wide(v), text=True) for k, v in fields.items()]
    table = _block("080404B0", children=strings, text=True)
    translation = _block("Translation", struct.pack("<HH", 0x0804, 1200))
    return _block("VS_VERSION_INFO", fixed, [
        _block("StringFileInfo", children=[table], text=True),
        _block("VarFileInfo", children=[translation], text=True),
    ])


def stamp(path):
    if sys.platform != "win32":
        return
    path = Path(path).resolve(strict=True)
    check = Path(__file__).with_name("release-package.py")
    version = subprocess.check_output([sys.executable, str(check), "version"], text=True).strip()
    resource = version_resource(version, path.name)
    dll = ctypes.WinDLL("kernel32", use_last_error=True)
    begin, update, end = dll.BeginUpdateResourceW, dll.UpdateResourceW, dll.EndUpdateResourceW
    handle = ctypes.c_void_p
    begin.argtypes, begin.restype = [ctypes.c_wchar_p, ctypes.c_int], handle
    update.argtypes = [handle, handle, handle, ctypes.c_ushort, ctypes.c_char_p, ctypes.c_uint32]
    end.argtypes = [handle, ctypes.c_int]
    transaction = begin(str(path), False)
    if not transaction:
        raise ctypes.WinError(ctypes.get_last_error())
    if not update(transaction, 16, 1, 0x0804, resource, len(resource)):
        error = ctypes.get_last_error()
        end(transaction, True)
        raise ctypes.WinError(error)
    if not end(transaction, False):
        raise ctypes.WinError(ctypes.get_last_error())


if __name__ == "__main__":
    stamp(sys.argv[1])
