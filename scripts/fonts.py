#!/usr/bin/env python3
"""Builds the fonts the design uses, in assets/fonts/ttf.

The sources are the variable fonts in Google Fonts, pinned by commit and
checksum. Each weight the design uses becomes a static font (Typst would
embed a variable font as one weight only), cut down to Latin and Latin
Extended. Cutting keeps all kerning between the letters that stay, so a
Czech capital such as T with a caron kerns with the next letter like T does.

Needs fontTools: pip install fonttools. Downloads into ~/.cache/elegantpdf
once. The output is reproducible.
"""
import hashlib
import pathlib
import shutil
import urllib.request

from fontTools import subset
from fontTools.ttLib import TTFont
from fontTools.varLib import instancer

COMMIT = "731277002495d04cd9790f1ae3eddd88ec55a887"  # google/fonts
SOURCES = {
    "SchibstedGrotesk[wght].ttf": ("schibstedgrotesk", "6ceeadf6be8e1fd7687011c7fa38ed0edd1abe967a0b73d97caec183552e823d"),
    "SchibstedGrotesk-Italic[wght].ttf": ("schibstedgrotesk", "b49fedb6f3a2ff9b43e13351888641505dc8e5f300941e597eecbc3f52ba357b"),
    "JetBrainsMono[wght].ttf": ("jetbrainsmono", "48715a42ec242c21e9f02692891e147d022299a52e48d5e413e1a942193ffeda"),
    "JetBrainsMono-Italic[wght].ttf": ("jetbrainsmono", "85ae2a5cd3f56baf1ce1c21a851322c58e3d8fbe8e8ad4a4d090a820dd7fe558"),
}
# Output file, source, weight.
STYLES = [
    ("schibsted-grotesk-400-normal.ttf", "SchibstedGrotesk[wght].ttf", 400),
    ("schibsted-grotesk-600-normal.ttf", "SchibstedGrotesk[wght].ttf", 600),
    ("schibsted-grotesk-700-normal.ttf", "SchibstedGrotesk[wght].ttf", 700),
    ("schibsted-grotesk-400-italic.ttf", "SchibstedGrotesk-Italic[wght].ttf", 400),
    ("schibsted-grotesk-700-italic.ttf", "SchibstedGrotesk-Italic[wght].ttf", 700),
    ("jetbrains-mono-400-normal.ttf", "JetBrainsMono[wght].ttf", 400),
    ("jetbrains-mono-400-italic.ttf", "JetBrainsMono-Italic[wght].ttf", 400),
]
# Google Fonts' latin and latin-ext ranges.
UNICODES = (
    "U+0000-00FF,U+0131,U+0152-0153,U+02BB-02BC,U+02C6,U+02DA,U+02DC,U+0304,U+0308,U+0329,"
    "U+2000-206F,U+20AC,U+2122,U+2191,U+2193,U+2212,U+2215,U+FEFF,U+FFFD,"
    "U+0100-02BA,U+02BD-02C5,U+02C7-02CC,U+02CE-02D7,U+02DD-02FF,U+1D00-1DBF,U+1E00-1E9F,"
    "U+1EF2-1EFF,U+2020,U+20A0-20AB,U+20AD-20C0,U+2113,U+2C60-2C7F,U+A720-A7FF"
)

root = pathlib.Path(__file__).resolve().parent.parent / "assets" / "fonts"
out = root / "ttf"
cache = pathlib.Path.home() / ".cache" / "elegantpdf" / COMMIT


def source(name):
    """The pinned source font, downloaded once and checked."""
    family, digest = SOURCES[name]
    path = cache / name
    if not path.exists():
        cache.mkdir(parents=True, exist_ok=True)
        quoted = name.replace("[", "%5B").replace("]", "%5D")
        url = f"https://raw.githubusercontent.com/google/fonts/{COMMIT}/ofl/{family}/{quoted}"
        with urllib.request.urlopen(url, timeout=60) as r:  # a fixed https address
            path.write_bytes(r.read())
    if hashlib.sha256(path.read_bytes()).hexdigest() != digest:
        path.unlink()
        raise SystemExit(f"{name}: checksum mismatch")
    return path


def build(target, name, weight):
    font = TTFont(source(name), recalcTimestamp=False)
    created, modified = font["head"].created, font["head"].modified
    font = instancer.instantiateVariableFont(font, {"wght": weight}, updateFontNames=True)
    options = subset.Options()
    options.layout_features = ["*"]  # kerning, ligatures, figures
    options.name_IDs = ["*"]
    options.notdef_outline = True
    options.hinting = False  # Typst does not hint
    sub = subset.Subsetter(options)
    sub.populate(unicodes=subset.parse_unicodes(UNICODES))
    sub.subset(font)
    font["OS/2"].usWeightClass = weight
    font["head"].created, font["head"].modified = created, modified
    font.recalcTimestamp = False
    font.save(out / target, reorderTables=True)
    print((out / target).relative_to(root.parent.parent))


out.mkdir(exist_ok=True)
for target, name, weight in STYLES:
    build(target, name, weight)
# The licences travel with the fonts.
for f in sorted(root.glob("*-LICENSE.txt")):
    shutil.copyfile(f, out / f.name)
