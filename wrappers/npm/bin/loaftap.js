#!/usr/bin/env node
"use strict";

const { spawnSync } = require("child_process");
const fs = require("fs");
const os = require("os");
const path = require("path");
const https = require("https");

const REPO = process.env.LOAFTAP_REPO || "imadeddinedz/loaftap";
const VERSION = process.env.LOAFTAP_VERSION || require("../package.json").version;

function mapPlatform() {
  const p = process.platform;
  if (p === "android") return "android";
  if (p === "linux") {
    if (process.env.ANDROID_ROOT || process.env.TERMUX_VERSION) {
      return "android";
    }
    return "linux";
  }
  if (p === "darwin") return "darwin";
  if (p === "win32") return "windows";
  throw new Error(`Unsupported platform: ${p}`);
}

function mapArch() {
  if (process.arch === "x64") return "amd64";
  if (process.arch === "arm64") return "arm64";
  throw new Error(`Unsupported architecture: ${process.arch}`);
}

function findBinaryOnPath(binName) {
  const envPath = process.env.PATH || "";
  for (const dir of envPath.split(path.delimiter)) {
    if (!dir) continue;
    const cand = path.join(dir, binName);
    if (fs.existsSync(cand) && !cand.includes("node_modules")) {
      return cand;
    }
  }
  return null;
}

function cacheBinaryPath() {
  const binName = process.platform === "win32" ? "loaftap.exe" : "loaftap";
  return path.join(os.homedir(), ".cache", "loaftap", `v${VERSION}`, binName);
}

function downloadFile(url, dest) {
  return new Promise((resolve, reject) => {
    https
      .get(url, { headers: { "User-Agent": "loaftap-npm-wrapper" } }, (res) => {
        if (res.statusCode >= 300 && res.statusCode < 400 && res.headers.location) {
          res.resume();
          return resolve(downloadFile(res.headers.location, dest));
        }
        if (res.statusCode !== 200) {
          res.resume();
          return reject(new Error(`HTTP ${res.statusCode} downloading ${url}`));
        }
        const out = fs.createWriteStream(dest);
        res.pipe(out);
        out.on("finish", () => out.close(resolve));
        out.on("error", reject);
      })
      .on("error", reject);
  });
}

async function ensureBinary() {
  if (process.env.LOAFTAP_BIN && fs.existsSync(process.env.LOAFTAP_BIN)) {
    return process.env.LOAFTAP_BIN;
  }
  const binName = process.platform === "win32" ? "loaftap.exe" : "loaftap";
  const cached = cacheBinaryPath();
  if (fs.existsSync(cached)) {
    return cached;
  }
  const onPath = findBinaryOnPath(binName);
  if (onPath) {
    return onPath;
  }

  const goOS = mapPlatform();
  const goArch = mapArch();
  const ext = goOS === "windows" ? "zip" : "tar.gz";
  const archive = `loaftap_${VERSION}_${goOS}_${goArch}.${ext}`;
  const url = `https://github.com/${REPO}/releases/download/v${VERSION}/${archive}`;

  const cacheDir = path.dirname(cached);
  fs.mkdirSync(cacheDir, { recursive: true });
  const tmpArchive = path.join(cacheDir, archive);

  console.error(`[loaftap] Downloading ${url}...`);
  await downloadFile(url, tmpArchive);

  if (ext === "zip") {
    const res = spawnSync("powershell", [
      "-NoProfile",
      "-Command",
      `Expand-Archive -Path '${tmpArchive}' -DestinationPath '${cacheDir}' -Force`,
    ]);
    if (res.status !== 0) {
      throw new Error(`Failed to extract ${archive}`);
    }
  } else {
    const res = spawnSync("tar", ["-xzf", tmpArchive, "-C", cacheDir]);
    if (res.status !== 0) {
      throw new Error(`Failed to extract ${archive}`);
    }
    fs.chmodSync(cached, 0o755);
  }
  fs.rmSync(tmpArchive, { force: true });
  return cached;
}

ensureBinary()
  .then((bin) => {
    const res = spawnSync(bin, process.argv.slice(2), { stdio: "inherit" });
    if (res.error) {
      console.error(res.error.message);
      process.exit(2);
    }
    process.exit(res.status == null ? 2 : res.status);
  })
  .catch((err) => {
    console.error(`[loaftap] ${err.message}`);
    process.exit(2);
  });
