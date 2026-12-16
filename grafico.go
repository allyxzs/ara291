// grafico.go — SVG determinístico: minutos por dia × linha da meta.
package main

import (
	"fmt"
	"html"
	"strings"
)

func gerarGraficoDe(r Resultado) string {
	const largura, altura = 760, 420
	const x0, yBase, yTopo = 70, 350, 90
	maximo := r.MetaMinutos
	for _, dia := range r.Dias {
		if dia.Minutos > maximo {
			maximo = dia.Minutos
		}
	}
	escala := func(minutos int) float64 {
		return float64(yBase) - float64(minutos)/float64(maximo)*float64(yBase-yTopo)
	}
	larguraBarra := 560 / len(r.Dias)
	var barras strings.Builder
	for i, dia := range r.Dias {
		x := x0 + i*larguraBarra + 8
		y := escala(dia.Minutos)
		cor := "#4ade80"
		if dia.AcimaMeta {
			cor = "#facc15"
		}
		fmt.Fprintf(&barras,
			"<rect x=\"%d\" y=\"%.1f\" width=\"%d\" height=\"%.1f\" rx=\"10\" fill=\"%s\"/>\n",
			x, y, larguraBarra-16, float64(yBase)-y, cor)
		fmt.Fprintf(&barras,
			"<text x=\"%d\" y=\"%.1f\" fill=\"#d9f99d\" font-size=\"14\" font-weight=\"bold\" text-anchor=\"middle\">%s</text>\n",
			x+(larguraBarra-16)/2, y-8, formatarHoras(dia.Minutos))
		fmt.Fprintf(&barras,
			"<text x=\"%d\" y=\"%d\" fill=\"#86a98f\" font-size=\"14\" text-anchor=\"middle\">%s</text>\n",
			x+(larguraBarra-16)/2, yBase+24, html.EscapeString(dia.Rotulo))
	}
	yMeta := escala(r.MetaMinutos)
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" font-family="DejaVu Sans, sans-serif">
<rect width="%d" height="%d" rx="18" fill="#0a1f14"/>
<text x="24" y="40" fill="#4ade80" font-size="22" font-weight="bold">ARA 291 · tempo de tela por dia</text>
<text x="24" y="64" fill="#86a98f" font-size="14">%s · média %s/dia · meta %s/dia · equilíbrio %d/100</text>
%s<line x1="%d" y1="%.1f" x2="700" y2="%.1f" stroke="#d9f99d" stroke-width="2" stroke-dasharray="6 5"/>
<text x="700" y="%.1f" fill="#d9f99d" font-size="13" text-anchor="end">meta</text>
</svg>
`, largura, altura, largura, altura, largura, altura,
		html.EscapeString(r.Pessoa), formatarHoras(r.MediaMinutos),
		formatarHoras(r.MetaMinutos), r.Equilibrio,
		barras.String(), x0, yMeta, yMeta, yMeta-8)
}

func gerarGrafico() string {
	return gerarGraficoDe(executarDemo())
}
