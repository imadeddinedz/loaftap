"""Launcher CLI that resolves or downloads the native loaftap binary and forwards stdio."""

import os
import sys
from pathlib import Path

_EXEC_LIB = str(Path(sys.executable).resolve().parent.parent / "lib")
if (os.environ.get("ANDROID_ROOT") or os.environ.get("TERMUX_VERSION")) and os.path.isdir(_EXEC_LIB) and not os.environ.get("LD_LIBRARY_PATH"):
    os.environ["LD_LIBRARY_PATH"] = _EXEC_LIB
    os.execv(sys.executable, [sys.executable, *sys.argv])

import platform
import shutil
import subprocess
import sysconfig
import tarfile
import tempfile
import urllib.request
import zipfile

DEFAULT_REPO = os.environ.get("LOAFTAP_REPO", "imadeddinedz/loaftap")
DEFAULT_VERSION = os.environ.get("LOAFTAP_VERSION", "0.1.0")


def _detect_os_arch() -> tuple[str, str]:
    sys_name = platform.system().lower()
    plat_tag = sysconfig.get_platform().lower()
    if "android" in plat_tag or (sys_name == "linux" and (os.environ.get("ANDROID_ROOT") or os.environ.get("TERMUX_VERSION"))):
        go_os = "android"
    elif sys_name == "linux":
        go_os = "linux"
    elif sys_name == "darwin":
        go_os = "darwin"
    elif sys_name == "windows":
        go_os = "windows"
    else:
        raise RuntimeError(f"Unsupported OS: {sys_name}")

    mach = platform.machine().lower()
    if mach in ("x86_64", "amd64"):
        go_arch = "amd64"
    elif mach in ("arm64", "aarch64"):
        go_arch = "arm64"
    else:
        raise RuntimeError(f"Unsupported architecture: {mach}")
    return go_os, go_arch


def _ensure_binary() -> str:
    env_bin = os.environ.get("LOAFTAP_BIN")
    if env_bin and os.path.isfile(env_bin):
        return env_bin

    bin_name = "loaftap.exe" if platform.system().lower() == "windows" else "loaftap"
    cache_path = Path.home() / ".cache" / "loaftap" / f"v{DEFAULT_VERSION}" / bin_name
    if cache_path.is_file():
        return str(cache_path)

    on_path = shutil.which(bin_name)
    if on_path and os.path.abspath(on_path) != os.path.abspath(sys.argv[0]):
        return on_path

    go_os, go_arch = _detect_os_arch()
    ext = "zip" if go_os == "windows" else "tar.gz"
    archive_name = f"loaftap_{DEFAULT_VERSION}_{go_os}_{go_arch}.{ext}"
    url = f"https://github.com/{DEFAULT_REPO}/releases/download/v{DEFAULT_VERSION}/{archive_name}"

    cache_path.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory() as tmp_dir:
        tmp_archive = Path(tmp_dir) / archive_name
        sys.stderr.write(f"[loaftap] Downloading {url}...\n")
        urllib.request.urlretrieve(url, tmp_archive)
        if ext == "zip":
            with zipfile.ZipFile(tmp_archive, "r") as zf:
                zf.extract(bin_name, cache_path.parent)
        else:
            with tarfile.open(tmp_archive, "r:gz") as tf:
                tf.extract(bin_name, cache_path.parent)
            os.chmod(cache_path, 0o755)
    return str(cache_path)


def main() -> int:
    try:
        binary = _ensure_binary()
        proc = subprocess.run([binary, *sys.argv[1:]], check=False)
        return proc.returncode
    except Exception as exc:
        sys.stderr.write(f"[loaftap] {exc}\n")
        return 2


if __name__ == "__main__":
    raise SystemExit(main())
