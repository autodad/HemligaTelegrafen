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
- chifferskiva.png       -> chifferskivans två delar (vänster halva är yttre
  ringen, höger halva den vridbara skivan); bokstäverna ritas i ciphertool.js
- skytalestav_sida.png   -> staven
- hemlig_knapp.png       -> knappen till hemliga radion, släckt och tänd
- bakgrund_hemlig.jpeg   -> bakgrunden i hemliga radion och kodknäckaren
- avatar_*.png           -> avatarerna, små och stora (till förstoringsglaset)
- Logo_banner.png        -> skylten i menyn
- button_*.png           -> menyns knappar

    python3 scripts/bilder.py      (kräver Pillow, körs i projektmappen)

Till ett språk eller ett tema: lägg originalen med samma namn och storlek som i
images/ i en egen mapp. Bara de som finns där görs om. Finns logo_big.png men
ingen tavla eller inloggningsskylt sätts logotypen på de vanliga.

    python3 scripts/bilder.py --fran mina-bilder --till themes/rymden/img
    python3 scripts/bilder.py --fran mina-bilder --till lang/en/img
"""
import argparse
import glob
import os
import sys
from PIL import Image, ImageChops, ImageFilter

parser = argparse.ArgumentParser(description="Gör spelets bilder ur originalen.")
parser.add_argument("--fran", default="images", help="mappen med original")
parser.add_argument("--till", default="web/static/img", help="mappen att skriva till")
args = parser.parse_args()
SRC = args.fran.rstrip("/") + "/"
OUT = args.till.rstrip("/") + "/"
if not os.path.isdir(SRC):
    sys.exit(f"Mappen {SRC} finns inte.")
os.makedirs(OUT, exist_ok=True)


def have(name):
    return os.path.exists(SRC + name)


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

if have("agent-board.png"):
    full = Image.open(SRC + "agent-board.png").convert("RGB")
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

if have("agent-board-empty.png"):
    board = Image.open(SRC + "agent-board-empty.png").convert("RGBA")
    board.save(OUT + "agent-board-empty.webp", quality=80, method=6)
    print("tavlan", board.size, os.path.getsize(OUT + "agent-board-empty.webp") // 1024, "kB")

elif have("logo_big.png"):
    # Bara logotypen är ritad: sätt den på tavlan, precis ovanpå den svenska.
    board = Image.open("images/agent-board-empty.png").convert("RGBA")
    logo = Image.open(SRC + "logo_big.png").convert("RGBA").resize((1170, 1170), Image.LANCZOS)
    board.alpha_composite(logo, (759, 174))
    board.save(OUT + "agent-board-empty.webp", quality=80, method=6)

if have("login_screen.png") or have("logo_big.png"):
    if have("login_screen.png"):
        login = Image.open(SRC + "login_screen.png").convert("RGBA")
    else: # bara logotypen är ritad, som för tavlan
        login = Image.open("images/login_screen.png").convert("RGBA")
        logo = Image.open(SRC + "logo_big.png").convert("RGBA").resize((759, 759), Image.LANCZOS)
        login.alpha_composite(logo, (484, 121))
    login = login.resize((1152, 1536), Image.LANCZOS)
    login.save(OUT + "login-plaque.webp", quality=86, method=6)

if have("logo_big.png"):
    logo = Image.open(SRC + "logo_big.png").convert("RGBA").resize((512, 512), Image.LANCZOS)
    logo.save(OUT + "logo_big.png", optimize=True)

# Förstoringsglaset: ju mer blått än rött/grönt, desto genomskinligare. Det blå
# räknas sedan bort ur kantpixlarna, så att det inte blir någon blå rand.
if have("magnifier.jpeg"):
    glass = Image.open(SRC + "magnifier.jpeg").convert("RGB")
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
for path in sorted(glob.glob(SRC + "avatar_*.png")):
    os.makedirs(OUT + "avatar/stor", exist_ok=True)
    key = os.path.basename(path)[len("avatar_"):-len(".png")]
    img = Image.open(path).convert("RGBA")
    img = img.crop(img.getchannel("A").point(lambda v: 255 if v > 128 else 0).getbbox())
    img.resize((128, 128), Image.LANCZOS).save(f"{OUT}avatar/{key}.png", optimize=True)
    img = img.resize((800, 800), Image.LANCZOS)
    img.save(f"{OUT}avatar/stor/{key}.webp", quality=84, method=6)
    print("avatar", key, os.path.getsize(f"{OUT}avatar/stor/{key}.webp") // 1024, "kB")

# Menyn: skylten och knapparna. De små runda knapparna (108 av 128 px) får lika
# stor ram allihop, så att ljudknappen inte hoppar när symbolen byts.
if have("Logo_banner.png"):
    Image.open(SRC + "Logo_banner.png").convert("RGBA").resize((373, 160), Image.LANCZOS).save(
        OUT + "logo_banner.png", optimize=True)

NAV = {
    "home": ("home", 108, 128), "sound": ("sound", 108, 128),
    "sound_off": ("sound_off", 108, 128), "logout": ("logout", 108, 128),
    "trana": ("trana", 160, 160), "radio": ("radio", 160, 160),
    "inkorg": ("inkorg", 160, 160), "inkorg_messages": ("inkorg_msg", 160, 160),
}
for src, (key, size, canvas) in NAV.items():
    if not have(f"button_{src}.png"):
        continue
    img = Image.open(f"{SRC}button_{src}.png").convert("RGBA")
    img = img.crop(img.getchannel("A").point(lambda v: 255 if v > 128 else 0).getbbox())
    img = img.resize((size, size), Image.LANCZOS)
    out = Image.new("RGBA", (canvas, canvas))
    out.paste(img, ((canvas - size) // 2, (canvas - size) // 2))
    out.save(f"{OUT}nav_{key}.png", optimize=True)
    print("knapp", key, os.path.getsize(f"{OUT}nav_{key}.png") // 1024, "kB")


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
    if not have(f"peg_{key}.jpeg"):
        continue
    img = cut_out(f"{SRC}peg_{key}.jpeg", width)
    img.save(f"{OUT}peg-{key}.webp", quality=86, method=6)
    print("peg", key, img.size, os.path.getsize(f"{OUT}peg-{key}.webp") // 1024, "kB")

# Chifferskivan: de två delarna ligger bredvid varandra i originalet.
if have("chifferskiva.png"):
    disc = Image.open(SRC + "chifferskiva.png").convert("RGBA")
    half = 1460
    for key, box in {"yttre": (0, 0, half, disc.height), "inre": (half, 0, disc.width, disc.height)}.items():
        part = disc.crop(box)
        part = part.crop(part.getchannel("A").point(lambda v: 255 if v > 128 else 0).getbbox())
        part = part.resize((560, 560), Image.LANCZOS)
        part.save(f"{OUT}skiva-{key}.webp", quality=86, method=6)
        print("chifferskiva", key, os.path.getsize(f"{OUT}skiva-{key}.webp") // 1024, "kB")

# Skytalestaven: beslagen i ändarna behåller sin form och träet emellan töjs
# med tjockleken (border-image på .rod i input.css).
if have("skytalestav_sida.png"):
    rod = Image.open(SRC + "skytalestav_sida.png").convert("RGBA")
    rod = rod.crop(rod.getchannel("A").point(lambda v: 255 if v > 128 else 0).getbbox())
    rod = rod.resize((1000, round(1000 * rod.height / rod.width)), Image.LANCZOS)
    rod.save(OUT + "stav.webp", quality=86, method=6)
    print("stav", rod.size, os.path.getsize(OUT + "stav.webp") // 1024, "kB")

if have("bakgrund_hemlig.jpeg"):
    secret = Image.open(SRC + "bakgrund_hemlig.jpeg").convert("RGB").resize((1080, 1920), Image.LANCZOS)
    secret.save(OUT + "bakgrund-hemlig.webp", quality=78, method=6)
    print("hemlig bakgrund", os.path.getsize(OUT + "bakgrund-hemlig.webp") // 1024, "kB")

# Hemliga knappen: släckt till vänster och tänd till höger i originalet.
if have("hemlig_knapp.png"):
    knob = Image.open(SRC + "hemlig_knapp.png").convert("RGBA")
    for key, box in {"av": (0, 0, knob.width // 2, knob.height), "pa": (knob.width // 2, 0, knob.width, knob.height)}.items():
        part = knob.crop(box)
        part = part.crop(part.getchannel("A").point(lambda v: 255 if v > 128 else 0).getbbox())
        part.resize((160, 160), Image.LANCZOS).save(f"{OUT}hemlig-{key}.webp", quality=88, method=6)
        print("hemlig knapp", key, os.path.getsize(f"{OUT}hemlig-{key}.webp") // 1024, "kB")

# Skrivbordet och telegrafnyckeln, till språk och teman. Originalets är gjorda
# med magick (se README) och görs inte om här.
if SRC != "images/" and have("bakgrund.jpeg"):
    desk = Image.open(SRC + "bakgrund.jpeg").convert("RGB")
    desk.resize((1080, round(1080 * desk.height / desk.width)), Image.LANCZOS).save(OUT + "bakgrund.jpeg", quality=82)
if SRC != "images/" and have("nyckel.png"):
    Image.open(SRC + "nyckel.png").convert("RGBA").resize((512, 512), Image.LANCZOS).save(OUT + "nyckel.png", optimize=True)
