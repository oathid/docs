#!/bin/sh
# CI and scripts/check-site.sh: the files for AI agents (llms.txt, llms-full.txt
# and the Markdown version of each page) have absolute links. lychee examines
# only the HTML pages. This script makes sure that each link to the site goes to
# a file of the build.
#
#   scripts/check-agent-files.sh <folder of the build> <base URL>
set -eu
dir=${1:?usage: check-agent-files.sh <folder> <base URL>}
base=${2:?usage: check-agent-files.sh <folder> <base URL>}
base=${base%/}/

for f in llms.txt llms-full.txt; do
  [ -s "$dir/$f" ] || { echo "check-agent-files: $dir/$f is missing or empty." >&2; exit 1; }
done

links=$(mktemp)
trap 'rm -f "$links"' EXIT
find "$dir" -name '*.md' -o -name 'llms*.txt' | while read -r file; do
  grep -oE "\]\(${base}[^)# ]*" "$file" || true
done | sed "s|^](${base}||" | sort -u > "$links"

status=0
count=0
while read -r path; do
  count=$((count + 1))
  if [ ! -f "$dir/$path" ] && [ ! -f "$dir/${path%/}/index.html" ]; then
    echo "check-agent-files: no file for the link ${base}${path}" >&2
    status=1
  fi
done < "$links"
[ "$status" -eq 0 ] && echo "check-agent-files: the $count links of the files for agents go to files of the build."
exit "$status"
