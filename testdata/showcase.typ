#import "elegantpdf.typ": *
#show: elegant.with(json("meta.json"))

#section(2, 2, "text-and-lists")[#"Text and lists"]

#prose[#"A paragraph with "#strong[#"bold"]#", "#emph[#"italic"]#", "#emph[#strong[#"both"]]#", "#strike[#"struck"]#" text, "#raw("inline code")#" and "#link("https://example.com")[#"a link"]#". Quotes curl by themselves: “like this” and ‘like this’, and it’s the same for apostrophes. Numbers such as 1 250 000 or 25 % never break across lines – and a dash never starts one…"#footnote[#"A footnote sits at the foot of the page that refers to it."]#label("elegantpdf:fn:1")]

#prose[#list(tight: true, [#"First point"], [#"A longer second point that wraps onto another line, to show that the second line starts under the text and not under the bullet"

#list(tight: true, [#"A nested point"], [#"And another"])])]

#prose[#enum(start: 1, tight: true, [#"Numbered"], [#"List"])]

#prose[#checklist(true, (true, [#"A finished task"]), (false, [#"A task that waits"]))]

#prose[#terms(terms.item([#"Term"], [#"Its definition."]), )]

#section(3, 3, "a-third-level-heading")[#"A third-level heading"]

#quote(block: true)[#"A quote stands aside from the text without shouting."]

#callout("note", [#"Note"])[#"A note with the default title and "#raw("code")#"."]

#callout("tip", [#"A title of its own"])[#"A tip with a custom title."]

#callout("warning", [#"Warning"])[#"Something that must not be missed."]

#callout("caution", [#"Caution"])[#list(tight: true, [#"A risk with a list"], [#"and a second point"])]

#section(2, 2, "tables")[#"Tables"]

#data-table((left, left, right, right, ), ([#"Item"], [#"Description"], [#"Count"], [#"Price"], ), (([#strong[#"Migration"]], [#"Moving the database and files, including checks"], [#"1"], [#"$12"#sep(",")#"500"#sep(".")#"50"], ), ([#strong[#"Domain"]], [#"Change of owner, see "#link("https://example.com/documentation/domains/moving-between-accounts")[#keep("https:/")#keep("/")#keep("example.")#keep("com/")#keep("documentation/")#keep("domains/")#keep("moving-")#keep("between-")#keep("accounts")]], [#"2"], [#"$1"#sep(",")#"250"#sep(".")#"00"], ), ([#strong[#"Support"]], [#"Monthly operations"], [#"12"], [#"$108"#sep(",")#"000"#sep(".")#"00"], ), ), dense: 0)

#data-table((left, left, left, left, left, left, left, ), ([#"A"], [#"B"], [#"C"], [#"D"], [#"E"], [#"F"], [#"G"], ), (([#"A wide"], [#"table"], [#"of seven"], [#"columns"], [#"has smaller"], [#"type and tighter"], [#"gaps"], ), ), dense: 2)

#section(2, 2, "code")[#"Code"]

#codeblock("go", "// Render converts one markdown document to PDF.\nfunc (r *Renderer) Render(ctx context.Context, src []byte) ([]byte, error) {\n\tif len(src) == 0 {\n\t\treturn nil, errors.New(\"empty document\") // never happens\n\t}\n\treturn r.print(ctx, src, 42)\n}")

#lead[#"An image:"]

#picture("images/1.svg", alt: "Logo")
