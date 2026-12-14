#!/bin/sh
set -eu
cd "$(dirname "$0")"
cwltool --version >/dev/null
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

generate() {
    package=$1
    minor=$2
    repository=https://github.com/common-workflow-language/$3
    examples=$work/$package/$4
    schema=$repository/raw/codegen/$5
    git clone -q --depth 1 "$repository" "$work/$package"
    find "$examples" -name "*:*" -delete
    for file in "$examples"/*.cwl; do
        if ! grep -Eq "cwlVersion[^a-z0-9]+v1\.[^$minor]" "$file" &&
            cwltool --relax-path-checks --validate "$file" >/dev/null 2>&1; then
            cp "$file" "$examples/valid_$(basename "$file")"
        fi
    done
    schema-salad-tool --codegen go \
        --codegen-package "github.com/common-workflow-lab/cwl-go/$package" \
        --codegen-target "$package" \
        --codegen-examples "$examples" \
        "$schema"
    mv "$package/go.mod" "$package/go.sum" .
}

generate cwl10 0 common-workflow-language v1.0/v1.0 v1.0/extensions.yml
generate cwl11 1 cwl-v1.1 tests extensions.yml
generate cwl12 2 cwl-v1.2 tests extensions.yml
sed "s|^module .*|module github.com/common-workflow-lab/cwl-go|" go.mod > "$work/go.mod"
cp "$work/go.mod" go.mod
