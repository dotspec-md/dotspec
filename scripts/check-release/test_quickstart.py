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

    def test_agent_prompt(self):
        site = quickstart.ROOT / "mintlify"
        snippet = (site / "snippets/install-agent.mdx").read_text(encoding="utf-8")
        description, prompt = re.search(r'<Prompt description="([^"]+)">(.+)</Prompt>', snippet).groups()
        self.assertEqual(description, prompt.replace("`", ""))
        self.assertIn(f"`{quickstart.AGENT_URL}`", prompt)
        self.assertIn(f"]({quickstart.AGENT_URL})", snippet.split('<Visibility for="agents">')[1])
        readme = (quickstart.ROOT / "README.md").read_text(encoding="utf-8")
        self.assertLess(readme.index(f"```text\n{prompt}\n```"), readme.index("https://dotspec.md/install.sh"))
        for path in (site / "index.mdx", site / "get-started/install.mdx", quickstart.PAGE):
            with self.subTest(page=path):
                page = path.read_text(encoding="utf-8")
                manual = "#manual-installation" if path.name == "index.mdx" else "<InstallAlpha />"
                self.assertLess(page.index("<InstallAgent />"), page.index(manual))

    def test_agent_guide(self):
        site = quickstart.ROOT / "mintlify"
        guide = (site / "install.mdx").read_text(encoding="utf-8")
        installers = (site / "snippets/install-alpha.mdx").read_text(encoding="utf-8")
        rendered = guide.replace("<InstallAlpha />", installers)
        quickstart.check_agent_guide(rendered)
        for missing in ("install.ps1", "install.sh", "dotspec --version"):
            with self.subTest(missing=missing), self.assertRaises(ValueError):
                quickstart.check_agent_guide(rendered.replace(missing, ""))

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
