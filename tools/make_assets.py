#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif do ARA 836 (PIL, offline)."""
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
NOMES = ["casa", "sol", "coracao", "folha", "sino", "camera", "livro", "relogio"]


def fonte(tamanho, negrito=False):
    nome = "DejaVuSerif-Bold.ttf" if negrito else "DejaVuSerif.ttf"
    try:
        return ImageFont.truetype("/usr/share/fonts/truetype/dejavu/" + nome, tamanho)
    except OSError:
        return ImageFont.load_default()


def icone(d, nome, cx, cy, r=52):
    cor, w = (124, 63, 22), 7
    d.ellipse([cx - r - 14, cy - r - 14, cx + r + 14, cy + r + 14], outline=cor, width=5)
    if nome == "casa":
        d.line([(cx - 42, cy - 6), (cx, cy - 44), (cx + 42, cy - 6)], fill=cor, width=w)
        d.rectangle([cx - 32, cy - 12, cx + 32, cy + 40], outline=cor, width=w)
        d.rectangle([cx - 11, cy + 8, cx + 11, cy + 40], outline=cor, width=5)
    elif nome == "sol":
        d.ellipse([cx - 24, cy - 24, cx + 24, cy + 24], outline=cor, width=w)
        for dx, dy in [(0, -1), (0, 1), (-1, 0), (1, 0), (-1, -1), (1, 1), (1, -1), (-1, 1)]:
            d.line([(cx + dx * 34, cy + dy * 34), (cx + dx * 46, cy + dy * 46)], fill=cor, width=w)
    elif nome == "coracao":
        d.polygon([(cx, cy + 44), (cx - 44, cy - 4), (cx - 22, cy - 34), (cx, cy - 14),
                   (cx + 22, cy - 34), (cx + 44, cy - 4)], outline=cor, width=w)
    elif nome == "folha":
        d.pieslice([cx - 44, cy - 44, cx + 44, cy + 44], 90, 360, outline=cor, width=w)
        d.line([(cx - 36, cy + 38), (cx + 34, cy - 32)], fill=cor, width=5)
    elif nome == "sino":
        d.arc([cx - 34, cy - 46, cx + 34, cy + 30], 180, 360, fill=cor, width=w)
        d.line([(cx - 34, cy - 8), (cx - 42, cy + 30), (cx + 42, cy + 30), (cx + 34, cy - 8)], fill=cor, width=w)
        d.ellipse([cx - 10, cy + 34, cx + 10, cy + 50], outline=cor, width=5)
    elif nome == "camera":
        d.rectangle([cx - 46, cy - 24, cx + 46, cy + 38], outline=cor, width=w)
        d.ellipse([cx - 20, cy - 14, cx + 20, cy + 26], outline=cor, width=w)
        d.line([(cx - 16, cy - 24), (cx - 8, cy - 40), (cx + 16, cy - 40), (cx + 24, cy - 24)], fill=cor, width=5)
    elif nome == "livro":
        d.rectangle([cx - 38, cy - 44, cx + 38, cy + 44], outline=cor, width=w)
        d.line([(cx, cy - 44), (cx, cy + 44)], fill=cor, width=5)
    elif nome == "relogio":
        d.ellipse([cx - 42, cy - 42, cx + 42, cy + 42], outline=cor, width=w)
        d.line([(cx, cy - 26), (cx, cy), (cx + 20, cy + 12)], fill=cor, width=w)


def cena(visiveis=8):
    img = Image.new("RGB", (1200, 750), (36, 23, 8))
    d = ImageDraw.Draw(img)
    d.text((600, 52), "ÍCONES & PICTOGRAMAS", font=fonte(40, True), fill=(240, 223, 186), anchor="mm")
    d.text((600, 94), "bandeja de tipos do Kit da Padaria — mesmo traço, mesmo respiro",
           font=fonte(21), fill=(203, 178, 126), anchor="mm")
    d.rectangle([70, 125, 1130, 700], fill=(74, 52, 33), outline=(46, 32, 19), width=8)
    for i in range(16):
        col, lin = i % 4, i // 4
        x = 100 + col * 258
        y = 150 + lin * 138
        if i < visiveis:
            d.rectangle([x, y, x + 228, y + 118], fill=(246, 236, 212), outline=(46, 32, 19), width=4)
            icone(d, NOMES[i], x + 60, y + 59, 30)
            d.text((x + 166, y + 59), NOMES[i], font=fonte(24), fill=(74, 52, 33), anchor="mm")
        else:
            d.rectangle([x, y, x + 228, y + 118], fill=(61, 42, 22), outline=(46, 32, 19), width=4)
    return img


def main():
    assets = RAIZ / "assets"
    assets.mkdir(exist_ok=True)
    cena(8).save(assets / "print.png")
    quadros = [cena(n).resize((800, 500)) for n in (1, 2, 4, 6, 8, 8)]
    quadros[0].save(assets / "demo.gif", save_all=True, append_images=quadros[1:],
                    duration=550, loop=0)
    print("print.png e demo.gif gerados")


if __name__ == "__main__":
    main()
