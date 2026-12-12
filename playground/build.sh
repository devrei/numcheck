#!/bin/sh
# Builds the playground site into _site/: the page, the TypeScript library it runs, and the files
# its examples load. GitHub Pages publishes _site (.github/workflows/pages.yml); to try it locally:
#
#   sh playground/build.sh && python3 -m http.server -d _site 8000
set -e
cd "$(dirname "$0")/.."

(cd ts && npm ci --silent && npm run build --silent)

rm -rf _site
mkdir -p _site/numcheck _site/examples _site/testdata
cp playground/index.html playground/style.css playground/app.js _site/
cp -R ts/dist/. _site/numcheck/
cp -R examples/dishwasher _site/examples/
cp testdata/cases.json _site/testdata/
