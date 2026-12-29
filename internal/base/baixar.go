package base

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var ErrNaoExiste = errors.New("a fonte não publica este item")

var Cliente = &http.Client{Timeout: 5 * time.Minute}

// BaixarArquivo usa tentativas limitadas com espera progressiva e valida o
// tamanho e a assinatura Parquet antes de aceitar o arquivo.
func BaixarArquivo(ctx context.Context, url, destino string) error {
	var ultimo error
	for i := 0; i < 4; i++ {
		if i > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(1<<i) * time.Second):
			}
		}
		ultimo = tentar(ctx, url, destino)
		if ultimo == nil || errors.Is(ultimo, ErrNaoExiste) || ctx.Err() != nil {
			return ultimo
		}
	}
	return ultimo
}

// falhaRede explica em uma frase por que a fonte não respondeu. O erro original
// continua acessível para errors.Is e errors.As.
type falhaRede struct {
	fonte string
	err   error
}

func (f falhaRede) Unwrap() error { return f.err }
func (f falhaRede) Error() string {
	var dns *net.DNSError
	var cert *tls.CertificateVerificationError
	var tempo net.Error
	switch {
	case errors.Is(f.err, context.Canceled):
		return "cancelado"
	case errors.As(f.err, &dns):
		return "sem conexão com a internet (" + f.fonte + " não foi encontrado)"
	case errors.As(f.err, &cert):
		return "o certificado de " + f.fonte + " não foi aceito. Confira a data e a hora deste aparelho e se a rede pede login"
	case errors.As(f.err, &tempo) && tempo.Timeout():
		return f.fonte + " demorou demais para responder"
	}
	return "a conexão com " + f.fonte + " falhou"
}

func tentar(ctx context.Context, endereco, destino string) error {
	req, err := http.NewRequestWithContext(ctx, "GET", endereco, nil)
	if err != nil {
		return err
	}
	r, err := Cliente.Do(req)
	if err != nil {
		var u *url.Error
		if errors.As(err, &u) { // sem o endereço completo, que pode trazer assinatura temporária
			err = u.Err
		}
		if ctx.Err() == nil {
			log.Printf("rede, %s: %v", req.URL.Hostname(), err)
		}
		return falhaRede{req.URL.Hostname(), err}
	}
	defer r.Body.Close()
	if r.StatusCode == 404 {
		return ErrNaoExiste
	}
	if r.StatusCode != 200 {
		return fmt.Errorf("a fonte respondeu %d", r.StatusCode)
	}
	tmp := destino + ".parcial"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	n, err := io.Copy(f, r.Body)
	if e := f.Close(); err == nil {
		err = e
	}
	if err == nil && r.ContentLength > 0 && n != r.ContentLength {
		err = fmt.Errorf("download incompleto: %d de %d bytes", n, r.ContentLength)
	}
	if err == nil && filepath.Ext(destino) == ".parquet" {
		err = assinatura(tmp)
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, destino)
}

func assinatura(c string) error {
	f, err := os.Open(c)
	if err != nil {
		return err
	}
	defer f.Close()
	b := make([]byte, 4)
	if _, err := f.ReadAt(b, 0); err != nil || string(b) != "PAR1" {
		return errors.New("o arquivo recebido não é um Parquet válido")
	}
	return nil
}

// Simultaneos limita quantos arquivos são pedidos à fonte ao mesmo tempo.
const Simultaneos = 4

// Baixar obtém os arquivos de uma temporada, alguns ao mesmo tempo. Com refazer,
// baixa tudo de novo; sem ele, retoma de onde parou. Itens opcionais que
// faltarem não interrompem; a falha de um essencial cancela os demais.
func Baixar(ctx context.Context, pasta string, temporada int, refazer bool, prog func(string)) error {
	if err := os.MkdirAll(pasta, 0o755); err != nil {
		return err
	}
	var fila []TabelaFonte
	for _, t := range Tabelas {
		if temporada < t.Desde {
			continue
		}
		if _, err := os.Stat(filepath.Join(pasta, t.Arquivo(temporada))); err == nil && !refazer {
			continue
		}
		fila = append(fila, t)
	}
	c, cancelar := context.WithCancel(ctx)
	defer cancelar()
	var (
		mu     sync.Mutex
		wg     sync.WaitGroup
		feitos int
		falha  error
	)
	avanco := func() { prog(fmt.Sprintf("Baixando: %d de %d arquivos", feitos, len(fila))) }
	avanco()
	vagas := make(chan struct{}, Simultaneos)
	for _, t := range fila {
		vagas <- struct{}{}
		if c.Err() != nil {
			break
		}
		wg.Add(1)
		go func() {
			defer func() { <-vagas; wg.Done() }()
			err := BaixarArquivo(c, t.URL(temporada), filepath.Join(pasta, t.Arquivo(temporada)))
			mu.Lock()
			defer mu.Unlock()
			if err != nil && t.Essencial && falha == nil && c.Err() == nil {
				falha = err // sem rede, o nome do arquivo não ajuda
				var r falhaRede
				if !errors.As(err, &r) {
					falha = fmt.Errorf("arquivo de %s: %w", t.Chave, err)
				}
				cancelar()
			}
			feitos++
			avanco()
		}()
	}
	wg.Wait()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return falha
}
