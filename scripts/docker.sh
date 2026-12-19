#!/bin/bash
# Run commands in the build container from the project root.
set -e

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd -- "$SCRIPT_DIR/.."

IMAGE="ghcr.io/powertech-center/ubuntu/cross-go:latest"

# Preserve container paths when invoking Docker from Git Bash on Windows.
export MSYS_NO_PATHCONV=1

if [ "$#" -eq 0 ]; then
    exec docker run -it --rm -v "$PWD:/workspace" -w /workspace "$IMAGE"
else
    exec docker run --rm -v "$PWD:/workspace" -w /workspace "$IMAGE" "$@"
fi
