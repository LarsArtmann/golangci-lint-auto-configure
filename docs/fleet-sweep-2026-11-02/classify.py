#!/usr/bin/env python3
"""Bucket-classify a converge diff; flag any line outside known buckets."""

import re
import sys

RETRACT = re.compile(r"^\s*[-+]\s*-\s*(arangolint|clickhouselint)\s*$")
RUNGO = re.compile(r'^\s*[-+]\s*go:\s*"?1\.\d+')
CAPS = re.compile(r"max-issues-per-linter|max-same-issues")
SWAP = re.compile(
    r"exhaustruct(_v5)?|wsl(_v5)?|gomodguard(_v2)?|exhaustivestruct|"
    r"deadcode|varcheck|structcheck|interfacer|nosnakecase|unused|"
    r"misspell|predeclared|sloglint|govet|errcheck|usestdlibvars|"
    r"gocritic|ruleguard|base-path|configDir|path-except|source|"
    r"exclude-rules|exclusions|warn-unused|exclude-use-default|"
    r"exclude-dir|skip-dirs|formats|colored-line-number|junit-xml|"
    r"github-actions|issues\.exclude|exclude-case-sensitive"
)
QUOTE = re.compile(r"^[-+]\s*(-\s+)?'[^']*'?$|^[-+]\s*(-\s+)?\"[^\"]*\"?$")
ENABLE = re.compile(
    r"^[-+]\s*-\s*[a-z0-9-]+\s*$|^\s*(enable|disable|formatters|linters|settings|exclusions|rules|paths|linters|version|run|output|issues|severity|fmt)\s*:"
)
COMMENT = re.compile(r"^[-+]\s*#")
CONTEXTISH = re.compile(r"^[-+]\s*$")


def classify(path):
    anomalies = []
    buckets = set()
    with open(path, encoding="utf-8") as handle:
        for line in handle:
            line = line.rstrip("\n")
            if line.startswith(("diff --git", "index ", "@@", "--- ", "+++ ")):
                continue
            if line.startswith(" ") or line == "":
                continue
            body = line[1:]
            if COMMENT.match(line) or CONTEXTISH.match(line):
                continue
            if RETRACT.match(line):
                buckets.add("retraction")
                continue
            if RUNGO.match(line):
                buckets.add("run.go")
                continue
            if CAPS.search(body):
                buckets.add("caps")
                continue
            if QUOTE.match(line.replace(" ", "", 0)):
                buckets.add("quote-flip")
                continue
            if SWAP.search(body):
                buckets.add("deprecation-sweep")
                continue
            if ENABLE.match(line):
                buckets.add("structure")
                continue
            anomalies.append(line)
    return sorted(buckets), anomalies


for path in sys.argv[1:]:
    b, a = classify(path)
    name = path.split("/")[-1].replace(".diff", "")
    status = "ANOMALY(" + str(len(a)) + ")" if a else "OK"
    print(f"{name}: {status} {' '.join(b)}")
    for x in a[:6]:
        print(f"   ? {x.strip()[:100]}")
