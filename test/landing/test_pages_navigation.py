"""Exercise the actual landing inputs and generated navigation for Pages."""
from html.parser import HTMLParser
from pathlib import Path
from shutil import copyfile
from tempfile import TemporaryDirectory
import subprocess
import sys
import unittest
from urllib.parse import urljoin


ROOT = Path(__file__).resolve().parents[2]
LANDING = ROOT / "landing"
CANONICAL_DOCS = "https://neolabs-systems.github.io/NeoAgent/docs/"
PAGES = ("index.html", "downloads.html")


class Links(HTMLParser):
    def __init__(self, path: Path):
        super().__init__()
        self.targets = []
        self.feed(path.read_text(encoding="utf-8"))

    def handle_starttag(self, tag, attrs):
        if tag == "a" and (href := dict(attrs).get("href")):
            self.targets.append(href)


class PagesNavigation(unittest.TestCase):
    def test_self_hosted_landing_keeps_status_and_canonical_docs(self):
        for name in PAGES:
            self.assertIn("/status", Links(LANDING / name).targets)
        self.assertEqual(Links(LANDING / "index.html").targets.count(CANONICAL_DOCS), 2)
        self.assertNotIn("https://neolabs-systems.github.io/NeoAgent/",
                         Links(LANDING / "index.html").targets)

    def test_only_the_exported_navigation_changes(self):
        with TemporaryDirectory() as output:
            site = Path(output)
            for name in PAGES:
                copyfile(LANDING / name, site / name)
            subprocess.run(
                [sys.executable, "-B", str(ROOT / "scripts" / "prepare_pages_navigation.py"),
                 str(site)],
                check=True,
            )
            for name, count in (("index.html", 2), ("downloads.html", 1)):
                with self.subTest(page=name):
                    original = Links(LANDING / name).targets
                    exported = Links(site / name).targets
                    self.assertEqual(exported, [
                        "docs/" if target == CANONICAL_DOCS else target
                        for target in original if target != "/status"
                    ])
                    self.assertNotIn("/status", exported)
                    self.assertIn("/app", exported)
                    self.assertEqual(exported.count("docs/"), count)
                    for origin in ("https://neolabs-systems.github.io/NeoAgent/",
                                   "https://neoagent.example/"):
                        page_url = urljoin(origin, name)
                        self.assertEqual(urljoin(page_url, "docs/"), urljoin(origin, "docs/"))


if __name__ == "__main__":
    unittest.main()
