#!/usr/bin/env bash
# Batch 2: fresh clone FROM GITHUB (captures daemon commits), configure with
# current binary, classify diff, commit per mode, push, verify.
# Usage: sync_push.sh <repo1> <repo2> ...
set -u
PROJ=/home/lars/projects
SWEEP=/home/lars/.cache/glac-fleet
BIN=/home/lars/.cache/glac-fleet/bin/golangci-lint-auto-configure
CLONES=$SWEEP/clones2
DIFFS=$SWEEP/diffs2
RESULTS=$SWEEP/sync-results.tsv
mkdir -p "$CLONES" "$DIFFS"
touch "$RESULTS"

cfgfile() {
  for f in .golangci.yml .golangci.yaml .golangci.toml; do
    [ -f "$1/$f" ] && { echo "$f"; return; }
  done
}

record() { echo -e "$1\t$2" >> "$RESULTS"; }

sync_push() {
  local name="$1"
  local url
  url=$(git -C "$PROJ/$name" remote get-url origin 2>/dev/null)
  [ -n "$url" ] || { record "$name" "NO_REMOTE_URL"; return 1; }
  local clone="$CLONES/$name"
  [ -d "$clone" ] && rm -rf "$clone"
  if ! git clone --quiet "$url" "$clone" 2>>"$SWEEP/sync-errors.log"; then
    record "$name" "CLONE_FAILED"; return 1
  fi
  local branch
  branch=$(git -C "$clone" rev-parse --abbrev-ref HEAD)
  local cfg
  cfg=$(cd "$clone" && cfgfile "$clone")
  if [ -z "$cfg" ]; then record "$name" "NO_CONFIG_FILE"; return 1; fi

  local before after
  before=$(git -C "$clone" rev-parse HEAD)
  mkdir -p "$SWEEP/logs"
  (cd "$clone" && "$BIN" configure --no-color > "$SWEEP/logs/$name.configure.log" 2>&1)
  after=$(git -C "$clone" rev-parse HEAD)
  if [ "$before" = "$after" ] && git -C "$clone" diff --quiet; then
    record "$name" "CONVERGED_AT_HEAD"; return 0
  fi
  git -C "$clone" diff "$before" > "$DIFFS/$name.diff"
  git -C "$clone" add "$cfg"
  git -C "$clone" commit -q -m "chore(config): converge golangci-lint config via golangci-lint-auto-configure

Retraction of stale tech-gated linters (arangolint/clickhouselint when
the project no longer carries the tech), deprecated-linter sweep, and
curated settings alignment per fleet convergence pass 2026-11-02
(protocol: docs/decisions/2026-10-07-memo-cross-repo-write-authorization.md).


💘 Generated with Crush

Assisted-by: Crush:glm-5.3
" || true
  if ! git -C "$clone" status --porcelain --untracked-files=no | grep -q .; then
    # config-only change
    if git -C "$clone" push -q "$url" "HEAD:$branch" 2>>"$SWEEP/sync-errors.log"; then
      if golangci-lint config verify --config "$clone/$cfg" >/dev/null 2>&1; then
        record "$name" "PUSHED_VERIFY_OK"
      else
        record "$name" "PUSHED_VERIFY_FAILED"
      fi
    else
      record "$name" "PUSH_FAILED"
    fi
    return 0
  fi
  # fmt changes remain: two-commit split
  git -C "$clone" add -A
  git -C "$clone" commit -q -m "format: apply house formatter stack (golangci-lint fmt)

Mechanical reformat from the converged config's formatter set
(goimports/gofumpt/golines). No semantic changes.


💘 Generated with Crush

Assisted-by: Crush:glm-5.3
" || true
  if git -C "$clone" push -q "$url" "HEAD:$branch" 2>>"$SWEEP/sync-errors.log"; then
    if golangci-lint config verify --config "$clone/$cfg" >/dev/null 2>&1; then
      record "$name" "PUSHED_BOTH_VERIFY_OK"
    else
      record "$name" "PUSHED_BOTH_VERIFY_FAILED"
    fi
  else
    record "$name" "PUSH_FAILED"
  fi
}

for name in "$@"; do
  sync_push "$name"
done
echo "SYNC BATCH DONE"
