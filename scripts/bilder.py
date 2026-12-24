"""Gör spelets bilder ur originalen i images/.

- agent-board-empty.png  -> tavlan
- agent-board.png        -> prylarna. Den stämmer hål för hål med den tomma
  tavlan, så varje pryl tas som en ruta med mjuk kant och målad skugga.
  Rutorna skrivs ut som Tailwind-klasser för internal/web/gadgetboard.go.
- login_screen.png       -> inloggningsskylten
- logo_big.png           -> logotypen
- magnifier.jpeg         -> förstoringsglaset, blå bakgrund blir genomskinlig
- peg_*.jpeg             -> extrasakerna på tavlan och väggen, lila bakgrund
  blir genomskinlig
- avatar_*.png           -> avatarerna, små och stora (till förstoringsglaset)

    python3 scripts/bilder.py      (kräver Pillow, körs i projektmappen)
"""
import glob
import os
from PIL import Image, ImageChops, ImageFilter

OUT = "web/static/img/"
# x0, y0, x1, y1 i originalets pixlar
BOXES = {
    "lupp": (253, 330, 487, 818),
    "kikare": (493, 335, 884, 762),
    "ficklampa": (257, 824, 398, 1190),
    "handbojor": (423, 772, 582, 1194),
    "anteckningsbok": (603, 828, 858, 1218),
    "morsenyckel": (1854, 358, 2064, 742),
    "horlurar": (2080, 335, 2453, 870),
    "losskagg": (1868, 772, 2164, 1184),
    "kompass": (2188, 868, 2448, 1200),
}
FEATHER = 5

full = Image.open("images/agent-board.png").convert("RGB")
W, H = full.size
for key, box in BOXES.items():
    crop = full.crop(box)
    mask = Image.new("L", crop.size, 0)
    m = 2 * FEATHER
    mask.paste(255, (m, m, crop.width - m, crop.height - m))
    crop.putalpha(mask.filter(ImageFilter.GaussianBlur(FEATHER)))
    crop.save(f"{OUT}gadget-{key}.webp", quality=86, method=6)
    x0, y0, x1, _ = box
    size = os.path.getsize(f"{OUT}gadget-{key}.webp") // 1024
    print(f"{key}: left-[{100*x0/W:.2f}%] top-[{100*y0/H:.2f}%] w-[{100*(x1-x0)/W:.2f}%]  {size} kB")

board = Image.open("images/agent-board-empty.png").convert("RGBA")
board.save(OUT + "agent-board-empty.webp", quality=80, method=6)
print("tavlan", board.size, os.path.getsize(OUT + "agent-board-empty.webp") // 1024, "kB")

login = Image.open("images/login_screen.png").convert("RGBA").resize((1152, 1536), Image.LANCZOS)
login.save(OUT + "login-plaque.webp", quality=86, method=6)
logo = Image.open("images/logo_big.png").convert("RGBA").resize((512, 512), Image.LANCZOS)
logo.save(OUT + "logo_big.png", optimize=True)

# Förstoringsglaset: ju mer blått än rött/grönt, desto genomskinligare. Det blå
# räknas sedan bort ur kantpixlarna, så att det inte blir någon blå rand.
glass = Image.open("images/magnifier.jpeg").convert("RGB")
r, g, b = glass.split()
rest = ImageChops.lighter(r, g)
blue = ImageChops.subtract(b, rest)
alpha = blue.point(lambda v: 0 if v > 225 else 255 if v < 30 else round(255 * (225 - v) / 195))
glass = Image.merge("RGB", (r, g, ImageChops.darker(b, rest)))
glass.putalpha(alpha)
glass = glass.crop(alpha.point(lambda v: 255 if v > 128 else 0).getbbox())
glass = glass.resize((480, round(480 * glass.height / glass.width)), Image.LANCZOS)
glass.save(OUT + "forstoringsglas.webp", quality=88, method=6)
print("förstoringsglas", glass.size)

# Avatarerna: 128 px överallt i spelet och 800 px i förstoringsglaset. En ny
# avatar ska också läggas till i internal/db/avatars.go.
os.makedirs(OUT + "avatar/stor", exist_ok=True)
for path in sorted(glob.glob("images/avatar_*.png")):
    key = os.path.basename(path)[len("avatar_"):-len(".png")]
    img = Image.open(path).convert("RGBA")
    img = img.crop(img.getchannel("A").point(lambda v: 255 if v > 128 else 0).getbbox())
    img.resize((128, 128), Image.LANCZOS).save(f"{OUT}avatar/{key}.png", optimize=True)
    img = img.resize((800, 800), Image.LANCZOS)
    img.save(f"{OUT}avatar/stor/{key}.webp", quality=84, method=6)
    print("avatar", key, os.path.getsize(f"{OUT}avatar/stor/{key}.webp") // 1024, "kB")


def cut_out(path, width):
    """Klipper ut en sak ur den lila bakgrunden och lägger en mjuk skugga under."""
    img = Image.open(path).convert("RGB")
    r, g, b = img.split()
    # Hur lila en pixel är: bakgrunden ligger runt 250, sakerna nära 0.
    purple = ImageChops.subtract(ImageChops.darker(r, b), g)
    alpha = purple.point(lambda v: 0 if v > 215 else 255 if v < 30 else round(255 * (215 - v) / 185))
    # Ta bort det lila ur kanterna, annars syns en rosa rand.
    cut = Image.merge("RGB", (ImageChops.subtract(r, purple), g, ImageChops.subtract(b, purple)))
    cut.putalpha(alpha)
    cut = cut.crop(alpha.point(lambda v: 255 if v > 128 else 0).getbbox())
    cut = cut.resize((width, round(width * cut.height / cut.width)), Image.LANCZOS)
    pad = round(max(cut.size) * 0.04)
    out = Image.new("RGBA", (cut.width + 2 * pad, cut.height + 2 * pad))
    shade = Image.new("RGBA", out.size)
    shade.paste((0, 0, 0, 150), (pad + pad // 3, pad + pad // 2), cut.getchannel("A"))
    shade = shade.filter(ImageFilter.GaussianBlur(pad / 3))
    out.paste(cut, (pad, pad), cut)
    return Image.alpha_composite(shade, out)


# Extrasakerna, bredd i pixlar. Platserna står i internal/web/gadgetboard.go.
PEGS = {
    "map": 800, "efterlyst": 640,
    "forkladnad": 400, "peruk1": 360, "peruk2": 400,
    "medal1": 260, "medal2": 260, "medal3": 260,
}
for key, width in PEGS.items():
    img = cut_out(f"images/peg_{key}.jpeg", width)
    img.save(f"{OUT}peg-{key}.webp", quality=86, method=6)
    print("peg", key, img.size, os.path.getsize(f"{OUT}peg-{key}.webp") // 1024, "kB")
