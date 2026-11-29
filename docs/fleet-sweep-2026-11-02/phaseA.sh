#!/usr/bin/env bash
# Fleet convergence sweep — cross-repo memo protocol (2026-10-07).
# Phase A: eligibility from inventory. Phase B: scratch clone + configure + diff bucketing.
set -u
PROJ=/home/lars/projects
SWEEP=/tmp/glac-sweep
BIN=/tmp/glac-bin/golangci-lint-auto-configure
INV=$SWEEP/inventory.txt
ELIG=$SWEEP/eligible.txt
SKIPS=$SWEEP/skips.txt
RESULTS=$SWEEP/results.tsv
: > "$ELIG"; : > "$SKIPS"

# ---------- Phase A: eligibility ----------
declare -A seen_remote
while IFS='|' read -r name cfg dirty rest; do
  reason=""
  remote=$(git -C "$PROJ/$name" remote get-url origin 2>/dev/null)
  case "$remote" in
    *LarsArtmann*) : ;;
    "") reason="no-origin-remote" ;;
    *) reason="foreign-remote:$remote" ;;
  esac
  if [ -z "$reason" ]; then
    if [ -n "${seen_remote[$remote]:-}" ]; then
      reason="duplicate-of:${seen_remote[$remote]}"
    else
      seen_remote[$remote]="$name"
    fi
  fi
  if [ -z "$reason" ]; then
    git -C "$PROJ/$name" rev-parse --git-dir >/dev/null 2>&1 || reason="not-git"
  fi
  if [ -z "$reason" ]; then
    if git -C "$PROJ/$name" status --porcelain=v1 -- "$cfg" 2>/dev/null | grep -q .; then
      reason="config-dirty"
    fi
  fi
  if [ -z "$reason" ]; then
    branch=$(git -C "$PROJ/$name" rev-parse --abbrev-ref HEAD 2>/dev/null)
    if [ "$branch" = "HEAD" ]; then
      reason="detached-head"
    elif [ "$branch" = "master" ] || [ "$branch" = "main" ]; then
      ahead=$(git -C "$PROJ/$name" rev-list --count "${branch}@{upstream}..HEAD" 2>/dev/null || echo "?")
      if [ "$ahead" != "0" ] && [ "$ahead" != "" ]; then
        reason="ahead-of-origin:$ahead"
      fi
    else
      reason="non-standard-branch:$branch"
    fi
  fi
  if [ -n "$reason" ]; then
    echo -e "$name\t$reason" >> "$SKIPS"
  else
    echo "$name|$cfg" >> "$ELIG"
  fi
done < <(sort "$INV")
echo "eligible: $(wc -l < "$ELIG"), skipped: $(wc -l < "$SKIPS")"
