# Designs

Every `.html` file is one artboard: a poster, a slide, a screen, a page. It is ordinary HTML with CSS and, where something has to react, plain JavaScript. Shared styles go into a `.css` file, drawings into the page or an `.svg` file. Artboards are shown in the order of their file names.

```html
<html lang="en">
<head>
<title>Night swim</title>
<meta name="artboard" content="1080x1350">
<link rel="stylesheet" href="style.css">
<style>
  body { margin: 0; height: 1350px; display: grid; grid-template-rows: 1fr auto; background: var(--water); color: #f3efe2; }
  h1 { margin: 0; padding: 72px; font: 400 250px/.86 Anton; text-transform: uppercase; }
  footer { display: flex; justify-content: space-between; padding: 72px; font: 600 38px/1.3 Archivo; }
</style>
</head>
<body>
<h1>Night<br>swim</h1>
<footer><span>Friday, 21 June<br>21:00 to 01:00</span><span>{{price}} at the door</span></footer>
</body>
</html>
```

## The artboard

- `<meta name="artboard" content="1080x1350">` is its size in pixels. `210x297mm` is a sheet of paper, `1440xauto` a page as long as its content. Without it: 1280 wide, as long as its content.
- `<title>` is its name. Text that leaves a fixed size is lost, so size type and boxes to what they hold.
- A link such as `<a href="settings.html">` leads to that artboard when the user tries the design out. Make screens of an app or a site this way.
- Nothing is loaded from the network: no CDN, no web fonts, no remote pictures. A picture is shown by the path a tool returned for it, or by its path in the workspace: `<img src="photo.jpg" alt="...">`, up to 6 MB. Draw icons and shapes as inline SVG.
- Fonts that are always there: Anton, Archivo (also narrow and wide with `font-stretch: 62%` to `125%`), Bricolage Grotesque, Caveat, Fraunces, Instrument Sans, Instrument Serif, Inter, JetBrains Mono, Newsreader, Schibsted Grotesk. They cover Western European languages; for others add `system-ui` or `serif` behind.

## Controls

`controls.json` offers the user a few settings that change the design without you:

```json
[
  {"name": "water", "label": "Water", "value": "#123c4a"},
  {"name": "price", "label": "Price", "value": "12 €"},
  {"name": "size", "value": 40, "min": 24, "max": 64, "unit": "px"},
  {"name": "side", "value": "left", "options": ["left", "right"]},
  {"name": "grain", "value": true}
]
```

Each one reaches every artboard in three ways: `var(--water)` in CSS, `{{price}}` in a text, and `data-side="left"` on `<html>` for selectors such as `:root[data-side="right"] .photo` and for scripts. Offer what a person would want to try: the main color, a size, a date, a layout. A price or a name that appears in several places belongs here too.

## Working well

- Decide first who looks at it, where, and what they should do or feel. Take colors, type and pictures from the subject itself, and let one idea carry the design. If it would suit any other subject just as well, it is not there yet.
- Use what the user has: their logo, colors, photos and words. Ask for missing facts or leave a visible gap; never invent dates, prices, quotes, customers or numbers.
- One element is clearly the largest. Few sizes, far apart, are better than many close ones. Two typefaces are enough.
- Line things up on a few edges, and keep related things close and others apart. Empty space is part of the design.
- Avoid what every generated page has: purple gradients, a row of three rounded cards with icons, a pill above the headline, colored bars on the left of boxes, emoji as icons, a small label in capitals over every section.
- Real states count: the empty list, the long name, the error, the pressed button. Things to tap are at least 44 pixels high.
- Distance matters: a post of 1080 pixels is seen at a third of its size on a phone, so 28 pixels is the smallest text. A slide is read across a room: from 28 pixels at 1920x1080, one thought per slide. Print: from 8 pt.
- Several directions are several artboards: `a-….html`, `b-….html`. Make them differ in idea, not in color.
- Put the first version on the canvas early, look at the picture, then improve it with small edits. The user can change texts by hand; read again before you replace a whole file.

## Looking at it

Every change comes back with a picture of all artboards and with findings: text that is cut off, covered, off the edge or hard to read, missing files, failing scripts. Findings are observations, not orders. Leave one alone when it is meant to be so. The picture may be too small for details; `canvas_read` takes a `view`:

- `{"artboard": "index.html"}` shows one, and `"area": [left, top, width, height]` a piece of it, up close. Look at long pages piece by piece.
- `"width": 390` shows it at another width, for pages that have to work on a phone too.
- `"click": ["#menu", ".save"]` clicks first and shows what happens then.

## Files

`png` in full size (paper at 300 dpi, small screens sharper than their size), `pdf` with one page per artboard, `html` as one file that works everywhere. With `part`, the name or file of an artboard, only that one is saved; `png` without it puts several into one overview.
