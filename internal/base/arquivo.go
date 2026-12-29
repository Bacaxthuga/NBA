package base

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"unsafe"

	"github.com/parquet-go/parquet-go"
	"github.com/parquet-go/parquet-go/compress/zstd"
)

// Ler carrega uma tabela do aplicativo.
func Ler[T any](caminho string) ([]T, error) {
	r, n, fechar, err := abrir(caminho)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(caminho), err)
	}
	defer fechar()
	f, err := parquet.OpenFile(r, n)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(caminho), err)
	}
	linhas, err := lerColunas[T](f)
	if errors.Is(err, errForma) {
		linhas, err = parquet.Read[T](r, n)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(caminho), err)
	}
	unificar(linhas)
	return linhas, nil
}

// LerTrecho lê n linhas a partir da linha ini, sem carregar o resto.
func LerTrecho[T any](caminho string, ini, n int) ([]T, error) {
	r, tam, fechar, err := abrir(caminho)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(caminho), err)
	}
	defer fechar()
	f, err := parquet.OpenFile(r, tam)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(caminho), err)
	}
	g := parquet.NewGenericReader[T](f)
	defer g.Close()
	if err := g.SeekToRow(int64(ini)); err != nil {
		return nil, err
	}
	v := make([]T, n)
	for k := 0; k < n; {
		m, err := g.Read(v[k:])
		k += m
		if err != nil && (err != io.EOF || k < n) {
			return nil, fmt.Errorf("%s: %w", filepath.Base(caminho), err)
		}
	}
	unificar(v)
	return v, nil
}

// unificar faz textos iguais ocuparem a memória uma vez só. O leitor cria uma
// cópia por linha, e códigos de jogo ou de lance se repetem centenas de vezes.
func unificar[T any](linhas []T) {
	t := reflect.TypeFor[T]()
	if t.Kind() != reflect.Struct || len(linhas) < 2 {
		return
	}
	for i := range t.NumField() {
		f := t.Field(i)
		if f.Type.Kind() != reflect.String || !strings.Contains(f.Tag.Get("parquet"), ",dict") {
			continue
		}
		vistos, ant := map[string]string{}, ""
		for j := range linhas {
			p := (*string)(unsafe.Add(unsafe.Pointer(&linhas[j]), f.Offset))
			if *p != ant {
				u, ok := vistos[*p]
				if !ok {
					u = *p
					vistos[u] = u
				}
				ant = u
			}
			*p = ant
		}
	}
}

// Gravar escreve num arquivo temporário e só então substitui o anterior.
func Gravar[T any](caminho string, linhas []T) error {
	tmp := caminho + ".novo"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	w := parquet.NewGenericWriter[T](f, parquet.Compression(&zstd.Codec{Level: zstd.SpeedBetterCompression}))
	if _, err = w.Write(linhas); err == nil {
		err = w.Close()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, caminho)
}

func GravarJSON(caminho string, v any) error {
	b, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(caminho+".novo", b, 0o644); err != nil {
		return err
	}
	return os.Rename(caminho+".novo", caminho)
}

func LerManifesto(pasta string) (Manifesto, error) {
	var m Manifesto
	b, err := LerBytes(filepath.Join(pasta, "manifesto.json"))
	if err != nil {
		return m, err
	}
	return m, json.Unmarshal(b, &m)
}

// Linha dá acesso por nome às colunas de um Parquet externo, cujos tipos
// variam entre temporadas (inteiro, real ou texto).
type Linha struct {
	idx map[string]int
	lt  *lote
	i   int
}

func (l Linha) val(c string) (parquet.Value, bool) {
	k, ok := l.idx[c]
	if !ok {
		return parquet.Value{}, false
	}
	x := &l.lt.cols[k]
	if x.lote != l.lt.ini {
		if err := x.carregar(l.lt.ini, l.lt.n); err != nil {
			l.lt.err = err
			return parquet.Value{}, false
		}
	}
	v := x.buf[l.i]
	return v, !v.IsNull()
}

// lote é um punhado de linhas de um grupo. Cada coluna só é lida quando alguém
// pede um valor dela, porque a fonte publica muito mais colunas do que se usa.
type lote struct {
	ini  int64
	n    int
	cols []colunaLote
	err  error
}

type colunaLote struct {
	pedaco  parquet.ColumnChunk
	paginas parquet.Pages
	valores parquet.ValueReader
	pos     int64 // próxima linha a ler
	lote    int64 // início do lote que está em buf; -1 quando nenhum
	buf     []parquet.Value
}

