---
title: Every element on a page
subtitle: A test document. It contains everything the converter can render, so a change to the styles is easy to check.
lang: en
toc: true
meta:
  For: Contributors
  Date: 17 December 2026
  Version: "1.0"
---

## Text and lists

A paragraph with **bold**, *italic*, ***both***, ~~struck~~ text, `inline code` and [a link](https://example.com). Quotes curl by themselves: "like this" and 'like this', and it's the same for apostrophes. Numbers such as 1 250 000 or 25 % never break across lines -- and a dash never starts one...[^1]

- First point
- A longer second point that wraps onto another line, to show that the second line starts under the text and not under the bullet
  - A nested point
  - And another
1. Numbered
2. List

- [x] A finished task
- [ ] A task that waits

Term
: Its definition.

### A third-level heading

> A quote stands aside from the text without shouting.

> [!NOTE]
> A note with the default title and `code`.

> [!TIP] A title of its own
> A tip with a custom title.

> [!WARNING]
> Something that must not be missed.

> [!CAUTION]
> - A risk with a list
> - and a second point

## Tables

| Item | Description | Count | Price |
|:--|:--|--:|--:|
| **Migration** | Moving the database and files, including checks | 1 | $12,500.50 |
| **Domain** | Change of owner, see https://example.com/documentation/domains/moving-between-accounts | 2 | $1,250.00 |
| **Support** | Monthly operations | 12 | $108,000.00 |

| A | B | C | D | E | F | G |
|--|--|--|--|--|--|--|
| A wide | table | of seven | columns | has smaller | type and tighter | gaps |

## Code

```go
// Render converts one markdown document to PDF.
func (r *Renderer) Render(ctx context.Context, src []byte) ([]byte, error) {
	if len(src) == 0 {
		return nil, errors.New("empty document") // never happens
	}
	return r.print(ctx, src, 42)
}
```

An image:

![Logo](logo.svg)

[^1]: A footnote sits at the foot of the page that refers to it.
