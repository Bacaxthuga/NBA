// Package relatorio transforma um mesmo documento em PDF, Excel, PowerPoint e HTML.
package relatorio

import (
	"archive/zip"
	"bytes"
	"embed"
	"encoding/base64"
	"errors"
	"fmt"
	"html"
	"image"
	_ "image/png"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-pdf/fpdf"
	"github.com/xuri/excelize/v2"
)

//go:embed fontes/*.ttf
var fontes embed.FS

type Tabela struct {
	Colunas []string `json:"colunas"`
	Linhas  [][]any  `json:"linhas"`
}

type Secao struct {
	Titulo string  `json:"titulo"`
	Texto  string  `json:"texto"`
	Tabela *Tabela `json:"tabela"`
	Imagem string  `json:"imagem"` // PNG em data URL
}

type Meta struct {
	Fonte   string `json:"fonte"`
	Periodo string `json:"periodo"`
	Filtros string `json:"filtros"`
	Amostra string `json:"amostra"`
	Gerado  string `json:"gerado"`
	Versao  string `json:"versao"`
}

type Doc struct {
	Titulo string  `json:"titulo"`
	Sub    string  `json:"sub"`
	Marca  string  `json:"marca"` // nome do autor ou da organização
	Cor    string  `json:"cor"`
	Meta   Meta    `json:"meta"`
	Secoes []Secao `json:"secoes"`
}

var corRE = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func (d *Doc) Validar() error {
	if strings.TrimSpace(d.Titulo) == "" {
		return errors.New("dê um título ao relatório")
	}
	if !corRE.MatchString(d.Cor) {
		d.Cor = "#0b5351"
	}
	if len(d.Secoes) == 0 {
		return errors.New("o relatório está vazio")
	}
	for _, s := range d.Secoes {
		if s.Imagem != "" {
			if _, _, _, err := png(s.Imagem); err != nil {
				return fmt.Errorf("imagem inválida em %q", s.Titulo)
			}
		}
	}
	return nil
}

func (d *Doc) linhasMeta() [][2]string {
	return [][2]string{{"Fonte", d.Meta.Fonte}, {"Período", d.Meta.Periodo}, {"Filtros", d.Meta.Filtros}, {"Amostra", d.Meta.Amostra}, {"Gerado em", d.Meta.Gerado}, {"Quadra NBA", d.Meta.Versao}}
}

func png(s string) ([]byte, int, int, error) {
	_, b, ok := strings.Cut(s, "base64,")
	if !ok {
		return nil, 0, 0, errors.New("formato")
	}
	x, err := base64.StdEncoding.DecodeString(b)
	if err != nil {
		return nil, 0, 0, err
	}
	c, f, err := image.DecodeConfig(bytes.NewReader(x))
	if err == nil && f != "png" {
		err = errors.New("formato")
	}
	return x, c.Width, c.Height, err
}

// texto escreve o valor no padrão brasileiro. Colunas de ano ficam sem ponto.
func texto(v any, col string) string {
	switch x := v.(type) {
	case nil:
		return "–"
	case float64:
		casas := 1
		if x == float64(int64(x)) {
			casas = 0
		}
		s := strings.Replace(strconv.FormatFloat(math.Abs(x), 'f', casas, 64), ".", ",", 1)
		if !strings.Contains(col, "Ano") && !strings.Contains(col, "ano") {
			n := strings.IndexByte(s, ',')
			if n < 0 {
				n = len(s)
			}
			for n -= 3; n > 0; n -= 3 {
				s = s[:n] + "." + s[n:]
			}
		}
		if x < 0 {
			s = "−" + s
		}
		return s
	case string:
		return x
	}
	return fmt.Sprint(v)
}

func coluna(t *Tabela, c int) string {
	if c < len(t.Colunas) {
		return t.Colunas[c]
	}
	return ""
}

func rgb(c string) (int, int, int) {
	n, _ := strconv.ParseInt(c[1:], 16, 32)
	return int(n >> 16), int(n >> 8 & 255), int(n & 255)
}

