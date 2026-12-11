"""Check the published exercise locally. Web CI also tests the tagged binary."""
import os
from pathlib import Path
import re
import subprocess
from tempfile import TemporaryDirectory
import unittest

import quickstart


class QuickstartTest(unittest.TestCase):
    page = quickstart.PAGE.read_text(encoding="utf-8")

    def test_published_exercise(self):
        self.assertTrue(quickstart.release_tag(self.page).startswith("v"))
        with TemporaryDirectory() as temporary:
            binary = Path(temporary) / ("dotspec.exe" if os.name == "nt" else "dotspec")
            subprocess.run(["go", "build", "-o", binary, "."], cwd=quickstart.ROOT, check=True)
            quickstart.exercise(binary, self.page)

    def test_headings_are_editorial(self):
        renamed = re.sub(r"^## .+$", "## New heading", self.page, flags=re.M)
        self.assertEqual(quickstart.release_tag(self.page), quickstart.release_tag(renamed))
        self.assertEqual(quickstart.instructions(self.page), quickstart.instructions(renamed))

    def test_incomplete_instructions(self):
        for step in ("**Statement**", "**Criterion**", "dotspec -C booking-desk check"):
            with self.subTest(step=step), self.assertRaises(ValueError):
                quickstart.instructions(self.page.replace(step, ""))
