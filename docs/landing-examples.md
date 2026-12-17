# Landing page examples

The first screen answers two questions before showing an example: what NeoAgent does, and where to get it. The example selector lets someone follow one task from request to outcome at their own pace. The current example is available without JavaScript. After enhancement, keyboard, touch and pointer users can select all four; the pressed state and the exposed transcript always agree.

The interaction uses native buttons, the design system's existing CSS and one local script. No animation library, video, new image, or third-party request is needed. On selection, a short trace draws through the stages in order, horizontally on desktop and vertically on narrow screens. It never delays the transcript or repeats; reduced motion disables both trace and fade. The mascot responds to selection instead of polling an animation clock. Existing self-hosted fonts and their OFL notices remain in `landing/fonts`.

Run `python test/landing/hero_examples.py` with Python Playwright and its Chromium installed. To use an existing compatible Chromium, set `CHROMIUM_PATH`. The smoke test opens the checked-in page at desktop and narrow viewport widths, operates the selector by keyboard, checks reduced motion and verifies a readable no-JavaScript fallback. Emulation is not a physical-device performance measurement.
