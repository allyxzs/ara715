#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): sala de escuta de rádio."""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
FONTES = ["/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf",
          "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"]
MONO = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"


def fonte(tam, mono=False):
    for caminho in ([MONO] if mono else FONTES):
        if os.path.exists(caminho):
            return ImageFont.truetype(caminho, tam)
    return ImageFont.load_default()


GRUPOS = [("api timeout pagamentos", 5, (192, 57, 43)),
          ("worker connection refused", 2, (192, 57, 43)),
          ("api token expirado", 1, (192, 57, 43)),
          ("worker disco cheio", 1, (123, 36, 28)),
          ("fila emails acumulados", 1, (212, 160, 23))]


def cena(quadro=0):
    img = Image.new("RGB", (820, 460), (11, 23, 20))
    d = ImageDraw.Draw(img)
    d.rounded_rectangle([18, 18, 802, 442], 18, fill=(22, 43, 38), outline=(58, 42, 26), width=6)
    d.text((42, 36), "ARA 715 · Sala de Escuta — Logs Inteligentes", font=fonte(26), fill=(244, 233, 200))
    d.text((42, 72), "15 linhas · 10 grupos · taxa de erro 60% · pico 4 erros às 04:01",
           font=fonte(17), fill=(185, 201, 180))
    # dial com agulha animada
    cx, cy, r = 150, 225, 92
    d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=(244, 233, 200), outline=(201, 169, 78), width=7)
    for i in range(11):
        ang = math.radians(210 - i * 24)
        d.line([cx + 74 * math.cos(ang), cy - 74 * math.sin(ang),
                cx + 86 * math.cos(ang), cy - 86 * math.sin(ang)], fill=(36, 56, 47), width=3)
    ang = math.radians(150 - quadro * 9)
    d.line([cx, cy, cx + 76 * math.cos(ang), cy - 76 * math.sin(ang)], fill=(192, 57, 43), width=5)
    d.ellipse([cx - 8, cy - 8, cx + 8, cy + 8], fill=(36, 56, 47))
    d.text((cx - 26, cy + 34), "7150", font=fonte(20, mono=True), fill=(36, 56, 47))
    d.line([70, 130, 250, 96], fill=(201, 169, 78), width=4)
    d.ellipse([244, 88, 260, 104], fill=(192, 57, 43))
    # pilhas de fichas
    for i, (rotulo, total, cor) in enumerate(GRUPOS):
        x, y = 300, 118 + i * 62
        for k in range(min(total, 5)):
            d.rounded_rectangle([x + k * 4, y - k * 4, x + 430 + k * 4, y + 44 - k * 4], 5,
                                fill=(247, 239, 207), outline=(160, 140, 90))
        d.rounded_rectangle([x + 14, y + 9, x + 96, y + 35], 12, fill=cor)
        d.text((x + 26, y + 12), f"x{total}", font=fonte(17, mono=True), fill=(255, 255, 255))
        d.text((x + 112, y + 11), rotulo, font=fonte(17, mono=True), fill=(38, 51, 43))
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(6).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(i) for i in range(12)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("assets do ARA 715 gerados")


if __name__ == "__main__":
    main()
