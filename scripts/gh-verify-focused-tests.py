#!/usr/bin/env python3
"""Reject incomplete Go test evidence, even if go test exits zero."""
import json
import sys
from collections import Counter
from pathlib import Path

MODULE = "github.com/xtls/xray-core/"
EXPECTED = {
    "infra/conf": {
        "TestGHLegacyKeepAliveGuard": (
            "normal", "disabledRoot", "disabledExtra", "activeRoot",
            "activeExtra", "paddingOnly", "rootCannotBeHidden", "negative",
        ),
    },
    "transport/internet/splithttp": {
        "TestSplitConnCloseErrors": ("success", "writer", "reader", "both"),
    },
    "transport/internet/httpupgrade": {
        "TestGHUpgradeBufferedResponse": (),
        "TestGHUpgradeServerBufferedData": (),
        "TestGHUpgradePassThrough": (),
    },
}


def verify(path):
    packages = {MODULE + package for package in EXPECTED}
    tests = set()
    for package, names in EXPECTED.items():
        for name, children in names.items():
            tests.add((MODULE + package, name))
            tests.update((MODULE + package, name + "/" + child) for child in children)
    runs, passes, package_passes = Counter(), Counter(), Counter()
    with Path(path).open(encoding="utf-8") as source:
        for line_number, line in enumerate(source, 1):
            event = json.loads(line)
            if not isinstance(event, dict):
                raise ValueError(f"line {line_number}: expected a JSON object")
            package, name, action = (event.get(k) for k in ("Package", "Test", "Action"))
            if action in {"fail", "build-fail", "skip"}:
                raise ValueError(f"line {line_number}: {action}: {package} {name or ''}")
            key = (package, name)
            if key in tests:
                if action == "run":
                    runs[key] += 1
                elif action == "pass":
                    passes[key] += 1
            elif package in packages and name is None and action == "pass":
                package_passes[package] += 1
    for label, actual, expected in (
        ("test run", runs, tests),
        ("test pass", passes, tests),
        ("package pass", package_passes, packages),
    ):
        invalid = sorted(str(item) for item in expected if actual[item] != 1)
        if invalid:
            raise ValueError(f"{label}: expected exactly one event for {', '.join(invalid)}")
    return len(tests), len(packages)


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit("Usage: gh-verify-focused-tests.py <go-test.jsonl>")
    try:
        test_count, package_count = verify(sys.argv[1])
    except (OSError, ValueError, TypeError) as exc:
        sys.exit(f"FAIL: focused test evidence: {exc}")
    print(f"PASS: {test_count} named test events, {package_count} packages")