func (d *Doc) HTML() []byte {
	var b bytes.Buffer
	e := html.EscapeString
	fmt.Fprintf(&b, `<!doctype html><html lang="pt-BR"><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>%s</title><style>
body{font:15px/1.5 "Segoe UI",system-ui,sans-serif;color:#14211f;background:#f4f7f5;margin:0}main{max-width:1080px;margin:auto;background:#fff;padding:32px 40px}
header{border-left:6px solid %s;padding-left:16px}h1{margin:0;font-size:28px}h2{font-size:18px;margin:32px 0 8px}p{white-space:pre-line}dl{display:grid;grid-template-columns:max-content 1fr;gap:2px 16px;font-size:13px;color:#4b5b57}dt{font-weight:600}dd{margin:0}
.t{overflow-x:auto}table{border-collapse:collapse;font-size:13px;width:100%%}th,td{padding:5px 8px;text-align:right;border-bottom:1px solid #dfe7e3;white-space:nowrap}th:first-child,td:first-child{text-align:left}th{background:%s;color:#fff;cursor:pointer;position:sticky;top:0}img{max-width:100%%}
@media print{body{background:#fff}main{padding:0}}</style><main><header><h1>%s</h1><p>%s</p></header><dl>`, e(d.Titulo), d.Cor, d.Cor, e(d.Titulo), e(d.Sub))
	if d.Marca != "" {
		fmt.Fprintf(&b, "<dt>Autoria</dt><dd>%s</dd>", e(d.Marca))
	}
	for _, m := range d.linhasMeta() {
		if m[1] != "" {
			fmt.Fprintf(&b, "<dt>%s</dt><dd>%s</dd>", e(m[0]), e(m[1]))
		}
	}
	b.WriteString("</dl>")
	for _, s := range d.Secoes {
		fmt.Fprintf(&b, "<section><h2>%s</h2>", e(s.Titulo))
		if s.Texto != "" {
			fmt.Fprintf(&b, "<p>%s</p>", e(s.Texto))
		}
		if s.Imagem != "" {
			fmt.Fprintf(&b, `<img alt="%s" src="%s">`, e(s.Titulo), e(s.Imagem))
		}
		if s.Tabela != nil {
			b.WriteString(`<div class="t"><table><thead><tr>`)
			for _, c := range s.Tabela.Colunas {
				fmt.Fprintf(&b, "<th>%s</th>", e(c))
			}
			b.WriteString("</tr></thead><tbody>")
			for _, l := range s.Tabela.Linhas {
				b.WriteString("<tr>")
				for c, v := range l {
					o := ""
					if x, ok := v.(float64); ok {
						o = fmt.Sprintf(` data-v="%g"`, x)
					}
					fmt.Fprintf(&b, "<td%s>%s</td>", o, e(texto(v, coluna(s.Tabela, c))))
				}
				b.WriteString("</tr>")
			}
			b.WriteString("</tbody></table></div>")
		}
		b.WriteString("</section>")
	}
	b.WriteString(`</main><script>document.querySelectorAll("th").forEach(h=>h.onclick=()=>{const t=h.closest("table").tBodies[0],i=h.cellIndex,s=h.dataset.s=h.dataset.s=="d"?"a":"d",v=r=>{const c=r.cells[i];return c.dataset.v!==undefined?+c.dataset.v:c.textContent};[...t.rows].sort((a,b)=>{const x=v(a),y=v(b);return(x<y?-1:x>y?1:0)*(s=="d"?-1:1)}).forEach(r=>t.append(r))})</script></html>`)
	return b.Bytes()
}

