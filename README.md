# Crossler

A cross-platform packaging tool — build installers for Windows, Linux, and macOS from a single config file.

> [!WARNING]
> Crossler is under active development. Much of the functionality described in this README is planned and is not yet implemented. This document describes the intended capabilities, not the current feature set.

Run Crossler with your config file:

```sh
crossler <config> [key=value ...]
```

You can override config settings right in the command. For example, to use a different package version:

```sh
crossler crossler.toml version=1.2.0
```

## Installation

A bootstrap script installs the latest version of Crossler and all its dependencies in one step.

**Linux / macOS:**
```sh
curl -fsSL https://raw.githubusercontent.com/powertech-center/crossler/master/scripts/install.sh | sh
```

**Windows** (PowerShell):
```powershell
irm https://raw.githubusercontent.com/powertech-center/crossler/master/scripts/install.ps1 | iex
```

## How it works

Crossler reads a single config file and delegates package creation to the right backend for each target format. You run one tool, get packages for all platforms.

Crossler ships as **6 binaries** (Linux, macOS, Windows × x64/arm64). Each binary covers a different set of formats:

<table>
  <thead>
    <tr>
      <th width="25%">Format / capability</th>
      <th width="25%">Linux</th>
      <th width="25%">macOS</th>
      <th width="25%">Windows</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td><code>.msi</code></td>
      <td align="center">✓ <code>wixl</code></td>
      <td align="center">✓ <code>wixl</code></td>
      <td align="center">✓ <code>wix</code></td>
    </tr>
    <tr>
      <td><code>.deb</code>, <code>.rpm</code>, <code>.apk</code>, <code>.pkg.tar.zst</code>, <code>.ipk</code></td>
      <td align="center">✓ <code>nfpm</code></td>
      <td align="center">✓ <code>nfpm</code></td>
      <td align="center">✓ <code>nfpm</code></td>
    </tr>
    <tr>
      <td><code>.tar.gz</code></td>
      <td align="center">✓</td>
      <td align="center">✓</td>
      <td align="center">✓</td>
    </tr>
    <tr>
      <td><code>.rb</code></td>
      <td align="center">✓</td>
      <td align="center">✓</td>
      <td align="center">✓</td>
    </tr>
    <tr>
      <td><code>.pkg</code></td>
      <td align="center">✓ <code>xar</code>+<code>bomutils</code></td>
      <td align="center">✓ <code>pkgbuild</code></td>
      <td align="center">✓ <code>xar</code>+<code>bomutils</code></td>
    </tr>
    <tr>
      <td><code>.dmg</code></td>
      <td align="center">—</td>
      <td align="center">✓ <code>hdiutil</code></td>
      <td align="center">—</td>
    </tr>
    <tr>
      <td>Windows signing</td>
      <td align="center">✓ <code>osslsigncode</code></td>
      <td align="center">✓ <code>osslsigncode</code></td>
      <td align="center"><code>signtool</code></td>
    </tr>
    <tr>
      <td>macOS signing</td>
      <td align="center">✓ <code>rcodesign</code></td>
      <td align="center">✓ <code>codesign</code>+<code>notarytool</code></td>
      <td align="center">✓ <code>rcodesign</code></td>
    </tr>
  </tbody>
</table>

The **Linux binary** is the primary one — it can build and sign packages for all platforms, including macOS signing via `rcodesign`. The **macOS binary** handles everything that requires native macOS tooling, including signing binaries before packaging into `tar.gz`, `.pkg`, or `.dmg`. The **Windows binary** covers MSI creation and signing via `signtool`.

> **Note:** `nfpm` is a pure Go binary and works on all platforms — `.deb`, `.rpm`, and `.apk` packages can be built from Linux, macOS, or Windows. In practice, Linux is the typical host for building Linux packages.

## Config file

Each project defines its packaging in a single config file (format TBD). The config supports layered settings — shared options apply to all targets, with platform- and architecture-specific overrides on top. Binaries and assets (icons, docs) are configured separately, since they typically live in different locations.

## Scope

Crossler is optimized for **CLI tools** (80% of use cases). GUI applications are supported but secondary. It's not meant to cover every packaging scenario — the goal is to standardize and simplify packaging for our own projects.
