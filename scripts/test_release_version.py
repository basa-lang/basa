#!/usr/bin/env python3
"""Tests for the release tag validator."""

import unittest

import release_version


class ReleaseVersionTest(unittest.TestCase):
    def test_valid_releases(self):
        for tag in ["v1.2.3", "v0.0.0", "v10.20.30", "v1.2.3-rc.1", "v1.2.3+build.5"]:
            valid, prerelease = release_version.validate(tag)
            self.assertTrue(valid, tag)
            self.assertEqual(prerelease, "-" in tag, tag)

    def test_invalid_releases(self):
        for tag in [
            "1.2.3",
            "v01.2.3",
            "v1.02.3",
            "v1.2.03",
            "v1.2",
            "v1.2.3.4",
            "v1.2.3-",
            "v1.2.3+",
            "v1.2.3-01",
            "v1.2.3-..",
            "v1.2.3-rc..1",
            "vv1.2.3",
            "v1.2.²",
            "v١.2.3",
        ]:
            valid, _ = release_version.validate(tag)
            self.assertFalse(valid, tag)


if __name__ == "__main__":
    unittest.main()
