"""Banger Saver app icon: the favicon version of the logo - the chrome "B"
from the logo (with its sparkle and ice-blue glow) on a matte black tile.
Same family as Bounce's icon (its "B" glows red; Banger Saver's glows ice blue).

    python3 res/make_icon.py      (needs Pillow, numpy)

Writes:
    res/brand/Banger_Saver_B.png   the "B" cut out of the logo (transparent, full size)
    res/icon_1024.png              Mac app icon (tile with Apple's standard margin + shadow)
    res/banger.ico                 Windows icon, 16-256 px (tile fills the square)
    res/banger.icns                Mac icon file (the Mac build makes its own from icon_1024.png)
    res/brand/favicon-*.png, favicon.ico   for websites
"""
import os

import numpy as np
from scipy import ndimage
from PIL import Image, ImageChops, ImageDraw, ImageFilter

HERE = os.path.dirname(os.path.abspath(__file__))
LOGO = os.path.join(HERE, "brand", "Banger_Saver_logo.png")

# The B touches the A in the logo, so it is cut out along the gap between their
# outlines (logo pixel coordinates). The logo's blue glow is dropped and redrawn.
CUT = [(680, 0), (680, 420), (694, 466), (706, 474), (714, 490), (724, 506), (736, 522), (745, 546),
       (750, 580), (750, 760), (756, 780), (756, 880), (752, 900), (750, 930), (740, 960), (725, 1000),
       (725, 1012), (600, 1026), (480, 1040), (430, 1400)]

BG_EDGE = (10, 11, 14)      # matte black (logo outline)
BG_CENTER = (17, 27, 42)    # faint ice-blue lift behind the B
GLOW_NEAR = (60, 176, 255)  # logo glow, close to the letter
GLOW_FAR = (0, 86, 255)     # logo glow, outer haze
RIM = (54, 56, 61)          # gunmetal edge
HOLE = (14, 19, 28)         # the B's windows


def cut_b():
    im = Image.open(LOGO).convert("RGBA")
    arr = np.array(im).astype(int)
    glow = (arr[:, :, 2] - arr[:, :, 0]) > 90
    core = (arr[:, :, 3] > 128) & ~glow
    side = Image.new("L", im.size, 0)
    ImageDraw.Draw(side).polygon([(0, 0)] + CUT + [(0, 1400)], fill=255)
    mask = core & (np.array(side) > 0)
    out = np.zeros_like(arr)
    out[mask] = arr[mask]
    out[mask, 3] = 255
    # The B's two windows are see-through in the logo; fill them with dark glass.
    holes = ndimage.binary_fill_holes(mask) & ~mask
    out[holes] = HOLE + (255,)
    ys, xs = np.where(mask)
    b = Image.fromarray(out.astype("uint8")).crop((xs.min() - 2, ys.min() - 2, xs.max() + 3, ys.max() + 3))
    # soften the hard mask edge very slightly
    a = b.split()[3].filter(ImageFilter.GaussianBlur(0.6))
    b.putalpha(a)
    return b


def rounded(size, radius):
    ss = 4
    m = Image.new("L", (size * ss, size * ss), 0)
    ImageDraw.Draw(m).rounded_rectangle((0, 0, size * ss - 1, size * ss - 1), radius * ss, fill=255)
    return m.resize((size, size), Image.LANCZOS)


