"""Draws the Banger Saver app icon in the logo pack's style:
chrome metal with a dark horizon band, black outlines, ice-blue glow.

    python3 res/make_icon.py        -> res/icon_1024.png, res/banger.ico, res/banger.icns
"""
import math
import os

from PIL import Image, ImageChops, ImageDraw, ImageFilter

HERE = os.path.dirname(os.path.abspath(__file__))
S = 1024
SS = 2  # supersample
W = S * SS


def chrome(size, top=0.0, bottom=1.0):
    """Vertical chrome gradient like the logo letters: bright, dark horizon, bright."""
    stops = [(0.00, (250, 252, 255)), (0.30, (214, 222, 233)), (0.47, (150, 162, 180)),
             (0.50, (24, 29, 41)), (0.56, (70, 80, 98)), (0.74, (196, 205, 218)), (1.00, (255, 255, 255))]
    g = Image.new("RGB", (1, size))
    for y in range(size):
        t = (y / (size - 1) - top) / (bottom - top)
        t = min(max(t, 0), 1)
        for (a, ca), (b, cb) in zip(stops, stops[1:]):
            if a <= t <= b:
                u = (t - a) / (b - a) if b > a else 0
                g.putpixel((0, y), tuple(int(ca[i] + (cb[i] - ca[i]) * u) for i in range(3)))
                break
    return g.resize((size, size))


def ice(size):
    g = Image.new("RGB", (1, size))
    for y in range(size):
        t = y / (size - 1)
        c0, c1, c2 = (170, 225, 255), (77, 184, 255), (24, 110, 214)
        if t < 0.5:
            u = t / 0.5
            c = tuple(int(c0[i] + (c1[i] - c0[i]) * u) for i in range(3))
        else:
            u = (t - 0.5) / 0.5
            c = tuple(int(c1[i] + (c2[i] - c1[i]) * u) for i in range(3))
        g.putpixel((0, y), c)
    return g.resize((size, size))


def circle_mask(cx, cy, r):
    m = Image.new("L", (W, W), 0)
    ImageDraw.Draw(m).ellipse([cx - r, cy - r, cx + r, cy + r], fill=255)
    return m


