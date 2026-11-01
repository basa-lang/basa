#!/usr/bin/env python3
"""Validate a release tag and report whether it is a prerelease."""

import re
import sys

IDENTIFIER = re.compile(r"[0-9A-Za-z-]+\Z")


def valid_identifiers(text, prerelease):
    if not text:
        return False

    for identifier in text.split("."):
        if not identifier or not IDENTIFIER.fullmatch(identifier):
            return False

        if prerelease and identifier.isascii() and identifier.isdigit() and len(identifier) > 1 and identifier[0] == "0":
            return False

    return True


def validate(tag):
    if not tag.startswith("v"):
        return False, False

    version = tag[1:]
    core, separator, build = version.partition("+")

    if separator and not valid_identifiers(build, False):
        return False, False

    core, separator, prerelease = core.partition("-")

    if separator and not valid_identifiers(prerelease, True):
        return False, False

    parts = core.split(".")

    if len(parts) != 3:
        return False, False

    for part in parts:
        if not part.isascii() or not part.isdigit() or (len(part) > 1 and part[0] == "0"):
            return False, False

    return True, separator == "-"


def main(argv):
    if len(argv) != 2:
        return 1

    valid, prerelease = validate(argv[1])

    if not valid:
        return 1

    if prerelease:
        print("prerelease")

    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
