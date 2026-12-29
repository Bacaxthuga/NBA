// Package base define os dados do Quadra NBA, sua leitura em Parquet e a
// conversão das fontes públicas para o formato do aplicativo.
package base

import "fmt"

// Temporadas são identificadas pelo ano de início: 2026 representa 2026–27.
const PrimeiraTemporada = 1996

func NomeTemporada(t int) string { return fmt.Sprintf("%d–%02d", t, (t+1)%100) }

// Fases, derivadas do prefixo do identificador oficial do jogo.
const (
	Regular = "RS"
	PlayIn  = "PI"
	Playoff = "PO"
	Copa    = "CUP"
)

func FaseDoJogo(id string) string {
	if len(id) != 10 {
		return ""
	}
	switch id[:3] {
	case "002":
		return Regular
	case "004":
		return Playoff
	case "005":
		return PlayIn
	case "006":
		return Copa
	}
	return ""
}

type Jogo struct {
	ID     string `parquet:"id" json:"id"`
	Fase   string `parquet:"fase,dict" json:"fase"`
	Data   string `parquet:"data,dict" json:"data"`
	Casa   int64  `parquet:"casa" json:"casa"`
	Fora   int64  `parquet:"fora" json:"fora"`
	PC     int32  `parquet:"pc" json:"pc"`
	PF     int32  `parquet:"pf" json:"pf"`
	Pror   int32  `parquet:"pror" json:"pror"`
	Final  bool   `parquet:"final" json:"final"`
	Inicio string `parquet:"inicio" json:"inicio"` // UTC; vazio quando a fonte não informa
}

// Atuacao é o vínculo entre jogador, jogo e equipe. É a única origem de
// "por qual time ele jogou"; o elenco atual nunca é usado para isso.
type Atuacao struct {
	Jogo    string `parquet:"jogo,dict" json:"jogo"`
	PID     int64  `parquet:"pid" json:"pid"`
	Time    int64  `parquet:"time" json:"time"`
	Nome    string `parquet:"nome,dict" json:"nome"`
	Titular bool   `parquet:"titular" json:"titular"`
	Pos     string `parquet:"pos,dict" json:"pos"`
	Seg     int32  `parquet:"seg" json:"seg"`
	FGM     int32  `parquet:"fgm" json:"fgm"`
	FGA     int32  `parquet:"fga" json:"fga"`
	FG3M    int32  `parquet:"fg3m" json:"fg3m"`
	FG3A    int32  `parquet:"fg3a" json:"fg3a"`
	FTM     int32  `parquet:"ftm" json:"ftm"`
	FTA     int32  `parquet:"fta" json:"fta"`
	ORB     int32  `parquet:"orb" json:"orb"`
	DRB     int32  `parquet:"drb" json:"drb"`
	AST     int32  `parquet:"ast" json:"ast"`
	STL     int32  `parquet:"stl" json:"stl"`
	BLK     int32  `parquet:"blk" json:"blk"`
	TOV     int32  `parquet:"tov" json:"tov"`
	PF      int32  `parquet:"pf" json:"pf"`
	PTS     int32  `parquet:"pts" json:"pts"`
	PM      int32  `parquet:"pm" json:"pm"`
	DNP     string `parquet:"dnp,dict" json:"dnp"`
}

func (a *Atuacao) Jogou() bool { return a.Seg > 0 }

type Arremesso struct {
	Jogo string `parquet:"jogo,dict" json:"jogo"`
	PID  int64  `parquet:"pid" json:"pid"`
	Time int64  `parquet:"time" json:"time"`
	Per  int32  `parquet:"per" json:"per"`
	Rel  int32  `parquet:"rel" json:"rel"` // segundos restantes no período
	X    int32  `parquet:"x" json:"x"`     // décimos de pé a partir do aro
	Y    int32  `parquet:"y" json:"y"`
	Dist int32  `parquet:"dist" json:"dist"`
	Val  int32  `parquet:"val" json:"val"`
	Made bool   `parquet:"made" json:"made"`
	Tipo string `parquet:"tipo,dict" json:"tipo"`
	Zona string `parquet:"zona,dict" json:"zona"`
	Marg int32  `parquet:"marg" json:"marg"` // vantagem da equipe antes do lance
	Loc  bool   `parquet:"loc" json:"loc"`   // falso quando a fonte não informou o ponto exato
}

