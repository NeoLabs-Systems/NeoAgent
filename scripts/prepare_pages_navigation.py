"""Adapt the generated Pages HTML without changing an installed NeoAgent site."""
from pathlib import Path
import re
import sys


CANONICAL_DOCS = "https://neolabs-systems.github.io/NeoAgent/docs/"
STATUS_LINK_LINE = re.compile(r'^ *<a href="/status">Status</a> *\n', re.MULTILINE)


def prepare(site: Path) -> None:
    for name in ("index.html", "downloads.html"):
        page = site / name
        html = page.read_text(encoding="utf-8")
        html = STATUS_LINK_LINE.sub("", html)
        html = html.replace(f'href="{CANONICAL_DOCS}"', 'href="docs/"')
        page.write_text(html, encoding="utf-8")


if __name__ == "__main__":
    prepare(Path(sys.argv[1]))
