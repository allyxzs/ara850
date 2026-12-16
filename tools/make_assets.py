
"""Print e GIF da mesa do editor (PIL): folhas de contato, lápis vermelho, lupa."""
import os
from PIL import Image, ImageDraw, ImageFont

AQUI = os.path.dirname(os.path.abspath(__file__))
ASSETS = os.path.join(AQUI, "..", "assets")
os.makedirs(ASSETS, exist_ok=True)

def fonte(n):
    for c in ("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf",
              "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"):
        if os.path.exists(c):
            return ImageFont.truetype(c, n)
    return ImageFont.load_default()

def quadro(d, x, y, w, h, rotulo, marcado=False, barrado=False):
    d.rectangle([x, y, x + w, y + h], fill=(28, 26, 23))
    d.rectangle([x + 6, y + 6, x + w - 6, y + h - 6], fill=(207, 224, 232))
    d.rectangle([x + 6, y + h * 0.55, x + w - 6, y + h - 6], fill=(168, 137, 92))
    d.ellipse([x + w - 44, y + 14, x + w - 18, y + 40], fill=(232, 178, 58))
    d.polygon([(x + 20, y + h - 8), (x + w * 0.45, y + h * 0.42), (x + w * 0.7, y + h - 8)], fill=(122, 102, 70))
    d.text((x + 10, y + h - 24), rotulo, fill=(255, 255, 255), font=fonte(15))
    if barrado:
        d.line([x + 14, y + 14, x + w - 14, y + h - 14], fill=(179, 57, 46), width=7)
        d.line([x + w - 14, y + 14, x + 14, y + h - 14], fill=(179, 57, 46), width=7)
    if marcado:
        d.ellipse([x + 16, y + 12, x + w - 16, y + h - 12], outline=(179, 57, 46), width=6)

def cena(lupa_x=None, lupa_y=None):
    img = Image.new("RGB", (1200, 760), (36, 31, 26))
    d = ImageDraw.Draw(img)
    d.text((44, 30), "ARA 850 - Fotojornalismo Assistido", fill=(239, 231, 216), font=fonte(34))
    d.text((44, 74), "folha de contato - lapis vermelho - lupa", fill=(201, 189, 166), font=fonte(20))
    d.rectangle([44, 120, 760, 700], fill=(244, 239, 228))
    d.text((64, 134), "FOLHA DE CONTATO - RIO VERDE - 10/12/2026", fill=(107, 98, 87), font=fonte(17))
    for i in range(9):
        x = 64 + (i % 3) * 228; y = 166 + (i // 3) * 168
        quadro(d, x, y, 212, 152, f"F0{i+1}", marcado=i in (0, 4), barrado=i in (1, 2))
    d.rectangle([800, 120, 1156, 700], fill=(46, 40, 34), outline=(74, 64, 54), width=2)
    linhas = ["Editar pauta", "", "F01  96 pts  ok", "F05  74 pts  ok", "F04  62 pts  legenda", "     sem onde/contexto",
              "F02  BARRADA", "     sem consentimento", "F03  BARRADA", "     manipulada", "",
              "Publicaveis: 3 de 5", "", "quem / o que / onde", "quando - sempre."]
    for i, t in enumerate(linhas):
        cor = (226, 87, 76) if "BARRADA" in t else (239, 231, 216)
        d.text((826, 146 + i * 34), t, fill=cor, font=fonte(21))
    if lupa_x is not None:
        r = 78
        d.ellipse([lupa_x - r, lupa_y - r, lupa_x + r, lupa_y + r], outline=(138, 109, 59), width=11)
        d.line([lupa_x + r * 0.7, lupa_y + r * 0.7, lupa_x + r + 56, lupa_y + r + 56], fill=(93, 70, 48), width=16)
    return img

cena(300, 300).save(os.path.join(ASSETS, "print.png"))
quadros = [cena(180 + i * 62, 250 + (i % 3) * 90) for i in range(10)]
quadros[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True, append_images=quadros[1:],
                duration=260, loop=0)
print("assets 850 ok")
