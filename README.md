# Crossler

A cross-platform packaging tool — build installers for Windows, Linux, and macOS (x64/arm64) from a shared packaging configuration. Crossler provides a consistent interface across many package formats, prioritizing simple configuration for common scenarios over the full flexibility of native tools.

> [!WARNING]
> Crossler is under active development. Much of the functionality described in this README is planned and is not yet implemented. This document describes the intended capabilities, not the current feature set.

Run with your config file:

```sh
crossler <config> [key=value ...]
```

You can override config settings right in the command. For example, to use a different package version:

```sh
crossler packaging.toml version=1.2.0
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

Crossler turns your config into instructions for the packaging and signing tools below and runs them for you:

<table>
  <thead>
    <tr>
      <th width="24%">Format / capability</th>
      <th width="24%">Linux</th>
      <th width="28%">macOS</th>
      <th width="24%">Windows</th>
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

A TOML file describes how your product is packaged across operating systems, architectures, and package formats, including package metadata, files, and installation settings.

Shared settings live at the top level of the TOML file, with sections reserved for target-specific overrides. The options below are grouped by purpose for readability. Most have defaults, so you only need to specify required values and settings you want to change.

### Product

These settings identify your product in package metadata and installer interfaces, providing its name, version, description, and publisher details.

```toml
# Product name; default: current directory name in Title Case, or "Unknown"
name = "My App"
# Package/file identifier; default: lowercase name with special characters replaced by hyphens
slug = "my-app"
# Product version (SemVer); default: "0.0.0"
version = "1.2.0"
# Short description; default: "{name} installation package v{version}"
description = "A useful application"
# Software vendor; default: ""; required for msi
company = "Example Company"
# Maintainer contact; default: ""; required for deb and apk
maintainer = "Team <team@example.com>"
# License identifier or file path relative to input; default: "Proprietary"
license = "MIT"
# Project website; default: ""
homepage = "https://example.com"
```

Provide your own license file to control the exact terms, or use a standard license identifier such as `MIT`, `Apache-2.0`, `GPL-3.0`, `AGPL-3.0`, or `BSD-3-Clause`. Crossler also provides a `Proprietary` template. Standard license identifiers are listed in the [SPDX License List](https://spdx.org/licenses/).

### Build

Choose the target systems, architectures, and package formats, then set the source and output paths. `os`, `arch`, and `formats` accept either a string or an array of strings.

```toml
os = "linux"                                                                 # Linux, macos, windows; default: host OS
arch = ["x64", "arm64"]                                                      # X64, arm64; default: host architecture
formats = ["deb", "rpm"]                                                     # Output formats; default: "tar.gz"
input = "./dist"                                                             # Source directory; default: "{current-dir}"
output = "{current-dir}/{config-name}/{slug}-{version}-{os}-{arch}.{format}" # Output file; shown default
temp = "{config-dir}/{config-name}.temp"                                     # Working directory; shown default
```

Formats are `tar.gz` (all systems), `deb`, `rpm`, `apk`, `pkg.tar.zst`, `ipk` (Linux), `rb` (Linux/macOS), `msi` (Windows), and `pkg`, `dmg` (macOS). Build-host support is shown in the tool table above.

The `temp` directory is recreated on each run, removed after success, and preserved on failure for diagnostics. Use a dedicated directory: existing contents are deleted.

### Files

Assign files to installation groups. Each entry maps a destination path within the group to a source path relative to `input`; the package format determines the group's installation location. Omitted groups add no files.

```toml
bin = { "myapp" = "build/myapp" }               # User commands
sbin = { "myapp-admin" = "build/admin" }        # Administration commands
lib = { "myapp.so" = "build/myapp.so" }         # Libraries
libexec = { "helper" = "build/helper" }         # Internal executables
include = { "myapp.h" = "src/myapp.h" }         # Development headers
share = { "man/man1/myapp.1" = "docs/myapp.1" } # Shared data and documentation
etc = { "config.toml" = "defaults.toml" }       # Configuration files
var = { "data/seed.db" = "seed.db" }            # Variable application data
```

Use `true` for a source already located under its group directory, or for an entire group directory. These are alternatives to the explicit mappings above:

```toml
share = { "man/man1/myapp.1" = true } # Include input/share/man/man1/myapp.1
bin = true                            # Include the entire input/bin directory
```

For Linux packages, shared data goes under `/usr/share/{slug}`; `man/` entries go under `/usr/share/man`. Exact macOS command paths and the library directory mapping are still being finalized.

### Signing

Signing is optional. Configure the following options in the appropriate Windows or macOS target overrides; Crossler selects the signing tool for the build host and signs binaries before packaging, then signs the resulting installers.

#### Windows

Provide a PFX certificate for Authenticode signing. The timestamp service adds an RFC 3161 timestamp to the signature.

```toml
certificate = "certs/windows.pfx"            # Certificate file; default: unset (unsigned)
password = ""                                # Certificate password; default: ""
timeserver = "http://timestamp.digicert.com" # Timestamp service; shown default
```

#### macOS

Provide a P12 certificate for Apple code signing. Hardened Runtime is enabled when signing; notarization and entitlements are optional.

```toml
certificate = "certs/macos.p12"     # Certificate file; default: unset (unsigned)
password = ""                       # Certificate password; default: ""
notary = "certs/api-key.json"       # App Store Connect API key JSON file; default: unset (no notarization)
entitlements = "entitlements.plist" # Entitlements file; default: unset
```

Alternatively, supply notarization credentials as an inline table:

```toml
notary = { id = "KEY_ID", issuer = "ISSUER_UUID", key = "certs/private.p8" }
```

### Environment

Define environment variables for the installed application. Values can reference installation groups; activation depends on the package format and shell, so variables are not automatically available in every environment.

```toml
env = { MYAPP_CONFIG = "{etc}/config.toml" } # Installed environment variables; default: {}
```

Commands in `bin` are intended to be available through PATH for managed installations. Archives require manual setup; DMG delivery does not manage PATH. The exact shell integration and macOS uninstall behavior are still being finalized.

### Placeholders

String options support `{name}` placeholders for project and target values. For example, an output template produces a separate filename for each package:

```toml
output = "{current-dir}/packages/{slug}-{version}-{os}-{arch}.{format}"
```

Available placeholders are `{current-dir}` (working directory), `{config-dir}` (config directory), `{config-name}` (config filename without its extension), `{slug}`, `{version}`, `{os}`, `{arch}`, and `{format}`. `{name}` refers to the product name, as in the default description. `{tmp}` refers to the system temporary directory and is available only in `temp`.

Within `env`, `{bin}`, `{sbin}`, `{lib}`, `{libexec}`, `{include}`, `{share}`, `{etc}`, and `{var}` refer to the corresponding installation directories.

### Target overrides

Shared settings form the base for each package, with overrides selected by operating system, architecture, and package format. TOML sections are reserved for these overrides; their exact syntax, precedence, and collection-merging rules are still being designed.
