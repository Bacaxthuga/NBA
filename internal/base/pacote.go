package base

import (
	"archive/zip"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// No celular, as temporadas vêm dentro do próprio pacote de instalação e são
// lidas de lá, sem ocupar o espaço duas vezes. Uma temporada baixada depois
// fica em disco e passa a valer no lugar da que veio no pacote.
type pacote struct {
	raiz  string
	arq   *os.File
	itens map[string]trecho // "2025/jogos.parquet"
	anos  []int
}

type trecho struct{ ini, tam int64 }

var (
	pacoteMu sync.RWMutex
	pacoteAb *pacote
)

// UsarPacote registra um ZIP com as temporadas sob prefixo. As entradas
// precisam estar sem compressão, para serem lidas no lugar.
func UsarPacote(arquivo, prefixo, raiz string) error {
	f, err := os.Open(arquivo)
	if err != nil {
		return err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}
	z, err := zip.NewReader(f, st.Size())
	if err != nil {
		f.Close()
		return err
	}
	p := &pacote{raiz: filepath.Clean(raiz), arq: f, itens: map[string]trecho{}}
	for _, e := range z.File {
		n, ok := strings.CutPrefix(e.Name, prefixo)
		if !ok || strings.HasSuffix(n, "/") {
			continue
		}
		if e.Method != zip.Store {
			f.Close()
			return fmt.Errorf("%s está comprimido no pacote", n)
		}
		o, err := e.DataOffset()
		if err != nil {
			f.Close()
			return err
		}
		p.itens[n] = trecho{o, int64(e.UncompressedSize64)}
		if a, ok := strings.CutSuffix(n, "/manifesto.json"); ok {
			if ano, err := strconv.Atoi(a); err == nil {
				p.anos = append(p.anos, ano)
			}
		}
	}
	pacoteMu.Lock()
	pacoteAb = p
	pacoteMu.Unlock()
	return nil
}

func emDisco(pasta string) bool {
	_, err := os.Stat(filepath.Join(pasta, "manifesto.json"))
	return err == nil
}

// abrir devolve o arquivo da temporada, do disco ou do pacote.
func abrir(caminho string) (io.ReaderAt, int64, func(), error) {
	pacoteMu.RLock()
	p := pacoteAb
	pacoteMu.RUnlock()
	if p != nil && !emDisco(filepath.Dir(caminho)) {
		if n, err := filepath.Rel(p.raiz, caminho); err == nil {
			if t, ok := p.itens[filepath.ToSlash(n)]; ok {
				return io.NewSectionReader(p.arq, t.ini, t.tam), t.tam, func() {}, nil
			}
		}
	}
	f, err := os.Open(caminho)
	if err != nil {
		return nil, 0, nil, err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, 0, nil, err
	}
	return f, st.Size(), func() { f.Close() }, nil
}

// LerBytes lê inteiro um arquivo de temporada, do disco ou do pacote.
func LerBytes(caminho string) ([]byte, error) {
	r, n, fechar, err := abrir(caminho)
	if err != nil {
		return nil, err
	}
	defer fechar()
	b := make([]byte, n)
	if _, err := r.ReadAt(b, 0); err != nil && err != io.EOF {
		return nil, err
	}
	return b, nil
}

// ComArquivo lista as temporadas que têm o arquivo pedido, da mais antiga para
// a mais nova. Inclui as que não estão instaladas: no celular, o pacote leve
// traz os resumos, o draft e os resultados das temporadas que ficaram de fora.
func ComArquivo(pasta, nome string) []int {
	v := map[int]bool{}
	es, _ := os.ReadDir(pasta)
	for _, e := range es {
		if n, err := strconv.Atoi(e.Name()); err == nil && e.IsDir() {
			if _, err := os.Stat(filepath.Join(pasta, e.Name(), nome)); err == nil {
				v[n] = true
			}
		}
	}
	pacoteMu.RLock()
	if pacoteAb != nil && pacoteAb.raiz == filepath.Clean(pasta) {
		for n := range pacoteAb.itens {
			if a, ok := strings.CutSuffix(n, "/"+nome); ok {
				if ano, err := strconv.Atoi(a); err == nil {
					v[ano] = true
				}
			}
		}
	}
	pacoteMu.RUnlock()
	return slices.Sorted(maps.Keys(v))
}

// Instaladas lista as temporadas disponíveis, da mais nova para a mais antiga.
func Instaladas(pasta string) []int {
	v := map[int]bool{}
	es, _ := os.ReadDir(pasta)
	for _, e := range es {
		if n, err := strconv.Atoi(e.Name()); err == nil && e.IsDir() && emDisco(filepath.Join(pasta, e.Name())) {
			v[n] = true
		}
	}
	pacoteMu.RLock()
	if pacoteAb != nil && pacoteAb.raiz == filepath.Clean(pasta) {
		for _, a := range pacoteAb.anos {
			v[a] = true
		}
	}
	pacoteMu.RUnlock()
	var r []int
	for a := range v {
		r = append(r, a)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(r)))
	return r
}
