package main

import "fmt"

func GraficoSVG() string {
	r := Demo()
	h := 70 + 44*len(r.Items)
	s := fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"880\" height=\"%d\" viewBox=\"0 0 880 %d\">\n<rect width=\"880\" height=\"%d\" fill=\"#140714\"/>\n<text x=\"36\" y=\"42\" font-family=\"sans-serif\" font-size=\"24\" font-weight=\"bold\" fill=\"#fff0f8\">ARA 1388 — Historic Cities Explorer</text>\n", h, h, h)
	for i, it := range r.Items {
		y := 66 + i*44
		w := it.Score
		if w < 4 {
			w = 4
		}
		if w > 100 {
			w = 100
		}
		s += fmt.Sprintf("<text x=\"36\" y=\"%d\" font-family=\"sans-serif\" font-size=\"15\" fill=\"#d8b4cc\">%s</text>\n", y+18, it.Name)
		s += fmt.Sprintf("<rect x=\"330\" y=\"%d\" width=\"440\" height=\"20\" rx=\"10\" fill=\"#ffffff22\"/>\n", y)
		s += fmt.Sprintf("<rect x=\"330\" y=\"%d\" width=\"%.1f\" height=\"20\" rx=\"10\" fill=\"#ff2ea6\"/>\n", y, w*4.4)
		s += fmt.Sprintf("<text x=\"782\" y=\"%d\" font-family=\"sans-serif\" font-size=\"15\" fill=\"#fff0f8\">%.1f</text>\n", y+17, it.Score)
	}
	return s + "</svg>\n"
}
