"""Run directly with Python Playwright and a Chromium-compatible browser."""
import os
from pathlib import Path
from playwright.sync_api import sync_playwright

INDEX = Path(__file__).resolve().parents[2] / "landing" / "index.html"
with sync_playwright() as pw:
    with pw.chromium.launch(executable_path=os.getenv("CHROMIUM_PATH")) as browser:
        for width, motion, scripts in (
            (1280, "no-preference", True), (390, "no-preference", True),
            (320, "reduce", True), (390, "no-preference", False),
        ):
            context = browser.new_context(viewport={"width": width, "height": 844},
                                          reduced_motion=motion, java_script_enabled=scripts)
            page = context.new_page()
            errors = []
            page.on("pageerror", lambda exc: errors.append(str(exc)))
            page.goto(INDEX.as_uri(), wait_until="load")
            assert page.get_by_role("heading", level=1).is_visible()
            assert page.get_by_role("link", name="Get NeoAgent", exact=True).get_attribute("href") == "downloads.html"
            assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
            buttons = page.get_by_role("group", name="Choose an example task").get_by_role("button")
            if scripts:
                assert buttons.count() == 4
                for index, button in enumerate(buttons.all(), 1):
                    button.focus()
                    button.press("Enter")
                    assert button.get_attribute("aria-pressed") == "true"
                    rail = page.locator(".hrun-rail:visible")
                    assert rail.count() == 1 and rail.get_attribute("data-slide") == str(index)
                    assert page.locator(".hrun-prompt .hrun-slide:visible").get_attribute("data-slide") == str(index)
                    wire = rail.locator(".hrun-wire").first
                    animation = wire.evaluate("el => getComputedStyle(el).animationName")
                    assert animation == ("none" if motion == "reduce" else "hrun-trace")
            else:
                assert buttons.count() == 0
                assert page.locator(".hrun-rail:visible").count() == 1
                assert page.locator(".hrun-log").evaluate("el => getComputedStyle(el).opacity") == "1"
            print(width, motion, scripts, "load (ms):",
                  page.evaluate("performance.getEntriesByType('navigation')[0].loadEventEnd"))
            assert not errors, errors
            context.close()
