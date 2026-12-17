// The elegantpdf design.
//
// Go generates main.typ, which imports this file, passes the front matter as
// data (meta.json) and calls the functions below for each part of the
// document. Nothing from the document is evaluated as code: all of its text
// arrives as string literals.
//
// Lines are laid out like CSS line boxes: each line is as tall as its line
// height, with the extra space split above and below the text, and there is
// no leading between lines. Margins and padding are then plain distances
// between boxes, so they read like the CSS this design began as.

#let ink = rgb("#16191f")
#let muted = rgb("#5d6470")
#let hairline = rgb("#d9dde3")
#let tint = rgb("#f4f6f8")

#let text-font = "Schibsted Grotesk"
#let code-font = "JetBrains Mono"
#let text-width = 155mm // the longest comfortable line
#let gap = 3.2mm // under paragraphs, lists and other blocks

// The edges of a line box of height `height` (a multiple of the font size)
// for a font with the given ascender and descender.
#let line-box(height, ascender: 0.977, descender: 0.258) = {
  let half = (height - ascender - descender) / 2
  (top-edge: (ascender + half) * 1em, bottom-edge: -(descender + half) * 1em)
}
#let code-box(height) = line-box(height, ascender: 1.02, descender: 0.3)

// Set by `elegant`; everything else reads them.
#let accent-state = state("elegantpdf-accent", rgb("#1f4fd8"))
#let labels-state = state("elegantpdf-labels", (done: "Done", open: "Not done"))

// Callout colours. None means the accent.
#let tones = (
  note: none,
  important: none,
  tip: rgb("#18794e"),
  warning: rgb("#a15c00"),
  caution: rgb("#c02b2b"),
)

// Running text ----------------------------------------------------------------

// A paragraph, list or definition list, kept to a readable line length.
#let prose(body) = block(width: text-width, body)

// A paragraph that introduces the next block, a table or an image, and so
// stays on its page.
#let lead(body) = block(width: text-width, sticky: true, body)

// A word that must not break, such as e-mail. Between two kept pieces a line
// may break, which lets long addresses wrap without adding characters.
#let keep(s) = box(s)

// A digit separator in a number column: the font's tabular full stop and
// comma are too wide.
#let sep(s) = text(number-width: "proportional", s)

#let rule() = block(above: 8mm, below: 8mm, line(length: 100%, stroke: 0.5pt + hairline))

// Headings --------------------------------------------------------------------

// Sizes, letter spacing and margins of heading looks 1 to 4.
#let heading-looks = (
  (size: 21pt, tracking: -0.015em, above: 12mm, below: 4mm),
  (size: 15.5pt, tracking: -0.01em, above: 10mm, below: 3mm),
  (size: 11.5pt, tracking: 0em, above: 6.5mm, below: 1.6mm),
  (size: 10pt, tracking: 0em, above: 5mm, below: 1mm),
)

// A heading that looks like markdown level `look` and is tagged as `level`,
// which never skips one, as accessible PDFs require. `tight` closes the gap
// under a level 2 heading. `id` is the target of links to it.
#let section(look, level, id, tight: false, body) = {
  let it = heading-looks.at(calc.min(look, 4) - 1)
  let h = {
    show heading: h => block(
      above: if tight { 4mm } else { it.above },
      below: it.below,
      sticky: true,
      {
        set text(size: it.size, weight: 700, tracking: it.tracking, hyphenate: false, ..line-box(1.25))
        set par(justify: false)
        h.body
      },
    )
    heading(level: level, body)
  }
  if id == none { h } else { [#h#label(id)] }
}

// Blocks ------------------------------------------------------------------------

#let callout(kind, title, body) = context {
  let tone = tones.at(kind, default: none)
  if tone == none { tone = accent-state.get() }
  block(
    width: 100%,
    above: 5mm,
    below: 5mm,
    inset: (x: 5mm, y: 4mm),
    radius: 1.5mm,
    fill: color.mix((tone, 7%), (white, 93%), space: rgb),
    breakable: false,
    {
      block(above: 0mm, below: 1mm, text(weight: 700, fill: color.mix((tone, 85%), (black, 15%), space: rgb), title))
      body
    },
  )
}

// A list bullet like a browser's: a disc, or a circle in nested lists,
// centred on the x-height.
#let bullet(colour, filled) = box(height: 0.53em, align(horizon, circle(
  radius: 0.2em,
  fill: if filled { colour } else { none },
  stroke: if filled { none } else { 0.6pt + colour },
)))

