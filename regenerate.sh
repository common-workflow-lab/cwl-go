#!/bin/sh
set -eu
cd "$(dirname "$0")"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
git clone -q --depth 1 https://github.com/common-workflow-language/cwl-v1.2 "$work/cwl"
find "$work/cwl/tests" -name "*:*" -delete
for file in "$work"/cwl/tests/*.cwl; do
    if ! grep -q "cwlVersion: v1\.[01]" "$file" && cwltool --relax-path-checks --validate "$file" >/dev/null 2>&1; then
        cp "$file" "$work/cwl/tests/valid_$(basename "$file")"
    fi
done
schema-salad-tool --codegen go \
    --codegen-package github.com/hat-im/cwl-go/cwl12 \
    --codegen-target cwl12 \
    --codegen-examples "$work/cwl/tests" \
    https://github.com/common-workflow-language/cwl-v1.2/raw/codegen/extensions.yml
mv cwl12/go.mod cwl12/go.sum .
sed "s|^module .*|module github.com/hat-im/cwl-go|" go.mod > "$work/go.mod"
cp "$work/go.mod" go.mod
