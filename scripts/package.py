"""Build release ZIPs with Python 3 and Go. Does not publish."""
import hashlib
import os
import plistlib
import re
import shutil
import subprocess
import sys
import tempfile
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
DIST = ROOT / "dist"
TARGETS = ["windows-amd64", "darwin-arm64", "linux-amd64", "linux-arm64"]


def run(*args, env=None):
    subprocess.run(args, cwd=ROOT, env=env, check=True)


def launch(folder, name, script):
    path = folder / name
    path.write_bytes(("#!/bin/sh\nset -eu\ncd \"$(dirname \"$0\")\"\n" + script + "\n").encode())
    path.chmod(0o755)


def package(target, version):
    system, arch = target.split("-")
    name = f"KeyMouseLink-{version}-{target}"
    with tempfile.TemporaryDirectory(dir=DIST) as temp:
        folder = Path(temp) / name
        folder.mkdir()
        binary = folder / "KeyMouseLink"
        flags = "-s -w"
        if system == "windows":
            binary = binary.with_suffix(".exe")
            flags += " -H=windowsgui"
            (folder / "Demo.cmd").write_bytes(
                b'@echo off\r\nstart "" "%~dp0KeyMouseLink.exe" --demo\r\n')
        elif system == "darwin":
            contents = folder / "KeyMouseLink.app" / "Contents"
            binary = contents / "MacOS" / "KeyMouseLink"
            binary.parent.mkdir(parents=True)
            info = dict(CFBundleExecutable="KeyMouseLink", CFBundlePackageType="APPL",
                        CFBundleName="KeyMouseLink Community", LSUIElement=True,
                        CFBundleIdentifier="org.keymouselink.community",
                        CFBundleVersion=version.split("-")[0],
                        CFBundleShortVersionString=version.split("-")[0])
            (contents / "Info.plist").write_bytes(plistlib.dumps(info))
            launch(folder, "Demo.command", 'exec /usr/bin/open -n ./KeyMouseLink.app --args --demo')
            launch(folder, "Open Panel.command", 'exec /usr/bin/open -n ./KeyMouseLink.app --args --settings')
        else:
            launch(folder, "Start.sh", 'nohup ./KeyMouseLink </dev/null >/dev/null 2>&1 &')
            launch(folder, "Demo.sh", 'exec ./KeyMouseLink --demo')
        env = dict(os.environ, CGO_ENABLED="0", GOARCH=arch, GOOS=system)
        run("go", "build", "-buildvcs=false", "-trimpath", "-ldflags", flags,
            "-o", str(binary), ".", env=env)
        binary.chmod(0o755)
        for filename in ("LICENSE", "README.md", "README.en.md", "THIRD_PARTY.md"):
            shutil.copyfile(ROOT / filename, folder / filename)
        shutil.copytree(ROOT / "licenses", folder / "licenses")
        shutil.copytree(ROOT / "docs", folder / "docs")
        goroot = subprocess.check_output(["go", "env", "GOROOT"], text=True).strip()
        shutil.copyfile(Path(goroot) / "LICENSE", folder / "GO-LICENSE.txt")
        dest = DIST / (name + ".zip")
        with zipfile.ZipFile(dest, "w", zipfile.ZIP_DEFLATED) as archive:
            for path in sorted(folder.rglob("*")):
                if path.is_file():
                    archive.write(path, path.relative_to(temp))
        return dest


def main():
    os.chdir(ROOT)
    DIST.mkdir(exist_ok=True)
    version = re.search(r'version\s*=\s*"([^"]+)"', (ROOT / "model.go").read_text()).group(1)
    selected = sys.argv[1:] or [*TARGETS, "source"]
    if not set(selected).issubset(TARGETS + ["source"]):
        sys.exit("Choose from " + ", ".join(TARGETS + ["source"]))
    run("go", "test", "./...")
    checks = []
    for target in selected:
        if target == "source":
            if subprocess.check_output(["git", "status", "--porcelain"]):
                sys.exit("Commit local changes first, or specify binary targets only.")
            path = DIST / f"KeyMouseLink-{version}-source.zip"
            run("git", "archive", "--format=zip", "--prefix=KeyMouseLink/",
                "--output=" + str(path), "HEAD")
        else:
            path = package(target, version)
        with zipfile.ZipFile(path) as archive:
            if archive.testzip():
                raise RuntimeError(path)
        checks.append(f"{hashlib.sha256(path.read_bytes()).hexdigest()}  {path.name}\n")
        print(path, flush=True)
    (DIST / "SHA256SUMS.txt").write_bytes("".join(checks).encode())


if __name__ == "__main__":
    main()
