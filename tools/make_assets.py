#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif do ARA 529 (820x460).

Cena: a prancheta de academia da UI — placa de madeira, presilha de
metal, folha pautada com as séries da última sessão da demo (Marina,
11/12/2026) sendo riscadas a lápis, quadro a quadro no GIF.
Dados reais da demo: volume total 26.375 kg, agachamento sobe p/ 43,5 kg.
"""
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
W, H = 820, 460
FONTES = "/usr/share/fonts/truetype/dejavu/"


def fonte(nome, tamanho):
    return ImageFont.truetype(FONTES + nome, tamanho)


SERIES = [
    ("Agachamento livre", "12 x 42,5   12 x 42,5   12 x 42,5"),
    ("Supino reto", "10 x 32,5    9 x 32,5    8 x 32,5"),
    ("Remada curvada", "12 x 37,5   11 x 37,5   10 x 37,5"),
    ("Levantamento terra", "5 x 70,0    4 x 70,0    4 x 70,0"),
]


def cena(riscadas):
    """riscadas: linhas riscadas (0-4, fração = risco em andamento)."""
    img = Image.new("RGB", (W, H), (46, 59, 51))
    d = ImageDraw.Draw(img)
    # parede da academia com faixas
    for x in range(0, W, 82):
        d.line([(x, 0), (x, H)], fill=(40, 52, 45), width=2)
    # prancheta de madeira
    d.rounded_rectangle([150, 34, 670, 446], radius=18, fill=(138, 90, 46),
                        outline=(110, 69, 34), width=3)
    for i in range(9):
        y = 60 + i * 46
        d.line([(162, y), (658, y + 6)], fill=(150, 100, 54), width=2)
    # folha pautada
    d.rectangle([178, 74, 642, 426], fill=(247, 242, 223))
    for y in range(104, 426, 28):
        d.line([(178, y), (642, y)], fill=(185, 201, 214), width=1)
    d.line([(222, 74), (222, 426)], fill=(217, 138, 138), width=2)
    # presilha de metal
    d.rounded_rectangle([330, 14, 490, 66], radius=10, fill=(154, 166, 174),
                        outline=(109, 122, 131), width=2)
    d.arc([378, -6, 442, 40], start=180, end=360, fill=(109, 122, 131), width=7)
    d.text((410, 52), "ARA 529", font=fonte("DejaVuSans-Bold.ttf", 15),
           fill=(70, 82, 91), anchor="mm")
    # texto da folha
    d.text((238, 84), "Fitness Coach", font=fonte("DejaVuSerif-Bold.ttf", 30),
           fill=(51, 48, 42))
    d.text((238, 118), "Marina — sexta, 11/12 · risque a série feita",
           font=fonte("DejaVuSerif-Italic.ttf", 16), fill=(107, 100, 85))
    y = 156
    for i, (nome, series) in enumerate(SERIES):
        d.text((238, y), nome, font=fonte("DejaVuSerif-Bold.ttf", 19),
               fill=(44, 79, 57))
        d.text((238, y + 26), series, font=fonte("DejaVuSansMono.ttf", 17),
               fill=(51, 48, 42))
        if i < riscadas:
            # risco a lápis progressivo (fração na linha atual, p/ o GIF)
            fracao = min(1.0, riscadas - i)
            d.line([(234, y + 34), (234 + 326 * fracao, y + 34 - 8 * fracao)],
                   fill=(138, 51, 36), width=3)
            if fracao >= 1.0:
                d.line([(196, y + 30), (206, y + 42)], fill=(62, 107, 79), width=4)
                d.line([(206, y + 42), (220, y + 18)], fill=(62, 107, 79), width=4)
        y += 56
    # rodapé com números reais da demo
    d.text((238, 392), "2 semanas: 26.375 kg · agachamento \u2192 43,5 kg",
           font=fonte("DejaVuSerif-Italic.ttf", 15), fill=(138, 51, 36))
    # lápis encostado
    d.polygon([(688, 330), (706, 338), (664, 438), (646, 430)], fill=(232, 178, 58))
    d.polygon([(646, 430), (664, 438), (648, 452)], fill=(232, 207, 168))
    d.polygon([(700, 322), (718, 330), (706, 338), (688, 330)], fill=(217, 138, 138))
    return img


def main():
    assets = RAIZ / "assets"
    assets.mkdir(exist_ok=True)
    cena(4).save(assets / "print.png")
    quadros = [cena(4 * i / 11) for i in range(12)]
    quadros[0].save(assets / "demo.gif", save_all=True,
                    append_images=quadros[1:], duration=260, loop=0)
    print("print.png e demo.gif gerados em", assets)


if __name__ == "__main__":
    main()
