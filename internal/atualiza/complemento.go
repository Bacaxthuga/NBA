package atualiza

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"quadranba/internal/base"
)

// Complemento é o arquivo de tabelas novas que acompanha um pacote de
// atualização. O atualizador não mexe em Dados; quem encaixa as tabelas é a
// versão nova, na primeira abertura.
const Complemento = "Complemento/dados.zip"

const correcoes = "posses.correcoes.parquet"

var tabelaRE = regexp.MustCompile(`^(\d{4})/([a-z.]+)$`)

// correcao troca o quinteto e a fonte de uma posse, pela posição na tabela.
type correcao struct {
	I    int32  `parquet:"i"`
	Font string `parquet:"font,dict"`
	O1   int64  `parquet:"o1"`
	O2   int64  `parquet:"o2"`
	O3   int64  `parquet:"o3"`
	O4   int64  `parquet:"o4"`
	O5   int64  `parquet:"o5"`
	D1   int64  `parquet:"d1"`
	D2   int64  `parquet:"d2"`
	D3   int64  `parquet:"d3"`
	D4   int64  `parquet:"d4"`
	D5   int64  `parquet:"d5"`
}

func (c correcao) aplicar(p *base.Posse) {
	p.Font = c.Font
	p.O1, p.O2, p.O3, p.O4, p.O5 = c.O1, c.O2, c.O3, c.O4, c.O5
	p.D1, p.D2, p.D3, p.D4, p.D5 = c.D1, c.D2, c.D3, c.D4, c.D5
}

// fonteAntiga é a marca que a versão 10.0.0 dava às formações estimadas.
const fonteAntiga = "quarter_box"

