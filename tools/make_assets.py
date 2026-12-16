#!/usr/bin/env python3
"""Gera print.png e demo.gif (PIL) refletindo a UI verde escuro calmo
do ARA 291: anel de equilíbrio, barras da semana e pausas."""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
FONTE = "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
FONTE_B = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"

BG = (10, 31, 20)
VERDE = (74, 222, 128)
VERDE_ESC = (21, 128, 61)
TRILHO = (18, 53, 36)
CREME = (231, 246, 236)
MUDO = (134, 169, 143)
AMARELO = (250, 204, 21)
CARTAO = (18, 46, 30)

DIAS = [("seg", 300), ("ter", 287), ("qua", 326), ("qui", 270),
        ("sex", 326), ("sáb", 328), ("dom", 260)]
META = 270
CATEGORIAS = [("social", 540, 25), ("vídeo", 527, 25),
              ("trabalho", 512, 24), ("mensagens", 358, 17)]


def fonte(tamanho, bold=False):
    return ImageFont.truetype(FONTE_B if bold else FONTE, tamanho)


def horas(minutos):
    return f"{minutos // 60}h{minutos % 60:02d}"


def desenhar(progresso=1.0, equilibrio=None):
    img = Image.new("RGB", (1200, 750), BG)
    d = ImageDraw.Draw(img, "RGBA")
    d.ellipse([-280, -340, 500, 300], fill=(20, 83, 45, 130))
    d.text((48, 36), "ARA 291", font=fonte(38, True), fill=VERDE)
    d.text((252, 36), "· Desintoxicação Digital", font=fonte(38, True), fill=CREME)
    d.text((48, 86), "Pausas, limites e uso consciente — 127.0.0.1:2910",
           font=fonte(20), fill=MUDO)
    d.rounded_rectangle([828, 38, 1152, 90], 26, fill=(255, 255, 255, 14),
                        outline=(74, 222, 128, 110), width=2)
    d.rounded_rectangle([838, 46, 938, 82], 18, fill=VERDE)
    d.text((858, 53), "Semana", font=fonte(18, True), fill=(5, 46, 22))
    d.text((962, 53), "Pausas", font=fonte(18), fill=CREME)
    d.text((1052, 53), "Analisar", font=fonte(18), fill=CREME)
    # cartão do anel
    d.rounded_rectangle([48, 132, 408, 706], 26, fill=CARTAO,
                        outline=(74, 222, 128, 80), width=2)
    cx, cy, r = 228, 320, 118
    d.ellipse([cx - r, cy - r, cx + r, cy + r], outline=TRILHO, width=26)
    valor = 72 if equilibrio is None else equilibrio
    d.arc([cx - r, cy - r, cx + r, cy + r], -90, -90 + 360 * valor / 100,
          fill=VERDE, width=26)
    d.text((cx, cy - 30), str(round(valor)), font=fonte(76, True), fill=VERDE,
           anchor="mm")
    d.text((cx, cy + 34), "EQUILÍBRIO", font=fonte(17, True), fill=MUDO,
           anchor="mm")
    d.text((cx, 496), "Semana da Nina (fictícia)", font=fonte(21, True),
           fill=CREME, anchor="mm")
    d.text((cx, 530), "média 4h59/dia · nível Intenso", font=fonte(17),
           fill=MUDO, anchor="mm")
    d.text((cx, 558), "meta 4h30/dia · 5 de 7 acima", font=fonte(17),
           fill=MUDO, anchor="mm")
    d.rounded_rectangle([92, 596, 364, 640], 22, fill=(74, 222, 128, 34),
                        outline=(74, 222, 128, 110), width=1)
    d.text((cx, 618), "120 notificações/dia", font=fonte(17), fill=CREME,
           anchor="mm")
    d.text((cx, 672), "respira. pausa também é progresso.",
           font=fonte(15), fill=MUDO, anchor="mm")
    # painel da semana
    d.rounded_rectangle([432, 132, 1152, 706], 26, fill=CARTAO,
                        outline=(74, 222, 128, 80), width=2)
    d.text((468, 158), "Tempo de tela por dia", font=fonte(25, True), fill=CREME)
    base, topo = 452, 216
    maximo = max(m for _, m in DIAS)
    y_meta = base - (META / maximo) * (base - topo)
    for i, (rotulo, minutos) in enumerate(DIAS):
        x = 486 + i * 92
        altura = (minutos / maximo) * (base - topo) * progresso
        cor = AMARELO if minutos > META else VERDE
        cor_esc = (161, 98, 7) if minutos > META else VERDE_ESC
        d.rounded_rectangle([x, base - altura, x + 62, base], 12, fill=cor)
        d.rounded_rectangle([x, base - altura / 2, x + 62, base], 12, fill=cor_esc)
        d.text((x + 31, base - altura - 14), horas(minutos), font=fonte(15, True),
               fill=(217, 249, 157), anchor="mm")
        d.text((x + 31, base + 22), rotulo, font=fonte(16), fill=MUDO, anchor="mm")
    for x in range(468, 1116, 18):
        d.line([(x, y_meta), (x + 10, y_meta)], fill=(217, 249, 157), width=2)
    d.text((1116, y_meta - 14), "meta", font=fonte(14), fill=(217, 249, 157),
           anchor="ra")
    d.line([(468, base), (1116, base)], fill=(74, 222, 128, 110), width=2)
    # categorias
    d.text((468, 500), "Por categoria", font=fonte(22, True), fill=CREME)
    y = 542
    for nome, minutos, percentual in CATEGORIAS:
        d.text((468, y), nome, font=fonte(17), fill=CREME)
        d.text((1116, y), f"{horas(minutos)} · {percentual}%",
               font=fonte(17, True), fill=VERDE, anchor="ra")
        d.rounded_rectangle([468, y + 26, 1116, y + 40], 7, fill=TRILHO)
        largura = int(648 * percentual / 100 * progresso)
        if largura > 14:
            d.rounded_rectangle([468, y + 26, 468 + largura, y + 40], 7,
                                fill=VERDE)
        y += 42
    return img


def main():
    assets = os.path.join(RAIZ, "assets")
    os.makedirs(assets, exist_ok=True)
    desenhar().save(os.path.join(assets, "print.png"))
    quadros = []
    for i in range(18):
        p = (i + 1) / 18
        suave = 1 - (1 - p) ** 3
        quadros.append(desenhar(suave, equilibrio=72 * suave).resize((800, 500)))
    quadros[0].save(os.path.join(assets, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=110, loop=0)
    print("assets gerados: print.png, demo.gif")


if __name__ == "__main__":
    main()
