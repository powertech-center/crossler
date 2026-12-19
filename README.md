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

Crossler turns your config into instructions for existing packaging tools and runs them for you.

Crossler targets Linux, macOS, and Windows (x64/arm64). The table shows the planned package formats and signing tools for each platform you run Crossler on:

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

## Config file

Each project defines its packaging in a single config file (format TBD). The config supports layered settings — shared options apply to all targets, with platform- and architecture-specific overrides on top. Binaries and assets (icons, docs) are configured separately, since they typically live in different locations.

## Scope

Crossler is optimized for **CLI tools** (80% of use cases). GUI applications are supported but secondary. It's not meant to cover every packaging scenario — the goal is to standardize and simplify packaging for our own projects.