func soma(c string) string {
	b, err := os.ReadFile(c)
	if err != nil {
		return ""
	}
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// GerarComplemento compara duas bases e guarda só o que mudou nas posses, as
// tabelas pedidas e os manifestos.
func GerarComplemento(antes, depois, saida string, tabelas []string) error {
	es, err := os.ReadDir(depois)
	if err != nil {
		return err
	}
	os.MkdirAll(filepath.Dir(saida), 0o755)
	f, err := os.Create(saida)
	if err != nil {
		return err
	}
	defer f.Close()
	z := zip.NewWriter(f)
	tmp, err := os.MkdirTemp("", "quadra-comp")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	por := func(nome, c string) error {
		b, err := os.ReadFile(c)
		if err != nil {
			return err
		}
		w, err := z.Create(nome)
		if err == nil {
			_, err = w.Write(b)
		}
		return err
	}
	ref := map[string]string{}
	for _, e := range es {
		ano := e.Name()
		if len(ano) != 4 || !e.IsDir() {
			continue
		}
		va, vd := filepath.Join(antes, ano, "posses.parquet"), filepath.Join(depois, ano, "posses.parquet")
		a, err := base.Ler[base.Posse](va)
		if err != nil {
			return err
		}
		d, err := base.Ler[base.Posse](vd)
		if err != nil {
			return err
		}
		if len(a) != len(d) {
			return fmt.Errorf("%s: as posses mudaram de quantidade", ano)
		}
		cs := []correcao{}
		for i := range a {
			x := a[i]
			if x.Font == fonteAntiga {
				x.Font = base.FontConferida
			}
			if x != d[i] {
				q := d[i]
				c := correcao{int32(i), q.Font, q.O1, q.O2, q.O3, q.O4, q.O5, q.D1, q.D2, q.D3, q.D4, q.D5}
				if c.aplicar(&x); x != q {
					return fmt.Errorf("%s: a posse %d mudou além do quinteto", ano, i)
				}
				cs = append(cs, c)
			}
		}
		t := filepath.Join(tmp, "c.parquet")
		if err := base.Gravar(t, cs); err != nil {
			return err
		}
		if err := por(ano+"/"+correcoes, t); err != nil {
			return err
		}
		for _, n := range append([]string{"manifesto.json"}, tabelas...) {
			if err := por(ano+"/"+n, filepath.Join(depois, ano, n)); err != nil {
				return err
			}
		}
		ref[ano] = soma(va)
	}
	w, err := z.Create("referencia.json")
	if err != nil {
		return err
	}
	if err := json.NewEncoder(w).Encode(ref); err != nil {
		return err
	}
	return z.Close()
}

// Completar encaixa o complemento nas temporadas que ainda estão como na versão
// anterior e apaga o arquivo. As que o aplicativo já renovou ficam como estão.
// Se algo falhar, o complemento continua lá para a próxima abertura.
func Completar(raiz, dados string, pronta func(ano int)) (int, error) {
	cam := filepath.Join(raiz, filepath.FromSlash(Complemento))
	if _, err := os.Stat(cam); os.IsNotExist(err) {
		return 0, nil
	}
	n, err := completar(cam, dados, pronta)
	if err != nil {
		return n, fmt.Errorf("complemento de dados: %w", err)
	}
	os.Remove(cam)
	os.Remove(filepath.Dir(cam))
	return n, nil
}

func completar(cam, dados string, pronta func(int)) (int, error) {
	z, err := zip.OpenReader(cam)
	if err != nil {
		return 0, err
	}
	defer z.Close()
	anos := map[string][]*zip.File{}
	ref := map[string]string{}
	for _, f := range z.File {
		if f.Name == "referencia.json" {
			r, err := f.Open()
			if err == nil {
				err = json.NewDecoder(r).Decode(&ref)
				r.Close()
			}
			if err != nil {
				return 0, err
			}
			continue
		}
		p := tabelaRE.FindStringSubmatch(f.Name)
		if p == nil || p[2] != "manifesto.json" && !strings.HasSuffix(p[2], ".parquet") {
			return 0, fmt.Errorf("nome inesperado: %s", f.Name)
		}
		anos[p[1]] = append(anos[p[1]], f)
	}
	n := 0
	ordem := slices.Sorted(maps.Keys(anos))
	slices.Reverse(ordem) // a temporada atual primeiro
	for _, ano := range ordem {
		fs := anos[ano]
		d := filepath.Join(dados, ano)
		pos := filepath.Join(d, "posses.parquet")
		if s := soma(pos); s == "" || s != ref[ano] {
			continue // não instalada, já completada ou renovada pelo aplicativo
		}
		var prontos []string
		for _, f := range fs {
			a := filepath.Join(dados, filepath.FromSlash(f.Name))
			if err := copiar(f, a+".novo"); err != nil { // o CRC é conferido aqui
				return n, err
			}
			if path.Base(f.Name) != correcoes {
				prontos = append(prontos, a)
			}
		}
		novo := filepath.Join(d, correcoes+".novo")
		cs, err := base.Ler[correcao](novo)
		if err != nil {
			return n, err
		}
		ps, err := base.Ler[base.Posse](pos)
		if err != nil {
			return n, err
		}
		for i := range ps {
			if ps[i].Font == fonteAntiga {
				ps[i].Font = base.FontConferida
			}
		}
		for _, c := range cs {
			if int(c.I) >= len(ps) || c.I < 0 {
				return n, fmt.Errorf("%s: correção fora da tabela", ano)
			}
			c.aplicar(&ps[c.I])
		}
		for _, a := range prontos {
			if err := os.Rename(a+".novo", a); err != nil {
				return n, err
			}
		}
		// As posses entram por último: enquanto não entram, a temporada ainda é
		// reconhecida como antiga e o encaixe recomeça na próxima abertura.
		if err := base.Gravar(pos, ps); err != nil {
			return n, err
		}
		os.Remove(novo)
		n++
		if a, err := strconv.Atoi(ano); err == nil && pronta != nil {
			pronta(a)
		}
	}
	return n, nil
}

func copiar(f *zip.File, d string) error {
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	o, err := os.Create(filepath.FromSlash(d))
	if err != nil {
		return err
	}
	_, err = io.Copy(o, r) // o leitor do zip confere o CRC no fim
	if e := o.Close(); err == nil {
		err = e
	}
	return err
}
