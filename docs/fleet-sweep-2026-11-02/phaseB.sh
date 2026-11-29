#!/usr/bin/env bash
# Phase B: scratch clone + configure + diff bucketing per cross-repo memo.
set -u
PROJ=/home/lars/projects
SWEEP=/home/lars/.cache/glac-fleet
BIN=/home/lars/.cache/glac-fleet/bin/golangci-lint-auto-configure
CLONES=$SWEEP/clones
DIFFS=$SWEEP/diffs
RESULTS=$SWEEP/results.tsv
mkdir -p "$CLONES" "$DIFFS"
: > "$RESULTS"

classify() {
  local d="$1" # diff file
  local buckets=""
  grep -qE '^\+\s*go: "?1\.[0-9]+' "$d" && buckets+="run.go,"
  grep -qE 'max-issues-per-linter|max-same-issues' "$d" && buckets+="caps,"
  grep -qE 'exhaustruct_v5|wsl_v5|gomodguard_v2' "$d" && buckets+="deprecation-swap,"
  grep -qE '^\-\s*-\s*(exhaustruct|wsl|gomodguard)\s*$' "$d" && buckets+="deprecated-removed,"
  grep -qE 'arangolint|clickhouselint' "$d" && buckets+="retraction,"
  grep -qE '^\-\s+[a-z0-9-]+:' "$d" && grep -qE 'pruned|orphan' "$d" || true
  grep -qE 'linters:\s*$' "$d" && grep -qE '^\+\s*-\s*(errcheck|gosec|mnd|unconvert|copyloopvar|intrange|perfsprint|protogetter|sloglint|usetesting|noembedint|exptostd|nilnesserr|fatcontext|durationcheck|errorlint|govet|ineffassign|staticcheck|unused|misspell|revive|gocritic|testifylint|wrapcheck|ireturn|gochecknoglobals|funlen|gocognit|gocyclo|nestif|goconst|lll|gci|goimports|gofumpt|golines)' "$d" && buckets+="enable-set,"
  grep -qE 'min-len|min-length' "$d" && buckets+="badkey-heal,"
  grep -qE 'ignore-sig-regexps' "$d" && buckets+="settings-merge,"
  grep -qE 'formatters:' "$d" && buckets+="formatters,"
  grep -qE 'exclusions:|rules:|paths:|linters:' "$d" && buckets+="exclusions,"
  grep -qE '^\+\s*version: "2"' "$d" && buckets+="version2,"
  echo "${buckets:-other}"
}

while IFS='|' read -r name cfg; do
  clone="$CLONES/$name"
  [ -d "$clone" ] && rm -rf "$clone"
  if ! git clone --quiet "$PROJ/$name" "$clone" 2>>"$SWEEP/clone-errors.log"; then
    echo -e "$name\tCLONE_FAILED" >> "$RESULTS"; continue
  fi
  out=$(cd "$clone" && "$BIN" configure --no-color 2>&1)
  rc=$?
  if [ $rc -ne 0 ]; then
    echo -e "$name\tCONFIGURE_FAILED_rc=$rc" >> "$RESULTS"
    echo "$out" > "$DIFFS/$name.configure.log"; continue
  fi
  if git -C "$clone" diff --quiet -- "$cfg" 2>/dev/null && git -C "$clone" status --porcelain=v1 | grep -q .; then
    # config unchanged but something else appeared?
    echo -e "$name\tUNEXPECTED_DIRTY" >> "$RESULTS"; continue
  fi
  if git -C "$clone" diff --quiet 2>/dev/null; then
    echo -e "$name\tCONVERGED" >> "$RESULTS"; continue
  fi
  # diff gate: only the config file may change
  changed=$(git -C "$clone" status --porcelain=v1 | awk '{print $NF}' | paste -sd,)
  if [ "$changed" != "$cfg" ]; then
    echo -e "$name\tGATE_UNEXPECTED_FILES:$changed" >> "$RESULTS"
    git -C "$clone" diff > "$DIFFS/$name.diff"; continue
  fi
  git -C "$clone" diff > "$DIFFS/$name.diff"
  buckets=$(classify "$DIFFS/$name.diff")
  nlines=$(wc -l < "$DIFFS/$name.diff")
  echo -e "$name\tDRIFTED\t$buckets\t$nlines" >> "$RESULTS"
done < "$SWEEP/eligible.txt"
echo "PHASE B DONE"
sort "$RESULTS" | awk -F'\t' '{print $2}' | sort | uniq -c | sort -rn
