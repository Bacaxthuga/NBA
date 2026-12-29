// Package atualiza aplica pacotes incrementais conferidos e permite voltar à
// versão anterior. Dados, Runtime e o banco do usuário não são tocados.
package atualiza

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Manifesto struct {
	Produto  string            `json:"produto"`
	Versao   string            `json:"versao"`
	Minima   string            `json:"minima"`
	Arquivos map[string]string `json:"arquivos"` // caminho relativo -> sha256
}

func Comparar(a, b string) int {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < 3; i++ {
		p, q := 0, 0
		if i < len(x) {
			p, _ = strconv.Atoi(x[i])
		}
		if i < len(y) {
			q, _ = strconv.Atoi(y[i])
		}
		if p != q {
			return p - q
		}
	}
	return 0
}

func seguro(n string) bool {
	if !filepath.IsLocal(filepath.FromSlash(n)) || strings.Contains(n, "\\") || strings.Contains(n, ":") {
		return false
	}
	p, _, _ := strings.Cut(strings.ToLower(n), "/")
	return p != "dados" && p != "runtime" && p != "anterior"
}

// Aplicar confere tudo antes de trocar qualquer arquivo. Em caso de falha,
// devolve os originais ao lugar.
func Aplicar(pacote, raiz, atual string) (Manifesto, error) {
	var m Manifesto
	z, err := zip.OpenReader(pacote)
	if err != nil {
		return m, errors.New("o arquivo não é um pacote de atualização válido")
	}
	defer z.Close()
	por := map[string]*zip.File{}
	for _, f := range z.File {
		por[f.Name] = f
	}
	mf := por["atualizacao.json"]
	if mf == nil {
		return m, errors.New("o pacote não tem o manifesto de atualização")
	}
	r, err := mf.Open()
	if err != nil {
		return m, err
	}
	err = json.NewDecoder(io.LimitReader(r, 1<<20)).Decode(&m)
	r.Close()
	if err != nil || m.Produto != "Quadra NBA" || len(m.Arquivos) == 0 {
		return m, errors.New("o manifesto do pacote é inválido")
	}
	if Comparar(m.Versao, atual) < 0 {
		return m, fmt.Errorf("o pacote traz a versão %s, anterior à instalada (%s)", m.Versao, atual)
	}
	if Comparar(atual, m.Minima) < 0 {
		return m, fmt.Errorf("este pacote exige a versão %s ou posterior; a instalada é %s", m.Minima, atual)
	}
	igual := true // reaplicar o mesmo pacote apagaria a cópia da versão anterior
	for n, h := range m.Arquivos {
		if n == Complemento { // some depois de encaixado em Dados
			continue
		}
		b, err := os.ReadFile(filepath.Join(raiz, filepath.FromSlash(n)))
		s := sha256.Sum256(b)
		igual = igual && err == nil && strings.EqualFold(hex.EncodeToString(s[:]), h)
	}
	if igual {
		return m, fmt.Errorf("a versão %s já está instalada", m.Versao)
	}
	tmp := filepath.Join(raiz, "Atualizacao.tmp")
	os.RemoveAll(tmp)
	defer os.RemoveAll(tmp)
	for n, h := range m.Arquivos {
		f := por[n]
		if f == nil || !seguro(n) {
			return m, fmt.Errorf("arquivo ausente ou proibido no pacote: %s", n)
		}
		if err := extrair(f, filepath.Join(tmp, filepath.FromSlash(n)), h); err != nil {
			return m, err
		}
	}
	ant := filepath.Join(raiz, "Anterior")
	os.RemoveAll(ant)
	if err := os.MkdirAll(ant, 0o755); err != nil {
		return m, err
	}
	var feitos []string
	voltar := func() {
		for _, n := range feitos {
			d := filepath.Join(raiz, filepath.FromSlash(n))
			os.Remove(d)
			os.Rename(filepath.Join(ant, filepath.FromSlash(n)), d)
		}
	}
	for n := range m.Arquivos {
		d, g := filepath.Join(raiz, filepath.FromSlash(n)), filepath.Join(ant, filepath.FromSlash(n))
		os.MkdirAll(filepath.Dir(d), 0o755)
		os.MkdirAll(filepath.Dir(g), 0o755)
		feitos = append(feitos, n)
		if _, e := os.Stat(d); e == nil {
			if err := os.Rename(d, g); err != nil { // no Windows, o executável em uso pode ser renomeado
				feitos = feitos[:len(feitos)-1]
				voltar()
				return m, fmt.Errorf("não foi possível substituir %s: %w", n, err)
			}
		}
		if err := os.Rename(filepath.Join(tmp, filepath.FromSlash(n)), d); err != nil {
			voltar()
			return m, err
		}
	}
	b, _ := json.Marshal(Manifesto{Produto: m.Produto, Versao: atual, Arquivos: m.Arquivos})
	return m, os.WriteFile(filepath.Join(ant, "anterior.json"), b, 0o644)
}

func extrair(f *zip.File, d, h string) error {
	if err := os.MkdirAll(filepath.Dir(d), 0o755); err != nil {
		return err
	}
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	o, err := os.OpenFile(d, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	s := sha256.New()
	_, err = io.Copy(io.MultiWriter(o, s), r)
	if e := o.Close(); err == nil {
		err = e
	}
	if err == nil && hex.EncodeToString(s.Sum(nil)) != h {
		err = fmt.Errorf("%s não confere com o manifesto", f.Name)
	}
	return err
}

// Reverter devolve os arquivos guardados na última atualização.
func Reverter(raiz string) (string, error) {
	ant := filepath.Join(raiz, "Anterior")
	b, err := os.ReadFile(filepath.Join(ant, "anterior.json"))
	if err != nil {
		return "", errors.New("não há versão anterior guardada")
	}
	var m Manifesto
	if err := json.Unmarshal(b, &m); err != nil {
		return "", err
	}
	lixo := filepath.Join(raiz, "Descartada")
	os.RemoveAll(lixo)
	for n := range m.Arquivos {
		if !seguro(n) {
			continue
		}
		d, g, x := filepath.Join(raiz, filepath.FromSlash(n)), filepath.Join(ant, filepath.FromSlash(n)), filepath.Join(lixo, filepath.FromSlash(n))
		os.MkdirAll(filepath.Dir(x), 0o755)
		if err := os.Rename(d, x); err != nil && !os.IsNotExist(err) {
			return "", err
		}
		if _, e := os.Stat(g); e == nil {
			if err := os.Rename(g, d); err != nil {
				os.Rename(x, d)
				return "", err
			}
		}
	}
	os.RemoveAll(ant)
	return m.Versao, nil
}