func (x *colunaLote) carregar(ini int64, n int) error {
	if x.paginas == nil {
		x.paginas = x.pedaco.Pages()
	}
	if x.pos != ini {
		if err := x.paginas.SeekToRow(ini); err != nil {
			return err
		}
		x.pos, x.valores = ini, nil
	}
	if cap(x.buf) < n {
		x.buf = make([]parquet.Value, max(n, linhasPorLote))
	}
	x.buf = x.buf[:n]
	for k := 0; k < n; {
		if x.valores == nil {
			p, err := x.paginas.ReadPage()
			if err != nil {
				if errors.Is(err, io.EOF) {
					err = io.ErrUnexpectedEOF
				}
				return err
			}
			x.valores = p.Values()
		}
		m, err := x.valores.ReadValues(x.buf[k:])
		k += m
		if errors.Is(err, io.EOF) {
			x.valores = nil
		} else if err != nil {
			return err
		} else if m == 0 {
			return io.ErrNoProgress
		}
	}
	x.pos, x.lote = ini+int64(n), ini
	return nil
}

func (l *lote) fechar() {
	for i := range l.cols {
		if p := l.cols[i].paginas; p != nil {
			p.Close()
		}
	}
}

const linhasPorLote = 1024

func (l Linha) Tem(c string) bool { _, ok := l.val(c); return ok }

func (l Linha) S(c string) string {
	v, ok := l.val(c)
	if !ok {
		return ""
	}
	if v.Kind() == parquet.ByteArray || v.Kind() == parquet.FixedLenByteArray {
		return strings.TrimSpace(string(v.ByteArray()))
	}
	if v.Kind() == parquet.Double || v.Kind() == parquet.Float {
		return strconv.FormatFloat(l.F(c), 'f', -1, 64)
	}
	return v.String()
}

func (l Linha) F(c string) float64 {
	v, ok := l.val(c)
	if !ok {
		return 0
	}
	switch v.Kind() {
	case parquet.Double:
		return v.Double()
	case parquet.Float:
		return float64(v.Float())
	case parquet.Int32:
		return float64(v.Int32())
	case parquet.Int64:
		return float64(v.Int64())
	case parquet.Boolean:
		if v.Boolean() {
			return 1
		}
	case parquet.ByteArray:
		f, _ := strconv.ParseFloat(strings.TrimSpace(string(v.ByteArray())), 64)
		return f
	}
	return 0
}

func (l Linha) I(c string) int64   { return int64(l.F(c)) }
func (l Linha) I32(c string) int32 { return int32(l.F(c)) }
func (l Linha) B(c string) bool    { return l.F(c) != 0 || l.S(c) == "true" }

// Percorrer lê qualquer Parquet plano, linha a linha.
func Percorrer(caminho string, exigidas []string, f func(Linha)) error {
	arq, err := os.Open(caminho)
	if err != nil {
		return err
	}
	defer arq.Close()
	st, err := arq.Stat()
	if err != nil {
		return err
	}
	pf, err := parquet.OpenFile(arq, st.Size())
	if err != nil {
		return fmt.Errorf("%s: %w", filepath.Base(caminho), err)
	}
	idx := map[string]int{}
	for i, c := range pf.Schema().Columns() {
		idx[strings.Join(c, ".")] = i
	}
	for _, c := range exigidas {
		if _, ok := idx[c]; !ok {
			return fmt.Errorf("%s: a coluna %q não existe mais na fonte", filepath.Base(caminho), c)
		}
	}
	for _, c := range pf.Root().Columns() {
		if !c.Leaf() || c.Repeated() {
			delete(idx, c.Name()) // listas não têm um valor por linha; nenhuma tabela usada as traz
		}
	}
	for _, g := range pf.RowGroups() {
		if err := percorrerGrupo(g, idx, f); err != nil {
			return fmt.Errorf("%s: %w", filepath.Base(caminho), err)
		}
	}
	return nil
}

func percorrerGrupo(g parquet.RowGroup, idx map[string]int, f func(Linha)) error {
	lt := &lote{}
	defer lt.fechar()
	for _, c := range g.ColumnChunks() {
		lt.cols = append(lt.cols, colunaLote{pedaco: c, lote: -1})
	}
	for tot := g.NumRows(); lt.ini < tot; lt.ini += int64(lt.n) {
		lt.n = int(min(linhasPorLote, tot-lt.ini))
		for i := range lt.n {
			if f(Linha{idx, lt, i}); lt.err != nil {
				return lt.err
			}
		}
	}
	return nil
}
