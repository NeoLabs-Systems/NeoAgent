import importlib.util
import shutil
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SPEC = importlib.util.spec_from_file_location(
    "build_pages_landing", ROOT / "scripts" / "build-pages-landing.py"
)
MOD = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MOD)


class BuildPagesLandingTest(unittest.TestCase):
    def test_adapts_landing_for_github_pages_subpath(self):
        with tempfile.TemporaryDirectory() as tmp:
            site = Path(tmp) / "_site"
            shutil.copytree(ROOT / "landing", site)
            MOD.adapt(site, "/NeoAgent")

            self.assertFalse((site / "status.html").exists())
            for name in ("index.html", "downloads.html", "404.html"):
                text = (site / name).read_text(encoding="utf-8")
                self.assertIn('data-static-pages="true"', text)
                self.assertNotIn('href="/app"', text)
                self.assertNotIn('href="/status"', text)
            page404 = (site / "404.html").read_text(encoding="utf-8")
            self.assertIn('href="/NeoAgent/css/site.css"', page404)
            self.assertIn('src="/NeoAgent/js/cookie-notice.js"', page404)

    def test_handles_empty_base_path(self):
        self.assertEqual(MOD.pages_prefix(""), "/")
        self.assertEqual(MOD.pages_prefix("/"), "/")
        self.assertEqual(MOD.pages_prefix("/NeoAgent"), "/NeoAgent/")


if __name__ == "__main__":
    unittest.main()
