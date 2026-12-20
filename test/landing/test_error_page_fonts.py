"""The error page is served at the missing path, including nested ones."""
from html.parser import HTMLParser
from pathlib import Path
import re
import subprocess
import sys
import tempfile
import unittest
from urllib.parse import urljoin, urlparse

LANDING = Path(__file__).resolve().parents[2] / "landing"


class Links(HTMLParser):
    def __init__(self):
        super().__init__()
        self.items = []

    def handle_starttag(self, tag, attrs):
        if tag == "link":
            self.items.append(dict(attrs))


class ErrorPageFonts(unittest.TestCase):
    def check_fonts(self, html, prefix):
        links = Links()
        links.feed(html)
        page = "https://neoagent.example" + prefix + "/nested/unknown/page"
        targets = [urlparse(urljoin(page, link["href"])) for link in links.items]
        self.assertNotIn("fonts.googleapis.com", {t.netloc for t in targets})
        self.assertNotIn("fonts.gstatic.com", {t.netloc for t in targets})
        styles = {urljoin(page, link["href"]) for link in links.items
                  if "stylesheet" in link.get("rel", "").split()}
        css = "https://neoagent.example" + prefix + "/css/site.css"
        self.assertIn(css, styles)
        for style in styles:
            path = urlparse(style).path
            self.assertTrue(path.startswith(prefix + "/css/"), path)
            self.assertTrue((LANDING / path.removeprefix(prefix + "/")).is_file(), path)
        urls = re.findall(r"url\(['\"]?([^)'\"]+)", (LANDING / "css/site.css").read_text())
        self.assertTrue(urls)
        for font in urls:
            resource = urlparse(urljoin(css, font))
            self.assertEqual(resource.netloc, "neoagent.example")
            self.assertTrue((LANDING / resource.path.removeprefix(prefix + "/")).is_file(), font)

    def test_nested_missing_page_uses_bundled_fonts(self):
        self.check_fonts((LANDING / "404.html").read_text(), "")

    def test_project_pages_base_path(self):
        with tempfile.TemporaryDirectory() as tmp:
            page = Path(tmp) / "404.html"
            page.write_text((LANDING / "404.html").read_text())
            subprocess.run([sys.executable, str(LANDING.parent / "scripts/prepare_pages_404.py"),
                            str(page), "/NeoAgent"], check=True)
            self.check_fonts(page.read_text(), "/NeoAgent")


if __name__ == "__main__":
    unittest.main()
