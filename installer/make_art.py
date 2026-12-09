"""Makes the installer artwork from the Banger Saver logo (matte black + ice blue).

    python3 installer/make_art.py      (run from the repo root; needs Pillow)

Windows (NSIS): installer/windows/art/sidebar.bmp (164x314), header.bmp (150x57)
Mac (.pkg):     installer/mac/background.png (+ @2x) - logo in the bottom-left corner
"""
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
BG = (0x0F, 0x11, 0x15)
ICE = (0x20, 0xA0, 0xF0)
CHROME = (0xE6, 0xEA, 0xF0)
BLUEGREY = (0x90, 0x9F, 0xB4)
STEEL = (0x58, 0x61, 0x72)
GUNMETAL = (0x36, 0x38, 0x3D)
FONTS = "/usr/share/fonts/opentype/inter/"


def font(weight, size):
    for f in (FONTS + "Inter-%s.otf" % weight, "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"):
        if os.path.exists(f):
            return ImageFont.truetype(f, size)
    return ImageFont.load_default()


def logo(width):
    im = Image.open(os.path.join(ROOT, "res/ui/logo_stacked.png")).convert("RGBA")
    return im.resize((width, round(im.height * width / im.width)), Image.LANCZOS)


def blade(d, cx, y, half, s):
    d.polygon([(cx - half, y), (cx, y - 1.7 * s), (cx + half, y), (cx, y + 1.7 * s)], fill=GUNMETAL)
    r, k = 6 * s, 6 * s * 0.2
    d.polygon([(cx, y - r), (cx + k, y - k), (cx + r, y), (cx + k, y + k), (cx, y + r), (cx - k, y + k), (cx - r, y), (cx - k, y - k)], fill=ICE)


def center(d, y, text, f, fill, w):
    tw = d.textlength(text, font=f)
    d.text(((w - tw) / 2, y), text, font=f, fill=fill)


def sidebar():
    S = 4
    W, H = 164 * S, 314 * S
    im = Image.new("RGB", (W, H), BG)
    lg = logo(144 * S)
    im.paste(lg, ((W - lg.width) // 2, 26 * S), lg)
    d = ImageDraw.Draw(im)
    y = 26 * S + lg.height + 6 * S
    blade(d, W / 2, y, 66 * S, S)
    center(d, y + 15 * S, "P R O J E C T   R E S C U E", font("SemiBold", 10 * S), CHROME, W)
    center(d, y + 31 * S, "for Ableton Live Sets", font("Regular", 8.5 * S), BLUEGREY, W)
    y += 62 * S
    center(d, y, "F I X E S", font("SemiBold", 8 * S), ICE, W)
    for i, t in enumerate(["Non-unique list ids", "“The document is corrupt”", "Duplicate note IDs", "Automation ID errors"]):
        center(d, y + (16 + 14 * i) * S, t, font("Regular", 8.5 * S), CHROME, W)
    center(d, H - 46 * S, "Windows  ·  Mac", font("Regular", 7.5 * S), STEEL, W)
    center(d, H - 24 * S, "V E N U S   F L Y", font("SemiBold", 8 * S), STEEL, W)
    im = im.resize((164, 314), Image.LANCZOS)
    im.save(os.path.join(ROOT, "installer/windows/art/sidebar.bmp"))
    return im


def header():
    S = 4
    W, H = 150 * S, 57 * S
    im = Image.new("RGB", (W, H), BG)
    lg = Image.open(os.path.join(ROOT, "res/ui/logo_wide.png")).convert("RGBA")
    lw = 132 * S
    lg = lg.resize((lw, round(lg.height * lw / lg.width)), Image.LANCZOS)
    im.paste(lg, ((W - lw) // 2, (H - lg.height) // 2 - 3 * S), lg)
    d = ImageDraw.Draw(im)
    blade(d, W / 2, H - 9 * S, 58 * S, S * 0.8)
    im = im.resize((150, 57), Image.LANCZOS)
    im.save(os.path.join(ROOT, "installer/windows/art/header.bmp"))
    return im


def mac_background():
    # Transparent except a logo in the bottom-left, so it looks right in light and dark mode.
    for scale, name in ((1, "background.png"), (2, "background@2x.png")):
        W, H = 620 * scale, 418 * scale
        im = Image.new("RGBA", (W, H), (0, 0, 0, 0))
        lg = logo(150 * scale)
        im.paste(lg, (18 * scale, H - lg.height - 18 * scale), lg)
        im.save(os.path.join(ROOT, "installer/mac", name))


if __name__ == "__main__":
    sidebar().save("/tmp/look/bs_sidebar.png")
    header().save("/tmp/look/bs_header.png")
    mac_background()
    print("installer art written")
