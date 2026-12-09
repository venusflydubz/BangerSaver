"""Store images for Banger Saver (1080x1350, like Bounce's), from the logo and
real app screenshots taken by the automated tests (shot-*.png, window only).

    python3 res/store/make_store_images.py
"""
import os

from PIL import Image, ImageDraw, ImageFilter, ImageFont

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(os.path.dirname(HERE))
W, H = 1080, 1350
BG = (15, 17, 21)
ICE = (32, 160, 240)
CHROME = (230, 234, 240)
BLUEGREY = (144, 159, 180)
STEEL = (88, 97, 114)
GUN = (54, 56, 61)
F = "/usr/share/fonts/opentype/inter/Inter-%s.otf"


def font(w, s):
    return ImageFont.truetype(F % w, s)


def base():
    im = Image.new("RGB", (W, H), BG)
    glow = Image.new("L", (W, H), 0)
    ImageDraw.Draw(glow).ellipse((W * 0.1, -260, W * 0.9, 420), fill=60)
    glow = glow.filter(ImageFilter.GaussianBlur(120))
    im.paste(Image.new("RGB", (W, H), (20, 60, 110)), (0, 0), glow)
    return im


def logo(im, y, w):
    lg = Image.open(os.path.join(ROOT, "res/ui/logo_stacked.png")).convert("RGBA")
    lg = lg.resize((w, round(lg.height * w / lg.width)), Image.LANCZOS)
    im.paste(lg, ((W - w) // 2, y), lg)
    return y + lg.height


def blade(d, y, half):
    cx = W / 2
    d.polygon([(cx - half, y), (cx, y - 2.2), (cx + half, y), (cx, y + 2.2)], fill=GUN)
    r, k = 9, 1.8
    d.polygon([(cx, y - r), (cx + k, y - k), (cx + r, y), (cx + k, y + k), (cx, y + r), (cx - k, y + k), (cx - r, y), (cx - k, y - k)], fill=ICE)


def center(d, y, text, f, fill, spacing=0):
    if spacing:
        text = (" " * spacing).join(text)
    w = d.textlength(text, font=f)
    d.text(((W - w) / 2, y), text, font=f, fill=fill)


def shot(im, path, y, w):
    s = Image.open(path).convert("RGB")
    s = s.resize((w, round(s.height * w / s.width)), Image.LANCZOS)
    x = (W - w) // 2
    sh = Image.new("L", (W, H), 0)
    ImageDraw.Draw(sh).rounded_rectangle((x - 6, y - 6, x + w + 6, y + s.height + 6), 18, fill=170)
    sh = sh.filter(ImageFilter.GaussianBlur(28))
    im.paste(Image.new("RGB", (W, H), (16, 90, 170)), (0, 0), sh)
    mask = Image.new("L", s.size, 0)
    ImageDraw.Draw(mask).rounded_rectangle((0, 0, s.width - 1, s.height - 1), 12, fill=255)
    im.paste(s, (x, y), mask)
    ImageDraw.Draw(im).rounded_rectangle((x, y, x + w - 1, y + s.height - 1), 12, outline=GUN, width=2)
    return y + s.height


def footer(d):
    center(d, H - 98, "WINDOWS  ·  MAC  ·  ABLETON LIVE", font("SemiBold", 24), BLUEGREY, spacing=0)
    center(d, H - 58, "V E N U S   F L Y", font("SemiBold", 20), STEEL)


def hero(result_png):
    im = base()
    d = ImageDraw.Draw(im)
    y = logo(im, 56, 520)
    blade(d, y + 10, 400)
    center(d, y + 44, "RESCUE ABLETON PROJECTS", font("Bold", 50), CHROME)
    center(d, y + 106, "THAT WON'T OPEN", font("Bold", 50), CHROME)
    center(d, y + 180, "Fixes “Non-unique list ids” and the ID errors behind", font("Regular", 27), BLUEGREY)
    center(d, y + 216, "“The document is corrupt” — your original is never changed.", font("Regular", 27), BLUEGREY)
    shot(im, result_png, y + 290, 780)
    footer(d)
    return im


def how(check_png):
    im = base()
    d = ImageDraw.Draw(im)
    y = logo(im, 48, 420)
    blade(d, y + 8, 360)
    center(d, y + 40, "HOW IT WORKS", font("Bold", 46), CHROME, spacing=1)
    steps = [("1", "Drop the .als that Ableton says is corrupt"),
             ("2", "Watch 9 checks run in seconds"),
             ("3", "Open the new “_fixed” copy in Ableton")]
    sy = y + 116
    for n, t in steps:
        d.regular_polygon((180, sy + 20, 22), 8, rotation=22.5, fill=ICE)
        nw = d.textlength(n, font=font("Bold", 26))
        d.text((180 - nw / 2, sy + 4), n, font=font("Bold", 26), fill=BG)
        d.text((222, sy + 2), t, font=font("SemiBold", 31), fill=CHROME)
        sy += 64
    shot(im, check_png, sy + 26, 820)
    footer(d)
    return im


if __name__ == "__main__":
    hero(os.path.join(HERE, "shot-mac-result.png")).save(os.path.join(HERE, "Banger-Saver-product-image.png"))
    how(os.path.join(HERE, "shot-mac-running.png")).save(os.path.join(HERE, "Banger-Saver-how-it-works.png"))
    print("store images written")