// A checkbox: an outlined square, or a filled one with a tick. It is a small
// image whose text alternative says the task's state, which a screen reader
// reads out. It sits 1.05 mm below the top of the line, so its foot is just
// under the baseline. Units are tenths of a millimetre.
#let checkbox(done) = context {
  let labels = labels-state.get()
  let svg = if done {
    let accent = accent-state.get().to-hex()
    ("<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'>"
      + "<rect width='32' height='32' rx='6' fill='" + accent + "'/>"
      + "<path d='M6.4 16.6 13.4 23.7 25.6 9.6' fill='none' stroke='#fff' stroke-width='5' stroke-linecap='round' stroke-linejoin='round'/></svg>")
  } else {
    ("<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'>"
      + "<rect x='1.41' y='1.41' width='29.18' height='29.18' rx='5.3' fill='none' stroke='" + muted.to-hex() + "' stroke-width='2.82'/></svg>")
  }
  pad(top: 1.05mm, image(bytes(svg), format: "svg", width: 3.2mm, alt: if done { labels.done } else { labels.open }))
}

// A list whose items may be tasks. Each item is (done, body), where done is
// true, false, or none for an ordinary bullet.
#let checklist(tight, ..items) = {
  set list(marker: none, indent: 0mm, body-indent: 0mm)
  list(tight: tight, ..items.pos().map(((done, body)) => grid(
    columns: (6.3mm, 1fr),
    pad(left: 1.3mm, if done == none { context bullet(accent-state.get(), true) } else { checkbox(done) }),
    body,
  )))
}

// An image at its own size, but no wider than the page or taller than 200 mm,
// with soft corners. Go gives the width of pixel images, as a browser would
// show them; an SVG says its own size.
#let picture(path, alt: none, width: auto) = block(above: 2mm, below: gap, breakable: false, layout(region => {
  let natural = measure(image(path, width: width))
  let scale = calc.min(1.0, region.width / natural.width, 200mm / natural.height)
  block(clip: true, radius: 1mm, image(path, alt: alt, width: natural.width * scale))
}))

// A code block. Short ones stay on one page.
#let codeblock(lang, src) = block(breakable: src.split("\n").len() > 12, raw(block: true, lang: lang, src))

// Tables --------------------------------------------------------------------------

// Type size and cell gap for tables of up to 4 columns, 5 or 6, and 7 or more.
#let table-densities = ((size: 9pt, pad: 4mm), (size: 8.3pt, pad: 3mm), (size: 7.4pt, pad: 2mm))

// A table in the house style. Columns share the page width in proportion to
// their content, like a browser's automatic table layout. Columns aligned to
// the right hold numbers, which line up. Short tables stay on one page; long
// ones repeat their header.
#let data-table(aligns, header, rows, dense: 0) = {
  let d = table-densities.at(dense)
  let cols = aligns.len()
  let right-pad(i) = if i == cols - 1 { 0mm } else { d.pad }
  let number(i, body) = if aligns.at(i) == right { text(number-width: "tabular", body) } else { body }
  let head = header.enumerate().map(((i, c)) => text(weight: 600, c))
  let body = rows.map(r => r.enumerate().map(((i, c)) => number(i, c)))

  set text(size: d.size, ..line-box(1.45))
  set par(justify: false)
  block(above: 2mm, below: 5mm, breakable: rows.len() >= 8, layout(region => {
    let widths = range(cols).map(i => {
      let cells = (head.at(i, default: []),) + body.map(r => r.at(i, default: []))
      calc.max(..cells.map(c => measure(c).width)) + right-pad(i)
    })
    let total = widths.sum()
    let columns = if total <= region.width { widths.map(w => w / total * 1fr) } else { (auto,) * cols }
    table(
      columns: columns,
      stroke: none,
      inset: 0mm,
      table.header(..head.enumerate().map(((i, c)) => table.cell(
        align: aligns.at(i) + bottom,
        inset: (right: right-pad(i), bottom: 1.8mm),
        stroke: (bottom: 1pt + ink),
        c,
      ))),
      ..body
        .map(r => r.enumerate().map(((i, c)) => table.cell(
          align: aligns.at(i) + top,
          inset: (right: right-pad(i), y: 2.3mm),
          stroke: (bottom: 0.5pt + hairline),
          c,
        )))
        .flatten(),
    )
  }))
}

// Title and contents ------------------------------------------------------------

#let title-block(meta) = block(above: 0mm, below: 11mm, width: 100%, {
  block(width: 150mm, below: 0mm, {
    show heading: it => {
      set text(size: 29pt, weight: 700, tracking: -0.022em, hyphenate: false, ..line-box(1.1))
      set par(justify: false)
      it.body
    }
    heading(level: 1, outlined: false, meta.title)
  })
  if meta.subtitle != "" {
    block(above: 4mm, below: 0mm, width: 135mm, {
      set text(size: 12.5pt, fill: muted, hyphenate: false, ..line-box(1.45))
      set par(justify: false)
      meta.subtitle
    })
  }
  if meta.fields.len() > 0 {
    context block(above: 9mm, width: 100%, inset: (top: 3.5mm), stroke: (top: 1.5pt + accent-state.get()), {
      // Like CSS flex items: each as wide as its content, 10 mm apart.
      stack(dir: ltr, spacing: 10mm, ..meta.fields.map(((label, value)) => block(width: auto, {
        block(below: 0mm, text(size: 8.5pt, fill: muted, label))
        text(weight: 600, value)
      })))
    })
  }
})

