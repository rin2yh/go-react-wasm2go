#!/bin/sh
# raw.sh output.js   Build the JS that runs the wasm before conversion to Go
D=$(dirname "$0"); { printf 'weak = '; cat "$D/../../browser/weak.js" "$D/raw.js"; } > "$1"
