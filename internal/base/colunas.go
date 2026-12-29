package base

import (
	"errors"
	"io"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"unsafe"

	"github.com/parquet-go/parquet-go"
)

var errForma = errors.New("tabela fora da forma simples")

// lerColunas carrega uma tabela coluna por coluna, várias ao mesmo tempo. Evita
// montar cada linha por reflexão, o que toma quase todo o tempo do leitor geral.
// Serve para structs com campos simples; nos demais casos devolve errForma, e
// quem chama usa o leitor geral.
func lerColunas[T any](f *parquet.File) ([]T, error) {
	t := reflect.TypeFor[T]()
	if t.Kind() != reflect.Struct {
		return nil, errForma
	}
	campos := map[string]reflect.StructField{}
	for i := range t.NumField() {
		c := t.Field(i)
		nome, _, _ := strings.Cut(c.Tag.Get("parquet"), ",")
		if nome == "" || nome == "-" {
			return nil, errForma
		}
		campos[nome] = c
	}
	cols := f.Schema().Columns()
	raiz := f.Root()
	tipos := make([]*reflect.StructField, len(cols)) // na ordem das colunas do arquivo; nil não interessa
	for i, c := range cols {
		k, ok := campos[strings.Join(c, ".")]
		if !ok {
			continue
		}
		p := raiz.Column(c[0])
		if len(c) != 1 || p == nil || !p.Required() || !combina(p.Type().Kind(), k.Type.Kind()) {
			return nil, errForma
		}
		tipos[i] = &k
	}
	linhas := make([]T, f.NumRows())
	var (
		wg    sync.WaitGroup
		mu    sync.Mutex
		falha error
	)
	vagas := make(chan struct{}, min(runtime.GOMAXPROCS(0), 6))
	ini := 0
	for _, g := range f.RowGroups() {
		n := int(g.NumRows())
		if ini+n > len(linhas) {
			return nil, errForma
		}
		parte := linhas[ini : ini+n]
		ini += n
		for i, pedaco := range g.ColumnChunks() {
			if tipos[i] == nil || n == 0 {
				continue
			}
			wg.Add(1)
			vagas <- struct{}{}
			go func() {
				defer func() { <-vagas; wg.Done() }()
				if err := lerColuna(pedaco, unsafe.Pointer(&parte[0]), unsafe.Sizeof(parte[0]), n, tipos[i]); err != nil {
					mu.Lock()
					falha = err
					mu.Unlock()
				}
			}()
		}
	}
	wg.Wait()
	if falha == nil && ini != len(linhas) {
		falha = errForma
	}
	return linhas, falha
}

func combina(arquivo parquet.Kind, campo reflect.Kind) bool {
	switch campo {
	case reflect.String:
		return arquivo == parquet.ByteArray
	case reflect.Bool:
		return arquivo == parquet.Boolean
	case reflect.Int32:
		return arquivo == parquet.Int32
	case reflect.Int64:
		return arquivo == parquet.Int64
	case reflect.Int:
		return arquivo == parquet.Int64 && unsafe.Sizeof(int(0)) == 8
	case reflect.Float32:
		return arquivo == parquet.Float
	case reflect.Float64:
		return arquivo == parquet.Double
	}
	return false
}

// lerColuna preenche um campo de n structs de tamanho passo a partir de p.
func lerColuna(c parquet.ColumnChunk, p unsafe.Pointer, passo uintptr, n int, campo *reflect.StructField) error {
	p = unsafe.Add(p, campo.Offset)
	ps := c.Pages()
	defer ps.Close()
	i := 0
	var textos []string // textos do dicionário, criados uma vez
	var ant string
	buf := make([]parquet.Value, 512)
	for {
		pg, err := ps.ReadPage()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		m := int(pg.NumValues())
		if i+m > n || pg.NumNulls() != 0 {
			parquet.Release(pg)
			return errForma
		}
		fim := i + m
		dic, dados := pg.Dictionary(), pg.Data()
		switch {
		case dic != nil && campo.Type.Kind() == reflect.String:
			if textos == nil {
				textos = make([]string, dic.Len())
				for k := range textos {
					textos[k] = dic.Index(int32(k)).String()
				}
			}
			for _, k := range dados.Int32() {
				*(*string)(unsafe.Add(p, uintptr(i)*passo)) = textos[k]
				i++
			}
		case dic == nil && campo.Type.Kind() == reflect.Int32:
			preencher(p, passo, i, dados.Int32())
		case dic == nil && (campo.Type.Kind() == reflect.Int64 || campo.Type.Kind() == reflect.Int):
			preencher(p, passo, i, dados.Int64())
		case dic == nil && campo.Type.Kind() == reflect.Float32:
			preencher(p, passo, i, dados.Float())
		case dic == nil && campo.Type.Kind() == reflect.Float64:
			preencher(p, passo, i, dados.Double())
		default:
			for v := pg.Values(); i < fim; {
				k, err := v.ReadValues(buf[:min(len(buf), fim-i)])
				for _, x := range buf[:k] {
					q := unsafe.Add(p, uintptr(i)*passo)
					switch campo.Type.Kind() {
					case reflect.String:
						if b := x.ByteArray(); string(b) != ant {
							ant = string(b)
						}
						*(*string)(q) = ant
					case reflect.Bool:
						*(*bool)(q) = x.Boolean()
					case reflect.Int32:
						*(*int32)(q) = x.Int32()
					case reflect.Int64, reflect.Int:
						*(*int64)(q) = x.Int64()
					case reflect.Float32:
						*(*float32)(q) = x.Float()
					case reflect.Float64:
						*(*float64)(q) = x.Double()
					}
					i++
				}
				if err != nil && (!errors.Is(err, io.EOF) || i < fim) {
					parquet.Release(pg)
					return errors.Join(errForma, err)
				}
			}
		}
		i = fim
		parquet.Release(pg)
	}
	if i != n {
		return errForma
	}
	return nil
}

func preencher[V int32 | int64 | float32 | float64](p unsafe.Pointer, passo uintptr, i int, vs []V) {
	for k, v := range vs {
		*(*V)(unsafe.Add(p, uintptr(i+k)*passo)) = v
	}
}