func (d *Doc) XLSX() ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()
	cab, _ := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Color: "FFFFFF"}, Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{d.Cor[1:]}}})
	tit, _ := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Size: 16}})
	neg, _ := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	const s0 = "Sobre"
	f.SetSheetName("Sheet1", s0)
	f.SetCellValue(s0, "A1", d.Titulo)
	f.SetCellStyle(s0, "A1", "A1", tit)
	f.SetCellValue(s0, "A2", d.Sub)
	n := 4
	for _, m := range append([][2]string{{"Autoria", d.Marca}}, d.linhasMeta()...) {
		f.SetCellValue(s0, fmt.Sprintf("A%d", n), m[0])
		f.SetCellStyle(s0, fmt.Sprintf("A%d", n), fmt.Sprintf("A%d", n), neg)
		f.SetCellValue(s0, fmt.Sprintf("B%d", n), m[1])
		n++
	}
	f.SetColWidth(s0, "A", "A", 16)
	f.SetColWidth(s0, "B", "B", 90)
	uso := map[string]bool{strings.ToLower(s0): true}
	for i, s := range d.Secoes {
		nome := strings.Map(func(r rune) rune {
			if strings.ContainsRune(`:\/?*[]'`, r) {
				return ' '
			}
			return r
		}, s.Titulo)
		if r := []rune(nome); len(r) > 27 {
			nome = string(r[:27])
		}
		nome = strings.TrimSpace(nome)
		if nome == "" || uso[strings.ToLower(nome)] {
			nome = fmt.Sprintf("%s %d", nome, i+1)
		}
		uso[strings.ToLower(nome)] = true
		if _, err := f.NewSheet(nome); err != nil {
			return nil, err
		}
		l := 1
		if s.Texto != "" {
			f.SetCellValue(nome, "A1", s.Texto)
			l = 3
		}
		if s.Tabela != nil {
			for c, t := range s.Tabela.Colunas {
				a, _ := excelize.CoordinatesToCellName(c+1, l)
				f.SetCellValue(nome, a, t)
				f.SetCellStyle(nome, a, a, cab)
			}
			for r, li := range s.Tabela.Linhas {
				for c, v := range li {
					a, _ := excelize.CoordinatesToCellName(c+1, l+1+r)
					if v != nil {
						f.SetCellValue(nome, a, v)
					}
				}
			}
			if len(s.Tabela.Linhas) > 0 {
				ult, _ := excelize.CoordinatesToCellName(len(s.Tabela.Colunas), l+len(s.Tabela.Linhas))
				f.AutoFilter(nome, fmt.Sprintf("A%d:%s", l, ult), nil)
			}
			f.SetPanes(nome, &excelize.Panes{Freeze: true, XSplit: 1, YSplit: l, TopLeftCell: fmt.Sprintf("B%d", l+1), ActivePane: "bottomRight"})
			f.SetColWidth(nome, "A", "A", 26)
			l += len(s.Tabela.Linhas) + 3
		}
		if s.Imagem != "" {
			b, w, _, err := png(s.Imagem)
			if err != nil {
				return nil, err
			}
			k := min(1, 900/float64(w))
			if err := f.AddPictureFromBytes(nome, fmt.Sprintf("A%d", l), &excelize.Picture{Extension: ".png", File: b, Format: &excelize.GraphicOptions{ScaleX: k, ScaleY: k}}); err != nil {
				return nil, err
			}
		}
	}
	var b bytes.Buffer
	err := f.Write(&b)
	return b.Bytes(), err
}