type Posse struct {
	Jogo  string `parquet:"jogo,dict" json:"jogo"`
	Per   int32  `parquet:"per" json:"per"`
	Ord   int32  `parquet:"ord" json:"-"`
	Ini   int32  `parquet:"ini" json:"ini"`
	Fim   int32  `parquet:"fim" json:"fim"`
	Atk   int64  `parquet:"atk" json:"atk"`
	Def   int64  `parquet:"def" json:"def"`
	Pts   int32  `parquet:"pts" json:"pts"`
	Vale  bool   `parquet:"vale" json:"vale"`
	Orig  string `parquet:"orig,dict" json:"orig"`
	Font  string `parquet:"font,dict" json:"font"`
	Trans bool   `parquet:"trans" json:"trans"`
	Lixo  bool   `parquet:"lixo" json:"lixo"`
	O1    int64  `parquet:"o1" json:"o1"`
	O2    int64  `parquet:"o2" json:"o2"`
	O3    int64  `parquet:"o3" json:"o3"`
	O4    int64  `parquet:"o4" json:"o4"`
	O5    int64  `parquet:"o5" json:"o5"`
	D1    int64  `parquet:"d1" json:"d1"`
	D2    int64  `parquet:"d2" json:"d2"`
	D3    int64  `parquet:"d3" json:"d3"`
	D4    int64  `parquet:"d4" json:"d4"`
	D5    int64  `parquet:"d5" json:"d5"`
}

func (p *Posse) Ataque() [5]int64 { return [5]int64{p.O1, p.O2, p.O3, p.O4, p.O5} }
func (p *Posse) Defesa() [5]int64 { return [5]int64{p.D1, p.D2, p.D3, p.D4, p.D5} }

type Lance struct {
	Jogo string `parquet:"jogo,dict" json:"jogo"`
	N    int32  `parquet:"n" json:"n"`
	Per  int32  `parquet:"per" json:"per"`
	Rel  int32  `parquet:"rel" json:"rel"`
	Time int64  `parquet:"time" json:"time"`
	PID  int64  `parquet:"pid" json:"pid"`
	Tipo string `parquet:"tipo,dict" json:"tipo"`
	Sub  string `parquet:"sub,dict" json:"sub"`
	Desc string `parquet:"desc" json:"desc"`
	PC   int32  `parquet:"pc" json:"pc"`
	PF   int32  `parquet:"pf" json:"pf"`
}

type Jogador struct {
	PID       int64   `parquet:"pid" json:"pid"`
	Nome      string  `parquet:"nome" json:"nome"`
	Time      int64   `parquet:"time" json:"time"` // elenco da fonte; não define vínculo
	Pos       string  `parquet:"pos,dict" json:"pos"`
	PosDet    string  `parquet:"posdet,dict" json:"posdet"` // PG, SG, SF, PF ou C, quando houver
	Camisa    string  `parquet:"camisa,dict" json:"camisa"`
	Altura    float64 `parquet:"altura" json:"altura"` // cm
	Peso      float64 `parquet:"peso" json:"peso"`     // kg
	Nasc      string  `parquet:"nasc" json:"nasc"`
	Pais      string  `parquet:"pais,dict" json:"pais"`
	Origem    string  `parquet:"origem,dict" json:"origem"`
	Exp       string  `parquet:"exp,dict" json:"exp"`
	Aquisicao string  `parquet:"aquisicao,dict" json:"aquisicao"`
}

