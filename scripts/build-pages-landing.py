#!/usr/bin/env python3
"""Adapt staged NeoAgent landing HTML for static GitHub Pages hosting."""

import argparse
from html import escape
from html.parser import HTMLParser
from pathlib import Path


INSTANCE_LINKS = {"/app", "/status"}


class StaticLinks(HTMLParser):
    """Rewrite root-relative links and strip server-only links for Pages."""

    def __init__(self, source, prefix):
        super().__init__(convert_charrefs=False)
        self.source = source
        self.prefix = prefix
        self.edits = []
        self.removing_anchor = None
        self.lines = [0]
        self.lines.extend(i + 1 for i, char in enumerate(source) if char == "\n")

    def position(self):
        line, column = self.getpos()
        return self.lines[line - 1] + column

    def handle_starttag(self, tag, attrs):
        if self.removing_anchor is not None:
            return
        attributes = dict(attrs)
        href = attributes.get("href") or ""
        if tag == "a" and href.rstrip("/") in INSTANCE_LINKS:
            self.removing_anchor = self.position()
            return

        changed = False
        rewritten = []
        for name, value in attrs:
            if name in {"href", "src"} and value and value.startswith("/") and not value.startswith("//"):
                value = self.prefix + value[1:]
                changed = True
            rewritten.append(name if value is None else f'{name}="{escape(value, quote=True)}"')
        if tag == "html" and "data-static-pages" not in attributes:
            rewritten.append('data-static-pages="true"')
            changed = True
        if changed:
            raw = self.get_starttag_text()
            close = "/>" if raw.endswith("/>") else ">"
            start = self.position()
            self.edits.append((start, start + len(raw), "<" + " ".join([tag, *rewritten]) + close))

    def handle_endtag(self, tag):
        if tag == "a" and self.removing_anchor is not None:
            end = self.source.index(">", self.position()) + 1
            self.edits.append((self.removing_anchor, end, ""))
            self.removing_anchor = None

    def render(self):
        self.feed(self.source)
        self.close()
        if self.removing_anchor is not None:
            raise ValueError("unclosed instance link")
        output = self.source
        for start, end, replacement in reversed(self.edits):
            output = output[:start] + replacement + output[end:]
        return output


def pages_prefix(base_path):
    if base_path in {"", "/"}:
        return "/"
    if (
        not base_path.startswith("/")
        or "//" in base_path
        or any(char in base_path for char in "?#\\")
        or any(part in {".", ".."} for part in base_path.split("/"))
    ):
        raise ValueError("expected a root-relative Pages base path")
    return base_path.rstrip("/") + "/"


def adapt(site, base_path):
    prefix = pages_prefix(base_path)
    status_page = site / "status.html"
    if status_page.exists():
        status_page.unlink()
    for name in ("index.html", "downloads.html", "404.html"):
        page = site / name
        if not page.exists():
            continue
        source = page.read_text(encoding="utf-8")
        page.write_text(StaticLinks(source, prefix).render(), encoding="utf-8")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("site", type=Path)
    parser.add_argument("base_path")
    args = parser.parse_args()
    adapt(args.site, args.base_path)