func (d *Doc) PDF() ([]byte, error) {
	p := fpdf.New("L", "mm", "A4", "")
	for _, x := range [][2]string{{"", "DejaVuSans.ttf"}, {"B", "DejaVuSans-Bold.ttf"}} {
		b, _ := fontes.ReadFile("fontes/" + x[1])
		p.AddUTF8FontFromBytes("d", x[0], b)
	}
	r, g, bl := rgb(d.Cor)
	p.SetMargins(14, 14, 14)
	p.SetAutoPageBreak(true, 14)
	p.SetFooterFunc(func() {
		p.SetY(-10)
		p.SetFont("d", "", 7)
		p.SetTextColor(90, 105, 100)
		p.CellFormat(0, 5, fmt.Sprintf("%s · %s · %d", d.Meta.Fonte, d.Meta.Gerado, p.PageNo()), "", 0, "R", false, 0, "")
	})
	p.AddPage()
	p.SetFillColor(r, g, bl)
	p.Rect(14, 14, 2, 16, "F")
	p.SetX(20)
	p.SetFont("d", "B", 18)
	p.CellFormat(0, 9, d.Titulo, "", 1, "L", false, 0, "")
	p.SetX(20)
	p.SetFont("d", "", 10)
	p.CellFormat(0, 7, d.Sub, "", 1, "L", false, 0, "")
	p.Ln(3)
	for _, m := range append([][2]string{{"Autoria", d.Marca}}, d.linhasMeta()...) {
		if m[1] != "" {
			p.SetFont("d", "B", 8)
			p.CellFormat(24, 4.6, m[0], "", 0, "L", false, 0, "")
			p.SetFont("d", "", 8)
			p.MultiCell(0, 4.6, m[1], "", "L", false)
		}
	}
	const larg = 269.
	for i, s := range d.Secoes {
		alt := 25. // título e as primeiras linhas ficam juntos
		if s.Imagem != "" {
			if _, w, h, err := png(s.Imagem); err == nil {
				alt = 17 + min(larg*float64(h)/float64(w), 142) + 5*float64(len(s.Texto)/170+strings.Count(s.Texto, "\n"))
			}
		}
		if p.GetY() > 30 && p.GetY()+alt > 194 {
			p.AddPage()
		}
		p.Ln(4)
		p.SetFont("d", "B", 12)
		p.SetTextColor(20, 33, 31)
		p.CellFormat(0, 8, s.Titulo, "", 1, "L", false, 0, "")
		if s.Texto != "" {
			p.SetFont("d", "", 9)
			p.MultiCell(0, 5, s.Texto, "", "L", false)
			p.Ln(1)
		}
		if s.Imagem != "" {
			b, w, h, err := png(s.Imagem)
			if err != nil {
				return nil, err
			}
			n := fmt.Sprint("i", i)
			p.RegisterImageOptionsReader(n, fpdf.ImageOptions{ImageType: "PNG"}, bytes.NewReader(b))
			iw := min(larg, 142*float64(w)/float64(h))
			ih := iw * float64(h) / float64(w)
			if p.GetY()+ih > 194 {
				p.AddPage()
			}
			p.ImageOptions(n, 14, p.GetY(), iw, ih, true, fpdf.ImageOptions{ImageType: "PNG"}, 0, "")
			p.Ln(3)
		}
		if t := s.Tabela; t != nil && len(t.Colunas) > 0 {
			// largura pelo conteúdo; se faltar espaço, reduz a letra
			fs := 8.
			var ws []float64
			for ; fs >= 4.5; fs -= .5 {
				p.SetFont("d", "", fs)
				ws = make([]float64, len(t.Colunas))
				tot := 0.
				for c := range t.Colunas {
					ws[c] = p.GetStringWidth(t.Colunas[c])*1.12 + 3
					for _, l := range t.Linhas {
						if c < len(l) {
							ws[c] = max(ws[c], p.GetStringWidth(texto(l[c], t.Colunas[c]))+3)
						}
					}
					tot += ws[c]
				}
				if tot <= larg || fs == 4.5 {
					if tot > larg {
						for c := range ws {
							ws[c] *= larg / tot
						}
					}
					break
				}
			}
			al := fs * .62
			cab := func() {
				p.SetFont("d", "B", fs)
				p.SetFillColor(r, g, bl)
				p.SetTextColor(255, 255, 255)
				for c, x := range t.Colunas {
					a := "R"
					if c == 0 {
						a = "L"
					}
					p.CellFormat(ws[c], al+1, x, "", 0, a, true, 0, "")
				}
				p.Ln(-1)
				p.SetFont("d", "", fs)
				p.SetTextColor(20, 33, 31)
			}
			cab()
			for k, l := range t.Linhas {
				// as três últimas linhas ficam juntas
				if resta := len(t.Linhas) - k; p.GetY()+al > 194 || k > 0 && resta == 3 && p.GetY()+3*al > 194 {
					p.AddPage()
					cab()
				}
				p.SetFillColor(240, 245, 242)
				for c := range t.Colunas {
					a, v := "R", ""
					if c == 0 {
						a = "L"
					}
					if c < len(l) {
						v = texto(l[c], coluna(t, c))
					}
					p.CellFormat(ws[c], al, v, "", 0, a, k%2 == 1, 0, "")
				}
				p.Ln(-1)
			}
		}
	}
	var b bytes.Buffer
	err := p.Output(&b)
	return b.Bytes(), err
}

