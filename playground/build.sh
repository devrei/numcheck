#!/bin/sh
# Builds the playground site into _site/: the page and its styles, its TypeScript compiled to js/,
# the TypeScript library it runs (numcheck/), and the files its examples load. GitHub Pages
# publishes _site (.github/workflows/pages.yml); to try it locally:
#
#   sh playground/build.sh && python3 -m http.server -d _site 8000
set -e
cd "$(dirname "$0")/.."

(cd ts && npm ci --silent && npm run build --silent)

rm -rf _site
mkdir -p _site/numcheck _site/examples _site/testdata
ts/node_modules/.bin/tsc -p playground/tsconfig.json
cp playground/index.html _site/
cp playground/robots.txt playground/sitemap.xml _site/
cp -R playground/styles _site/
cp -R ts/dist/. _site/numcheck/
cp -R examples/dishwasher _site/examples/
cp testdata/cases.json _site/testdata/
