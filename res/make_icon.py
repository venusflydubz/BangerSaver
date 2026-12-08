from PIL import Image, ImageDraw, ImageFilter
import math, sys
S = 1024
img = Image.new("RGBA", (S, S), (0, 0, 0, 0))
# background: rounded square with vertical gradient
grad = Image.new("RGBA", (S, S))
gd = ImageDraw.Draw(grad)
top, bot = (58, 16, 92), (14, 6, 28)
for y in range(S):
    t = y / (S - 1)
    gd.line([(0, y), (S, y)], fill=tuple(int(top[i] * (1 - t) + bot[i] * t) for i in range(3)) + (255,))
mask = Image.new("L", (S, S), 0)
ImageDraw.Draw(mask).rounded_rectangle([24, 24, S - 24, S - 24], radius=210, fill=255)
img.paste(grad, (0, 0), mask)
d = ImageDraw.Draw(img)
cx, cy = S / 2, S / 2
R_out, R_in = 400, 238
# ring shadow
sh = Image.new("RGBA", (S, S), (0, 0, 0, 0))
ImageDraw.Draw(sh).ellipse([cx - R_out, cy - R_out + 22, cx + R_out, cy + R_out + 22], fill=(0, 0, 0, 120))
sh = sh.filter(ImageFilter.GaussianBlur(18))
img.alpha_composite(sh)
d = ImageDraw.Draw(img)
# life ring: alternating red / white segments
red, white = (235, 48, 72, 255), (248, 244, 250, 255)
for k in range(8):
    start = -90 + k * 45 - 22.5 + 45 / 2
    d.pieslice([cx - R_out, cy - R_out, cx + R_out, cy + R_out], start, start + 45, fill=red if k % 2 == 0 else white)
# cut the hole
hole = Image.new("L", (S, S), 0)
ImageDraw.Draw(hole).ellipse([cx - R_in, cy - R_in, cx + R_in, cy + R_in], fill=255)
inner = Image.new("RGBA", (S, S), (0, 0, 0, 0))
inner.paste(grad, (0, 0), hole)
img.alpha_composite(inner)
d = ImageDraw.Draw(img)
# thin dark outlines for crispness
d.ellipse([cx - R_out, cy - R_out, cx + R_out, cy + R_out], outline=(20, 8, 30, 255), width=14)
d.ellipse([cx - R_in, cy - R_in, cx + R_in, cy + R_in], outline=(20, 8, 30, 255), width=14)
# lightning bolt in the middle
bolt = [(0.10, -1.00), (-0.55, 0.12), (-0.06, 0.12), (-0.22, 1.00), (0.56, -0.20), (0.06, -0.20), (0.30, -1.00)]
sc = 190
pts = [(cx + x * sc * 0.95, cy + y * sc) for x, y in bolt]
d.polygon([(x + 10, y + 12) for x, y in pts], fill=(0, 0, 0, 110))
d.polygon(pts, fill=(255, 214, 48, 255), outline=(40, 18, 10, 255), width=10)
img.save("/home/claude/bangersaver/res/banger_1024.png")
sizes = [256, 128, 64, 48, 40, 32, 24, 20, 16]
img.save("/home/claude/bangersaver/res/banger.ico", sizes=[(s, s) for s in sizes])
# preview strip
strip = Image.new("RGBA", (256 + 128 + 64 + 48 + 32 + 16 + 70, 260), (240, 240, 240, 255))
x = 5
for s in [256, 128, 64, 48, 32, 16]:
    strip.alpha_composite(img.resize((s, s), Image.LANCZOS), (x, 2)); x += s + 10
strip.save("/home/claude/icon_preview.png")
print("ok")