// PPTX escreve o pacote Open XML mínimo: capa, um slide por seção e tabelas divididas.
func (d *Doc) PPTX() ([]byte, error) {
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	put := func(n string, b []byte) { w, _ := z.Create(n); w.Write(b) }
	x := func(s string) string {
		var b bytes.Buffer
		for _, r := range s {
			switch {
			case r == '&':
				b.WriteString("&amp;")
			case r == '<':
				b.WriteString("&lt;")
			case r == '>':
				b.WriteString("&gt;")
			case r == '"':
				b.WriteString("&quot;")
			case r >= 32 || r == '\t':
				b.WriteRune(r)
			}
		}
		return b.String()
	}
	const ns = `xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main"`
	const h = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`
	const emu = 12700
	id := 1
	cx := func(txt string, l, t, w, hh, tam int, cor string, neg bool) string {
		id++
		b := ""
		if neg {
			b = ` b="1"`
		}
		ps := ""
		for _, s := range strings.Split(txt, "\n") {
			ps += fmt.Sprintf(`<a:p><a:r><a:rPr lang="pt-BR" sz="%d"%s><a:solidFill><a:srgbClr val="%s"/></a:solidFill></a:rPr><a:t>%s</a:t></a:r></a:p>`, tam*100, b, cor, x(s))
		}
		return fmt.Sprintf(`<p:sp><p:nvSpPr><p:cNvPr id="%d" name="Texto %d"/><p:cNvSpPr txBox="1"/><p:nvPr/></p:nvSpPr><p:spPr><a:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom><a:noFill/></p:spPr><p:txBody><a:bodyPr wrap="square"><a:normAutofit/></a:bodyPr><a:lstStyle/>%s</p:txBody></p:sp>`, id, id, l*emu, t*emu, w*emu, hh*emu, ps)
	}
	barra := func() string {
		id++
		return fmt.Sprintf(`<p:sp><p:nvSpPr><p:cNvPr id="%d" name="Faixa"/><p:cNvSpPr/><p:nvPr/></p:nvSpPr><p:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="%d" cy="%d"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom><a:solidFill><a:srgbClr val="%s"/></a:solidFill><a:ln><a:noFill/></a:ln></p:spPr><p:txBody><a:bodyPr/><a:lstStyle/><a:p><a:endParaRPr lang="pt-BR"/></a:p></p:txBody></p:sp>`, id, 10*emu, 540*emu, d.Cor[1:])
	}
	type sl struct {
		corpo string
		img   []byte
	}
	var ss []sl
	mt := ""
	if d.Marca != "" {
		mt = "Autoria: " + d.Marca + "\n"
	}
	for _, m := range d.linhasMeta() {
		if m[1] != "" {
			mt += m[0] + ": " + m[1] + "\n"
		}
	}
	ss = append(ss, sl{corpo: barra() + cx(d.Titulo, 50, 120, 860, 70, 34, "14211F", true) + cx(d.Sub, 50, 195, 860, 40, 16, "4B5B57", false) + cx(strings.TrimSpace(mt), 50, 330, 860, 160, 11, "4B5B57", false)})
	rod := func() string {
		return cx(d.Meta.Fonte+" · "+d.Meta.Periodo+" · "+d.Meta.Gerado, 30, 512, 900, 22, 8, "4B5B57", false)
	}
	for _, s := range d.Secoes {
		if s.Texto != "" || s.Imagem != "" {
			c := barra() + cx(s.Titulo, 30, 16, 900, 40, 22, "14211F", true)
			y := 62
			if s.Texto != "" {
				hh := 420
				if s.Imagem != "" {
					hh = 50
				}
				c += cx(s.Texto, 30, y, 900, hh, 12, "14211F", false)
				y += 54
			}
			v := sl{}
			if s.Imagem != "" {
				b, w, hh, err := png(s.Imagem)
				if err != nil {
					return nil, err
				}
				k := min(900/float64(w), float64(505-y)/float64(hh))
				iw, ih := int(float64(w)*k), int(float64(hh)*k)
				id++
				c += fmt.Sprintf(`<p:pic><p:nvPicPr><p:cNvPr id="%d" name="Imagem" descr="%s"/><p:cNvPicPr/><p:nvPr/></p:nvPicPr><p:blipFill><a:blip r:embed="rId2"/><a:stretch><a:fillRect/></a:stretch></p:blipFill><p:spPr><a:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></p:spPr></p:pic>`, id, x(s.Titulo), (30+(900-iw)/2)*emu, y*emu, iw*emu, ih*emu)
				v.img = b
			}
			v.corpo = c + rod()
			ss = append(ss, v)
		}
		if t := s.Tabela; t != nil {
			cols := t.Colunas[:min(12, len(t.Colunas))]
			for ini := 0; ini < min(len(t.Linhas), 60); ini += 15 {
				id++
				w0, wn := 190, 900
				if len(cols) > 1 {
					wn = (900 - w0) / (len(cols) - 1)
				} else {
					w0 = 900
				}
				g := fmt.Sprintf(`<a:gridCol w="%d"/>`, w0*emu)
				for range cols[1:] {
					g += fmt.Sprintf(`<a:gridCol w="%d"/>`, wn*emu)
				}
				cel := func(s string, c int, cab bool) string {
					al, cor, fill, b := "r", "14211F", "<a:noFill/>", ""
					if c == 0 {
						al = "l"
					}
					if cab {
						cor, fill, b = "FFFFFF", `<a:solidFill><a:srgbClr val="`+d.Cor[1:]+`"/></a:solidFill>`, ` b="1"`
					}
					return fmt.Sprintf(`<a:tc><a:txBody><a:bodyPr/><a:lstStyle/><a:p><a:pPr algn="%s"/><a:r><a:rPr lang="pt-BR" sz="1000"%s><a:solidFill><a:srgbClr val="%s"/></a:solidFill></a:rPr><a:t>%s</a:t></a:r></a:p></a:txBody><a:tcPr marL="50000" marR="50000" marT="25000" marB="25000">%s</a:tcPr></a:tc>`, al, b, cor, x(s), fill)
				}
				rows := fmt.Sprintf(`<a:tr h="%d">`, 27*emu)
				for c, v := range cols {
					rows += cel(v, c, true)
				}
				rows += "</a:tr>"
				for _, l := range t.Linhas[ini:min(ini+15, len(t.Linhas))] {
					rows += fmt.Sprintf(`<a:tr h="%d">`, 27*emu)
					for c := range cols {
						v := ""
						if c < len(l) {
							v = texto(l[c], coluna(t, c))
						}
						rows += cel(v, c, false)
					}
					rows += "</a:tr>"
				}
				tt := s.Titulo
				if ini > 0 {
					tt += " (continuação)"
				}
				ss = append(ss, sl{corpo: barra() + cx(tt, 30, 16, 900, 40, 22, "14211F", true) + fmt.Sprintf(`<p:graphicFrame><p:nvGraphicFramePr><p:cNvPr id="%d" name="Tabela"/><p:cNvGraphicFramePr/><p:nvPr/></p:nvGraphicFramePr><p:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></p:xfrm><a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/table"><a:tbl><a:tblPr firstRow="1"/><a:tblGrid>%s</a:tblGrid>%s</a:tbl></a:graphicData></a:graphic></p:graphicFrame>`, id, 30*emu, 64*emu, 900*emu, 432*emu, g, rows) + rod()})
			}
		}
	}
	const vazio = `<p:cSld><p:spTree><p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr><p:grpSpPr/>`
	ct := h + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Default Extension="png" ContentType="image/png"/><Override PartName="/ppt/presentation.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.presentation.main+xml"/><Override PartName="/ppt/slideMasters/slideMaster1.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.slideMaster+xml"/><Override PartName="/ppt/slideLayouts/slideLayout1.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.slideLayout+xml"/><Override PartName="/ppt/theme/theme1.xml" ContentType="application/vnd.openxmlformats-officedocument.theme+xml"/>`
	lst, prel := "", ""
	const rt = `http://schemas.openxmlformats.org/officeDocument/2006/relationships/`
	const rh = h + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`
	for i, s := range ss {
		n := i + 1
		ct += fmt.Sprintf(`<Override PartName="/ppt/slides/slide%d.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.slide+xml"/>`, n)
		lst += fmt.Sprintf(`<p:sldId id="%d" r:id="rId%d"/>`, 255+n, n+1)
		prel += fmt.Sprintf(`<Relationship Id="rId%d" Type="%sslide" Target="slides/slide%d.xml"/>`, n+1, rt, n)
		put(fmt.Sprintf("ppt/slides/slide%d.xml", n), []byte(h+`<p:sld `+ns+`>`+vazio+s.corpo+`</p:spTree></p:cSld><p:clrMapOvr><a:masterClrMapping/></p:clrMapOvr></p:sld>`))
		rl := rh + `<Relationship Id="rId1" Type="` + rt + `slideLayout" Target="../slideLayouts/slideLayout1.xml"/>`
		if s.img != nil {
			rl += fmt.Sprintf(`<Relationship Id="rId2" Type="%simage" Target="../media/i%d.png"/>`, rt, n)
			put(fmt.Sprintf("ppt/media/i%d.png", n), s.img)
		}
		put(fmt.Sprintf("ppt/slides/_rels/slide%d.xml.rels", n), []byte(rl+`</Relationships>`))
	}
	put("[Content_Types].xml", []byte(ct+`</Types>`))
	put("_rels/.rels", []byte(rh+`<Relationship Id="rId1" Type="`+rt+`officeDocument" Target="ppt/presentation.xml"/></Relationships>`))
	put("ppt/presentation.xml", []byte(h+`<p:presentation `+ns+`><p:sldMasterIdLst><p:sldMasterId id="2147483648" r:id="rId1"/></p:sldMasterIdLst><p:sldIdLst>`+lst+fmt.Sprintf(`</p:sldIdLst><p:sldSz cx="%d" cy="%d"/><p:notesSz cx="6858000" cy="9144000"/></p:presentation>`, 960*emu, 540*emu)))
	put("ppt/_rels/presentation.xml.rels", []byte(rh+`<Relationship Id="rId1" Type="`+rt+`slideMaster" Target="slideMasters/slideMaster1.xml"/>`+prel+`</Relationships>`))
	put("ppt/slideMasters/slideMaster1.xml", []byte(h+`<p:sldMaster `+ns+`>`+vazio+`</p:spTree></p:cSld><p:clrMap bg1="lt1" tx1="dk1" bg2="lt2" tx2="dk2" accent1="accent1" accent2="accent2" accent3="accent3" accent4="accent4" accent5="accent5" accent6="accent6" hlink="hlink" folHlink="folHlink"/><p:sldLayoutIdLst><p:sldLayoutId id="2147483649" r:id="rId1"/></p:sldLayoutIdLst></p:sldMaster>`))
	put("ppt/slideMasters/_rels/slideMaster1.xml.rels", []byte(rh+`<Relationship Id="rId1" Type="`+rt+`slideLayout" Target="../slideLayouts/slideLayout1.xml"/><Relationship Id="rId2" Type="`+rt+`theme" Target="../theme/theme1.xml"/></Relationships>`))
	put("ppt/slideLayouts/slideLayout1.xml", []byte(h+`<p:sldLayout `+ns+` type="blank">`+vazio+`</p:spTree></p:cSld><p:clrMapOvr><a:masterClrMapping/></p:clrMapOvr></p:sldLayout>`))
	put("ppt/slideLayouts/_rels/slideLayout1.xml.rels", []byte(rh+`<Relationship Id="rId1" Type="`+rt+`slideMaster" Target="../slideMasters/slideMaster1.xml"/></Relationships>`))
	cr := ""
	for _, c := range [][2]string{{"dk2", "14211F"}, {"lt2", "F4F7F5"}, {"accent1", d.Cor[1:]}, {"accent2", "F47230"}, {"accent3", "00B894"}, {"accent4", "F2A600"}, {"accent5", "6A4CE2"}, {"accent6", "EC4647"}, {"hlink", d.Cor[1:]}, {"folHlink", "4B5B57"}} {
		cr += fmt.Sprintf(`<a:%s><a:srgbClr val="%s"/></a:%s>`, c[0], c[1], c[0])
	}
	fill := strings.Repeat(`<a:solidFill><a:schemeClr val="phClr"/></a:solidFill>`, 3)
	ln := strings.Repeat(`<a:ln w="9525"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln>`, 3)
	ef := strings.Repeat(`<a:effectStyle><a:effectLst/></a:effectStyle>`, 3)
	put("ppt/theme/theme1.xml", []byte(h+`<a:theme xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" name="Quadra"><a:themeElements><a:clrScheme name="Quadra"><a:dk1><a:srgbClr val="14211F"/></a:dk1><a:lt1><a:srgbClr val="FFFFFF"/></a:lt1>`+cr+`</a:clrScheme><a:fontScheme name="Quadra"><a:majorFont><a:latin typeface="Segoe UI"/><a:ea typeface=""/><a:cs typeface=""/></a:majorFont><a:minorFont><a:latin typeface="Segoe UI"/><a:ea typeface=""/><a:cs typeface=""/></a:minorFont></a:fontScheme><a:fmtScheme name="Quadra"><a:fillStyleLst>`+fill+`</a:fillStyleLst><a:lnStyleLst>`+ln+`</a:lnStyleLst><a:effectStyleLst>`+ef+`</a:effectStyleLst><a:bgFillStyleLst>`+fill+`</a:bgFillStyleLst></a:fmtScheme></a:themeElements></a:theme>`))
	err := z.Close()
	return out.Bytes(), err
}