def main():
    img = Image.new("RGBA", (W, W), (0, 0, 0, 0))

    # Tile: dark navy rounded square with a soft ice glow (macOS-style margins).
    m = 100 * SS
    tile = Image.new("RGBA", (W, W), (0, 0, 0, 0))
    bg = Image.new("RGB", (W, W))
    bd = ImageDraw.Draw(bg)
    for y in range(W):
        t = y / (W - 1)
        bd.line([(0, y), (W, y)], fill=(int(9 + 6 * t), int(14 + 10 * t), int(26 + 18 * t)))
    tile_mask = Image.new("L", (W, W), 0)
    ImageDraw.Draw(tile_mask).rounded_rectangle([m, m, W - m, W - m], radius=185 * SS, fill=255)
    tile.paste(bg, (0, 0), tile_mask)
    glow = Image.new("L", (W, W), 0)
    ImageDraw.Draw(glow).ellipse([W * 0.18, W * 0.18, W * 0.82, W * 0.82], fill=150)
    glow = glow.filter(ImageFilter.GaussianBlur(90 * SS))
    glow = ImageChops.multiply(glow, tile_mask)
    tile.paste(Image.new("RGB", (W, W), (46, 155, 255)), (0, 0), glow)
    # tile edge highlight
    edge = Image.new("RGBA", (W, W), (0, 0, 0, 0))
    ImageDraw.Draw(edge).rounded_rectangle([m, m, W - m, W - m], radius=185 * SS, outline=(77, 184, 255, 110), width=4 * SS)
    tile = Image.alpha_composite(tile, edge)
    img = Image.alpha_composite(img, tile)

    cx = cy = W / 2
    R_out, R_in = 300 * SS, 172 * SS

    # Ice-blue glow behind the ring
    ring_glow = Image.new("L", (W, W), 0)
    d = ImageDraw.Draw(ring_glow)
    d.ellipse([cx - R_out - 18 * SS, cy - R_out - 18 * SS, cx + R_out + 18 * SS, cy + R_out + 18 * SS], fill=255)
    d.ellipse([cx - R_out + 40 * SS, cy - R_out + 40 * SS, cx + R_out - 40 * SS, cy + R_out - 40 * SS], fill=0)
    ring_glow = ring_glow.filter(ImageFilter.GaussianBlur(34 * SS))
    img.paste(Image.new("RGB", (W, W), (77, 184, 255)), (0, 0), ImageChops.multiply(ring_glow, tile_mask))
    # Dark centre with a faint ice glow, so the chrome bolt stands out
    hole = circle_mask(cx, cy, R_in)
    img.paste(Image.new("RGB", (W, W), (8, 13, 24)), (0, 0), hole)
    hg = circle_mask(cx, cy, R_in * 0.8).filter(ImageFilter.GaussianBlur(40 * SS)).point(lambda v: v * 70 // 255)
    img.paste(Image.new("RGB", (W, W), (46, 155, 255)), (0, 0), ImageChops.multiply(hg, hole))

    # Black outline ring (slightly bigger), then chrome ring
    outline = ImageChops.subtract(circle_mask(cx, cy, R_out + 16 * SS), circle_mask(cx, cy, R_in - 16 * SS))
    img.paste(Image.new("RGB", (W, W), (6, 8, 12)), (0, 0), outline)
    ring = ImageChops.subtract(circle_mask(cx, cy, R_out), circle_mask(cx, cy, R_in))
    chrome_img = Image.new("RGB", (W, W), 0)
    top, bot = (cy - R_out) / W, (cy + R_out) / W
    chrome_img.paste(chrome(int(2 * R_out)), (int(cx - R_out), int(cy - R_out)))
    img.paste(chrome_img, (0, 0), ring)

    # Four ice-blue bands (like a life ring's stripes), each with a black edge
    bands = Image.new("L", (W, W), 0)
    bd = ImageDraw.Draw(bands)
    for k in range(4):
        a = 45 + k * 90
        bd.pieslice([cx - R_out, cy - R_out, cx + R_out, cy + R_out], a - 17, a + 17, fill=255)
    bands = ImageChops.multiply(bands, ring)
    band_edges = bands.filter(ImageFilter.MaxFilter(13)).point(lambda v: 255 if v > 0 else 0)
    band_edges = ImageChops.subtract(band_edges, bands)
    band_edges = ImageChops.multiply(band_edges, ring)
    img.paste(Image.new("RGB", (W, W), (6, 8, 12)), (0, 0), band_edges)
    ice_img = Image.new("RGB", (W, W), 0)
    ice_img.paste(ice(int(2 * R_out)), (int(cx - R_out), int(cy - R_out)))
    img.paste(ice_img, (0, 0), bands)

    # Thin light rim highlights on the ring edges
    hl = Image.new("RGBA", (W, W), (0, 0, 0, 0))
    hd = ImageDraw.Draw(hl)
    hd.ellipse([cx - R_out + 6 * SS, cy - R_out + 6 * SS, cx + R_out - 6 * SS, cy + R_out - 6 * SS], outline=(255, 255, 255, 120), width=3 * SS)
    hd.ellipse([cx - R_in - 6 * SS, cy - R_in - 6 * SS, cx + R_in + 6 * SS, cy + R_in + 6 * SS], outline=(255, 255, 255, 90), width=3 * SS)
    img = Image.alpha_composite(img, hl)

    # Lightning bolt: chrome with a black outline and an ice glow
    sc = 128 * SS
    bolt = [(0.12, -1.00), (-0.58, 0.14), (-0.06, 0.14), (-0.24, 1.00), (0.60, -0.22), (0.07, -0.22), (0.32, -1.00)]
    pts = [(cx + x * sc * 0.92, cy + y * sc) for x, y in bolt]
    bmask = Image.new("L", (W, W), 0)
    ImageDraw.Draw(bmask).polygon(pts, fill=255)
    bglow = bmask.filter(ImageFilter.MaxFilter(25)).filter(ImageFilter.GaussianBlur(26 * SS))
    img.paste(Image.new("RGB", (W, W), (77, 184, 255)), (0, 0), bglow)
    bout = bmask.filter(ImageFilter.MaxFilter(21))
    img.paste(Image.new("RGB", (W, W), (6, 8, 12)), (0, 0), bout)
    bchrome = Image.new("RGB", (W, W), 0)
    bchrome.paste(chrome(int(2 * sc)), (int(cx - sc), int(cy - sc)))
    img.paste(bchrome, (0, 0), bmask)

    # Sparkle (the logo has little star glints)
    sp = Image.new("RGBA", (W, W), (0, 0, 0, 0))
    spd = ImageDraw.Draw(sp)
    sx, sy, r = cx - R_out * 0.58, cy - R_out * 0.83, 38 * SS
    spd.polygon([(sx, sy - r), (sx + r * 0.16, sy - r * 0.16), (sx + r, sy), (sx + r * 0.16, sy + r * 0.16),
                 (sx, sy + r), (sx - r * 0.16, sy + r * 0.16), (sx - r, sy), (sx - r * 0.16, sy - r * 0.16)], fill=(255, 255, 255, 235))
    img = Image.alpha_composite(img, sp.filter(ImageFilter.GaussianBlur(0.6 * SS)))

    final = img.resize((S, S), Image.LANCZOS)
    final.save(os.path.join(HERE, "icon_1024.png"))
    final.save(os.path.join(HERE, "banger.ico"), sizes=[(256, 256), (128, 128), (64, 64), (48, 48), (40, 40), (32, 32), (24, 24), (20, 20), (16, 16)])
    final.save(os.path.join(HERE, "banger.icns"))
    print("icon written")


if __name__ == "__main__":
    main()