type Equipe struct {
	ID    int64  `parquet:"id" json:"id"`
	Sigla string `parquet:"sigla" json:"sigla"`
	Nome  string `parquet:"nome" json:"nome"`
	Conf  string `parquet:"conf" json:"conf"`
	Div   string `parquet:"div" json:"div"`
}

type Lesao struct {
	Em     string `parquet:"em,dict" json:"em"` // horário do boletim (horário do Leste dos EUA)
	Data   string `parquet:"data,dict" json:"data"`
	Jogo   string `parquet:"jogo,dict" json:"jogo"`
	Time   int64  `parquet:"time" json:"time"`
	PID    int64  `parquet:"pid" json:"pid"`
	Nome   string `parquet:"nome,dict" json:"nome"`
	Status string `parquet:"status,dict" json:"status"`
	Motivo string `parquet:"motivo,dict" json:"motivo"`
}

type Impacto struct {
	PID    int64   `parquet:"pid" json:"pid"`
	Fase   string  `parquet:"fase,dict" json:"fase"`
	ORAPM  float64 `parquet:"orapm" json:"orapm"`
	DRAPM  float64 `parquet:"drapm" json:"drapm"`
	RAPM   float64 `parquet:"rapm" json:"rapm"`
	OBPM   float64 `parquet:"obpm" json:"obpm"`
	DBPM   float64 `parquet:"dbpm" json:"dbpm"`
	BPM    float64 `parquet:"bpm" json:"bpm"`
	WAR    float64 `parquet:"war" json:"war"`
	Posses float64 `parquet:"posses" json:"posses"`
}

type Oficial struct {
	Jogo string `parquet:"jogo,dict" json:"jogo"`
	ID   int64  `parquet:"id" json:"id"`
	Nome string `parquet:"nome,dict" json:"nome"`
}

type Tecnico struct {
	Time int64  `parquet:"time" json:"time"`
	ID   int64  `parquet:"id" json:"id"`
	Nome string `parquet:"nome" json:"nome"`
	Tipo string `parquet:"tipo" json:"tipo"`
}

type Escolha struct {
	PID    int64  `parquet:"pid" json:"pid"`
	Nome   string `parquet:"nome" json:"nome"`
	Ano    int32  `parquet:"ano" json:"ano"`
	Rod    int32  `parquet:"rod" json:"rod"`
	Pick   int32  `parquet:"pick" json:"pick"`
	Time   int64  `parquet:"time" json:"time"`
	Origem string `parquet:"origem" json:"origem"`
}

// Confronto agrega a temporada inteira: não respeita data de corte e por isso
// só é exibido quando não há corte.
type Confronto struct {
	Atk    int64   `parquet:"atk" json:"atk"`
	Def    int64   `parquet:"def" json:"def"`
	Jogos  int32   `parquet:"jogos" json:"jogos"`
	Posses float64 `parquet:"posses" json:"posses"`
	Pts    int32   `parquet:"pts" json:"pts"`
	FGM    int32   `parquet:"fgm" json:"fgm"`
	FGA    int32   `parquet:"fga" json:"fga"`
	FG3M   int32   `parquet:"fg3m" json:"fg3m"`
	FG3A   int32   `parquet:"fg3a" json:"fg3a"`
	AST    int32   `parquet:"ast" json:"ast"`
	TOV    int32   `parquet:"tov" json:"tov"`
	BLK    int32   `parquet:"blk" json:"blk"`
}

// Manifesto descreve o que uma pasta de temporada contém e de onde veio.
type Manifesto struct {
	Temporada int               `json:"temporada"`
	Fonte     string            `json:"fonte"`
	GeradoEm  string            `json:"geradoEm"`
	DadosAte  string            `json:"dadosAte"`
	Linhas    map[string]int    `json:"linhas"`
	Origem    map[string]string `json:"origem"`
	Avisos    []string          `json:"avisos"`
	Ausentes  []string          `json:"ausentes"`
}
