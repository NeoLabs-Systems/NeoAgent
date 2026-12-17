"""The error page is served at the missing path, including nested ones."""
from html.parser import HTMLParser
from pathlib import Path
import re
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
    def test_nested_missing_page_uses_bundled_fonts(self):
        links = Links()
        links.feed((LANDING / "404.html").read_text())
        page = "https://neoagent.example/nested/unknown/page"
        targets = [urlparse(urljoin(page, link["href"])) for link in links.items]
        self.assertNotIn("fonts.googleapis.com", {t.netloc for t in targets})
        self.assertNotIn("fonts.gstatic.com", {t.netloc for t in targets})
        styles = {urljoin(page, link["href"]) for link in links.items
                  if "stylesheet" in link.get("rel", "").split()}
        css = "https://neoagent.example/css/fonts.css"
        self.assertIn(css, styles)
        urls = re.findall(r"url\(['\"]?([^)'\"]+)", (LANDING / "css/fonts.css").read_text())
        self.assertTrue(urls)
        for font in urls:
            resource = urlparse(urljoin(css, font))
            self.assertEqual(resource.netloc, "neoagent.example")
            self.assertTrue((LANDING / resource.path.lstrip("/")).is_file(), font)


if __name__ == "__main__":
    unittest.main()
