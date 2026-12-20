"""Point a built 404 page's root-relative links at its static site's base path."""
import re
import sys
from pathlib import Path


def prepare(page, base_path):
    prefix = base_path.rstrip("/")
    if not prefix:
        return
    if not re.fullmatch(r"/[A-Za-z0-9_.-]+", prefix):
        raise ValueError("expected an empty Pages base path or a repository path")
    html = page.read_text()
    page.write_text(re.sub(r'((?:href|src)=")/(?!/)', lambda m: m[1] + prefix + "/", html))


if __name__ == "__main__":
    prepare(Path(sys.argv[1]), sys.argv[2])