#let contents(meta) = block(above: 0mm, below: 11mm, breakable: false, {
  block(above: 0mm, below: 2mm, text(size: 13pt, weight: 700, meta.labels.contents))
  show outline.entry: it => block(
    width: 100%,
    above: 0mm,
    below: 0mm,
    inset: (y: 1.8mm),
    stroke: (bottom: 0.5pt + hairline),
    link(it.element.location(), {
      let deep = it.level > 2
      set text(fill: if deep { muted } else { ink })
      pad(left: if deep { 6mm } else { 0mm }, grid(
        columns: (1fr, auto),
        column-gutter: 4mm,
        it.body(),
        text(number-width: "tabular", fill: muted, it.page()),
      ))
    }),
  )
  outline(title: none, depth: 3)
})

// The document ------------------------------------------------------------------

#let elegant(meta, body) = {
  let accent = rgb(meta.accent)
  set document(title: meta.documentTitle)
  set page(
    paper: "a4",
    margin: (top: 20mm, x: 20mm, bottom: 23mm),
    footer-descent: 40%,
    footer: context {
      set text(size: 8pt, fill: muted)
      grid(
        columns: (80%, 1fr),
        meta.footer, align(right, counter(page).display("1 / 1", both: true)),
      )
    },
  )
  // Ragged lines, hyphenated only where that clearly evens them out.
  set text(font: text-font, size: 10pt, fill: ink, lang: meta.lang, hyphenate: true, costs: (hyphenation: 300%), ..line-box(1.55))
  set par(leading: 0mm, spacing: gap, justify: false, linebreaks: "optimized")
  set block(above: 0mm, below: gap)
  set strong(delta: 200)
  set raw(theme: "code.tmTheme", tab-size: 4)

  show link: it => if type(it.dest) == str {
    underline(stroke: 0.5pt + accent, offset: 1.5pt, text(fill: accent, it))
  } else { it }

  // Typst shrinks raw text to 0.8 em by default; undo that, then size it here.
  show raw: set text(font: code-font, size: 1.25em, features: (calt: 0))
  show raw.where(block: false): it => box(fill: tint, radius: 0.6mm, inset: (x: 0.6mm), outset: (y: 0.6mm), text(
    size: 0.88em,
    it,
  ))
  show raw.where(block: true): it => block(width: 100%, fill: tint, radius: 1.5mm, inset: (x: 5mm, y: 4mm), {
    set text(size: 8.6pt, ..code-box(1.55))
    it
  })

  set list(
    marker: (bullet(accent, true), bullet(accent, false)),
    indent: 2.4mm,
    body-indent: 2.6mm,
    spacing: 1.2mm,
  )
  set enum(indent: 2.2mm, body-indent: 1.7mm, spacing: 1.2mm, numbering: n => text(
    fill: accent,
    weight: 600,
    number-width: "proportional",
    str(n) + ".",
  ))
  // A list inside a list item keeps a little distance from the item's text.
  show list: set block(above: 1.2mm)
  show enum: set block(above: 1.2mm)
  set terms(separator: linebreak(), hanging-indent: 0mm, indent: 0mm, spacing: 2mm)

  // A block quote has spacing of its own; give it a paragraph's.
  show quote.where(block: true): set block(above: 0mm, below: gap)
  show quote.where(block: true): it => block(inset: (left: 5mm), stroke: (left: 1.5pt + hairline), text(
    fill: muted,
    it.body,
  ))

  // The font has no superscript figures, so they are made smaller and raised,
  // as CSS does with <sup>.
  set super(typographic: false, size: 0.72em, baseline: -0.4em)
  set footnote.entry(separator: line(length: 30mm, stroke: 0.5pt + hairline), gap: 1.2mm, clearance: 6mm)
  // Entries are numbered like an ordered list.
  show footnote.entry: it => {
    set text(size: 8.5pt, fill: muted)
    let n = numbering("1.", ..counter(footnote).at(it.note.location()))
    grid(columns: (6.3mm, 1fr), pad(left: 1.7mm, text(fill: accent, weight: 600, n)), it.note.body)
  }

  accent-state.update(accent)
  labels-state.update(meta.labels)
  if meta.title != "" { title-block(meta) }
  if meta.toc { contents(meta) }
  body
}
