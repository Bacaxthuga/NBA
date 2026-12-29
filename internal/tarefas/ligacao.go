package tarefas

import (
	"sync"
	"time"

	"quadranba/internal/base"
)

// ligacao casa o placar da ESPN com a temporada instalada.
type ligacao struct {
	g    *Agenda
	mu   sync.Mutex
	nome map[string]int64 // atletas com nome único na temporada
	ano  int
}

func (l *ligacao) Equipe(nome string) (int64, string) {
	t, err := l.g.temporada()
	if err != nil {
		return 0, ""
	}
	n := base.Normalizar(nome)
	for id, e := range t.Eq {
		x := base.Normalizar(e.Nome)
		if x == n || n == "los angeles clippers" && x == "la clippers" || n == "la clippers" && x == "los angeles clippers" {
			return id, e.Sigla
		}
	}
	return 0, ""
}

func (l *ligacao) Partida(casa, fora int64, ini time.Time) string {
	t, err := l.g.temporada()
	if err != nil || ini.IsZero() {
		return ""
	}
	d := ini.In(Leste).Format("2006-01-02")
	for i := range t.Jogos {
		if j := &t.Jogos[i]; j.Data == d && j.Casa == casa && j.Fora == fora {
			return j.ID
		}
	}
	return ""
}

func (l *ligacao) Atleta(time int64, nome string) int64 {
	t, err := l.g.temporada()
	if err != nil {
		return 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.nome == nil || l.ano != t.Ano || len(l.nome) == 0 {
		l.nome, l.ano = map[string]int64{}, t.Ano
		for pid, c := range t.Cad {
			n := base.Normalizar(c.Nome)
			if v, ok := l.nome[n]; ok && v != pid {
				l.nome[n] = 0
				continue
			}
			l.nome[n] = pid
		}
	}
	return l.nome[base.Normalizar(nome)]
}
