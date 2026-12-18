package main

import "fmt"

// graficoSVG is deterministic: same bytes on every run.
func graficoSVG() string {
	series := []struct {
		label string
		value float64
	}{
		{"conventional", 120}, {"pressure", 42}, {"slow high", 270}, {"slow low", 540},
	}
	const width, labelW, barH, gap, top = 720, 190, 34, 14, 56
	height := top + len(series)*(barH+gap) + 18
	peak := 0.0
	for _, s := range series {
		if s.value > peak {
			peak = s.value
		}
	}
	out := fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"0 0 %d %d\">\n", width, height, width, height)
	out += fmt.Sprintf("<rect width=\"%d\" height=\"%d\" fill=\"#0a0e16\"/>\n", width, height)
	out += "<text x=\"24\" y=\"34\" font-family=\"sans-serif\" font-size=\"20\" font-weight=\"bold\" fill=\"#eaf0fa\">Beef stew: minutes by method</text>\n"
	for i, s := range series {
		y := top + i*(barH+gap)
		bw := float64(width-labelW-90) * s.value / peak
		out += fmt.Sprintf("<text x=\"24\" y=\"%d\" font-family=\"sans-serif\" font-size=\"15\" fill=\"#9fb0c7\">%s</text>\n", y+22, s.label)
		out += fmt.Sprintf("<rect x=\"%d\" y=\"%d\" width=\"%.1f\" height=\"%d\" rx=\"8\" fill=\"#4ade80\"/>\n", labelW, y, bw, barH)
		out += fmt.Sprintf("<text x=\"%.1f\" y=\"%d\" font-family=\"sans-serif\" font-size=\"15\" font-weight=\"bold\" fill=\"#eaf0fa\">%g</text>\n", float64(labelW)+bw+10, y+22, s.value)
	}
	return out + "</svg>\n"
}