def tile(size, b_src, b_height=0.80):
    """A square tile (no margin): background, glow, B."""
    # background: radial lift toward the middle
    yy, xx = np.mgrid[0:size, 0:size].astype(float)
    cx, cy = size * 0.5, size * 0.47
    d = np.sqrt(((xx - cx) / (size * 0.62)) ** 2 + ((yy - cy) / (size * 0.62)) ** 2).clip(0, 1)
    t = (1 - d) ** 1.6
    bg = np.zeros((size, size, 3))
    for i in range(3):
        bg[:, :, i] = BG_EDGE[i] + (BG_CENTER[i] - BG_EDGE[i]) * t

    # the B, scaled to the tile
    h = int(size * b_height)
    w = int(b_src.width * h / b_src.height)
    b = b_src.resize((w, h), Image.LANCZOS)
    layer = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    ox, oy = (size - w) // 2 + int(size * 0.012), (size - h) // 2
    layer.alpha_composite(b, (ox, oy))
    alpha = np.array(layer.split()[3]).astype(float) / 255

    # glow, redrawn from the B's shape like the logo's
    def blur(r):
        return np.array(Image.fromarray((alpha * 255).astype("uint8")).filter(ImageFilter.GaussianBlur(r))).astype(float) / 255
    near, far = blur(size * 0.012), blur(size * 0.045)
    glow = np.zeros_like(bg)
    for i in range(3):
        glow[:, :, i] = GLOW_NEAR[i] * np.clip(near * 1.6, 0, 1) * 0.95 + GLOW_FAR[i] * np.clip(far * 1.5, 0, 1) * 0.75
    img = np.clip(bg + glow, 0, 255)

    base = Image.fromarray(img.astype("uint8")).convert("RGBA")
    base.alpha_composite(layer)
    return base


def finish(tile_img, size, margin, radius_frac, shadow):
    """Rounded tile placed on a transparent square with an optional drop shadow."""
    body = size - 2 * margin
    t = tile_img.resize((body, body), Image.LANCZOS)
    mask = rounded(body, int(body * radius_frac))
    # gunmetal rim, like the logo's outline
    rim = Image.new("L", (body, body), 0)
    ss = 4
    big = Image.new("L", (body * ss, body * ss), 0)
    lw = max(1, round(body * 0.004)) * ss
    ImageDraw.Draw(big).rounded_rectangle((lw // 2, lw // 2, body * ss - 1 - lw // 2, body * ss - 1 - lw // 2),
                                          int(body * radius_frac) * ss, outline=255, width=lw)
    rim = big.resize((body, body), Image.LANCZOS)
    rim_layer = Image.new("RGBA", (body, body), RIM + (0,))
    rim_layer.putalpha(rim.point(lambda v: int(v * 0.8)))
    t.alpha_composite(rim_layer)
    t.putalpha(ImageChops.multiply(t.split()[3], mask))

    out = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    if shadow:
        sh = Image.new("RGBA", (size, size), (0, 0, 0, 0))
        sm = Image.new("L", (size, size), 0)
        sm.paste(mask, (margin, margin + int(size * 0.012)))
        sm = sm.filter(ImageFilter.GaussianBlur(size * 0.018)).point(lambda v: int(v * 0.5))
        sh.putalpha(sm)
        out.alpha_composite(sh)
    out.alpha_composite(t, (margin, margin))
    return out


def main():
    b = cut_b()
    b.save(os.path.join(HERE, "brand", "Banger_Saver_B.png"))
    big = tile(2048, b)

    # Mac: Apple's icon grid (824 px tile on a 1024 canvas) with a soft shadow.
    mac = finish(big, 1024, 100, 0.2237, shadow=True)
    mac.save(os.path.join(HERE, "icon_1024.png"))
    mac.save(os.path.join(HERE, "banger.icns"))

    # Windows: the tile fills the square so the B stays big at 16-32 px.
    sizes = [256, 128, 64, 48, 40, 32, 24, 20, 16]
    frames = []
    for s in sizes:
        m = 0 if s <= 32 else max(1, round(s * 0.02))
        frames.append(finish(tile(max(512, s * 4), b, 0.92 if s <= 32 else 0.80), s, m, 0.18, shadow=False))
    frames[0].save(os.path.join(HERE, "banger.ico"), sizes=[(s, s) for s in sizes], append_images=frames[1:])

    # Website favicons
    fav = finish(tile(1024, b, 0.88), 512, 0, 0.18, shadow=False)
    for s in (16, 32, 48, 180, 192, 512):
        fav.resize((s, s), Image.LANCZOS).save(os.path.join(HERE, "brand", "favicon-%d.png" % s))
    small = [fav.resize((s, s), Image.LANCZOS) for s in (48, 32, 16)]
    small[0].save(os.path.join(HERE, "brand", "favicon.ico"), sizes=[(48, 48), (32, 32), (16, 16)], append_images=small[1:])
    print("icon written")


if __name__ == "__main__":
    main()
