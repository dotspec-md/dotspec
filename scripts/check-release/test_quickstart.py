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

    def test_agent_prompts(self):
        site = quickstart.ROOT / "mintlify"
        home = (site / "index.mdx").read_text(encoding="utf-8")
        install = (site / "get-started/install.mdx").read_text(encoding="utf-8")
        snippet = (site / "snippets/install-agent.mdx").read_text(encoding="utf-8")

        def prompt(page, task):
            description, text = re.search(r'<Prompt description="([^"]+)">(.+)</Prompt>', page).groups()
            self.assertEqual(description, text.replace("`", ""))
            self.assertIn(f"`{quickstart.AGENT_URL}`", text)
            self.assertIn(task, text)
            self.assertIn(f"]({quickstart.AGENT_URL})", page.split('<Visibility for="agents">')[1])
            return text

        setup = prompt(home, "set up dotspec in this repository")
        self.assertLess(home.index(setup), home.index("#manual-installation"))
        readme = (quickstart.ROOT / "README.md").read_text(encoding="utf-8")
        self.assertLess(readme.index(f"```text\n{setup}\n```"), readme.index("https://dotspec.md/install.sh"))
        prompt(snippet, "install and verify")
        prompt(install, "upgrade and verify")
        for page in (install, self.page):
            self.assertLess(page.index("<InstallAgent />"), page.index("<InstallAlpha />"))

    def test_agent_guide(self):
        site = quickstart.ROOT / "mintlify"
        guide = (site / "setup.mdx").read_text(encoding="utf-8")
        installers = (site / "snippets/install-alpha.mdx").read_text(encoding="utf-8")
        rendered = guide.replace("<InstallAlpha />", installers)
        quickstart.check_agent_guide(rendered)
        for missing in ("install.ps1", "install.sh", "dotspec --version", "dotspec upgrade --dry-run",
                        "dotspec upgrade`", "dotspec docs adoption", "dotspec init", "dotspec build", "dotspec check"):
            with self.subTest(missing=missing), self.assertRaises(ValueError):
                quickstart.check_agent_guide(rendered.replace(missing, ""))

    def test_pinned_installers_match_the_published_release(self):
        site = quickstart.ROOT / "mintlify"
        install = (site / "get-started/install.mdx").read_text(encoding="utf-8")
        tag = quickstart.release_tag(self.page)
        self.assertIn(f"`{tag[1:]}`", install)
        base = f"https://raw.githubusercontent.com/dotspec-md/dotspec/{tag}/install"
        self.assertIn(f"curl -fsSL {base}/install.sh | sh", install)
        self.assertIn(f"irm {base}/install.ps1 | iex", install)

    def test_published_exercise(self):
        self.assertTrue(quickstart.release_tag(self.page).startswith("v"))
        with TemporaryDirectory() as temporary:
            binary = Path(temporary) / ("dotspec.exe" if os.name == "nt" else "dotspec")
            subprocess.run(["go", "build", "-o", binary, "."], cwd=quickstart.ROOT, check=True)
            self.assertEqual(quickstart.exercise(binary, self.page), "specification/booking-desk.system.spec-report.md")

    def test_headings_are_editorial(self):
        renamed = re.sub(r'<Step title="[^"]+"', '<Step title="New heading"', self.page)
        self.assertEqual(quickstart.release_tag(self.page), quickstart.release_tag(renamed))
        self.assertEqual(quickstart.instructions(self.page), quickstart.instructions(renamed))

    def test_incomplete_instructions(self):
        for step in ("dotspec init", "dotspec new", "specs/booking-desk.system.spec.md",
                     "keep the original reservation", "**Statement**", "**Criterion**", "dotspec check"):
            with self.subTest(step=step), self.assertRaises(ValueError):
                quickstart.instructions(self.page.replace(step, ""))
