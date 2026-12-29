# Estado do Quadra NBA 10.4.1

Atualizado em 29/12/2026.

## Pronto
Coleta e conversão (1996–97 a 2026–27), motor, API local, janela WebView2, 19 seções do Analytics Studio, páginas de Liga e Análise,
gráficos, seis tipos de relatório em quatro formatos, Franquia, vídeo, caderno SQL e Python, agenda e serviço opcional, atualização e retorno,
réplica PostgreSQL, estudo de 13 modelos, instalador, versão portátil e código-fonte.

## Novo na 10.4.1
- iPhone: compilado e aberto em um Mac do GitHub (`.github/workflows/iphone.yml`, `ios/montar.sh`, `ios/simular.sh`). O .ipa sai sem assinatura e sem temporadas; `QUADRA_ROTA` abre direto em uma página, só para testes.
- Primeira abertura sem temporadas oferece baixar a atual na própria tela.
- Pré-jogo no celular: equipes lado a lado, e chance, minutos e pontos antes do boletim.
- Telas estreitas: o campo de data não passa mais da borda no iPhone e os nomes longos cabem nos cartões de jogo (`.jg`).

## Novo na 10.4.0
- Lesões (`internal/motor/ausencias.go`): duração mediana por região e gravidade, com Kaplan-Meier para contar quem ainda não voltou. G League à parte. `Situacao` traz dias fora, duração típica e amostra.
- Chance de jogar antes do boletim (`internal/motor/presumir.go`), medida em 2021–22 a 2025–26 por motivo e jogos perdidos. Prevendo na véspera, o erro (Brier) de "joga ou não" foi de 0,30 para 0,13 a 0,14, o de minutos de 7,4 para 5,8 e o de pontos de 4,7 para 4,1. O log loss da vitória ficou praticamente igual (de 0,6019 para 0,6007 em 2023–24; de 0,6272 para 0,6259 em 2026–27, fora da amostra).
- Probabilidade durante o jogo (`ChanceMandante` em `jogo.go`): pesos da vantagem e da previsão inicial mudam com o tempo restante, ajustados em 6.276 jogos (2018–19 a 2022–23). Em 3.121 jogos posteriores, log loss 0,451; a regra antiga dava 0,511 e, no grupo entre 1% e 3%, a equipe vencia 8% das vezes.
- Placares lidos ao vivo guardados por cinco dias (`Agenda.Placares`, `GET /api/aovivo/ultimo`) e usados no Início, em Jogos e na equipe até a fonte publicar a rodada.
- Histórico entre duas equipes (`retrospecto.go`), rotação ideal com dez atletas, Boletim com região, retorno e casos parecidos, campeões de 1996–97 a 2000–01 pelo último jogo dos playoffs.
- Leitura das tabelas por coluna (`internal/base/colunas.go`); a conversão de uma temporada lê só o que usa (de 6,4 s para 3,8 s, com o mesmo resultado). Fila "Baixar as N que faltam". Resumos das 31 temporadas em todos os pacotes.
- Ollama: lista e escolha de modelos, sem os de vetores; respostas sem o raciocínio interno do modelo; erros 401, 404 e 429 explicados.

## Novo na 10.3.0
- Celular: `cmd/movel` é a biblioteca nativa (`comum.go`, `android.go` com JNI, `ios.go` com funções em C). `android/` tem a janela em Java, sem bibliotecas de terceiros; `ios/` tem a janela em Swift e a montagem. A interface e a API são as mesmas do Windows, em 127.0.0.1, porta dinâmica e prefixo por sessão.
- `internal/base/pacote.go` lê as temporadas direto do APK (ou de um ZIP sem compressão). Temporada baixada depois fica em disco e vale no lugar da do pacote.
- Memória: textos repetidos dividem o mesmo espaço, os lances de um jogo são lidos só do trecho dele, `motor.Economizar` limita o que o Go guarda e `Repousar` solta as temporadas depois de um tempo parado.
- `internal/loja/transporte.go`: arquivo `.quadra` com os dados pessoais. Quem recebe lê só as linhas; gatilhos e visões do arquivo são ignorados. A troca acontece na próxima abertura e faz backup antes.
- `base.Baixar` pede até quatro arquivos ao mesmo tempo; `falhaRede` traduz a causa e o registro guarda só o servidor e o erro, sem o endereço completo. `Agenda.BaixarTemporada` mostra o avanço e registra no histórico. `Acervo.Folga` dá mais memória à conversão no celular.
- `api.Pausar` e `Retomar`: no iPhone a porta local é solta fora da tela e reaberta na volta.

## Novo na 10.2.1
- Exportações: na janela, `POST /api/arquivos` grava em Downloads (nome conferido, nunca substitui) e a interface avisa depois; `POST /api/arquivos/mostrar` só abre o que a sessão gravou. No navegador, continua o download comum.
- Barra de título repintada com WM_NCACTIVATE e SWP_FRAMECHANGED. Posição e cor aplicadas assim que a janela nasce (`aoNascer`).
- Serviço: `Estado` lê o caminho em `HKCU\...\Run`; `-servico -trocar` assume o lugar de outra cópia; `vigiar` reinicia quando o executável é atualizado; caminho inexistente é corrigido ao abrir.
- `internal/base/notas.go` traduz as notas da ESPN por regras. Se sobrar palavra desconhecida, a tela mostra o original. As 520 notas diferentes da base foram traduzidas.
- O motivo da recusa da NBA aparece no Ao vivo, na mensagem da tarefa e no diagnóstico.
- Caderno: casas decimais por coluna, `jsnull` corrigido, identificadores sem ponto de milhar no HTML.

## Novo na 10.2.0
- Chance de vitória nos cartões de jogo (`GET /api/previsoes`, `Chances` em `previsao.go`), igual à da página do jogo.
- Correção: com data de corte, a previsão usava jogos entre o corte e o dia do jogo. Agora `PreverCom` para no corte e ignora o boletim posterior. O descanso conta jogos já marcados e ainda sem resultado.
- Laboratório: forças com vetores no lugar de mapas e temporadas em paralelo, com o mesmo resultado; de 5,7 s para cerca de 1 s, e imediato na segunda vez.
- Janela: tamanho, posição e maximizada guardados; uma só janela por pasta de dados pessoais; barra de título no tema; botão Reabrir agora depois de atualizar.
- Página Sobre com novidades, fontes, licenças e diagnóstico sem dados pessoais. Falhas da interface e erros 500 entram no `quadra.log`.
- Menu do Studio recolhido fora dele, item e aba atuais sempre visíveis, tabelas lado a lado empilhadas quando não cabem, campos com a mesma altura, Meu painel com busca.
- Plano de jogo sem a frequência cedida por tipo de jogada, que ficava inflada porque a fonte só publica sete tipos na defesa.

## Novo na 10.1.0
- Tipos de jogada, rastreamento, esforço e notas de movimentação: tabelas, página, aba do atleta e da equipe, Plano de jogo, Boletim e Caderno SQL.
- Previsão pelo modelo de elenco (`internal/motor/elenco.go`, pesos em `pesos.go`, ajuste em `tools/pesos.py`): produção de cada atleta, boletim, descanso e força recente.
  Log loss 0,598 na validação, 0,593 no teste (2025–26) e 0,627 em 2026–27 até 27/12; o modelo da 10.0.0 tinha 0,613, 0,602 e 0,636. Acerto: 67,0%, 68,8% e 66,9%; antes 65,6%, 69,4% e 64,9%.
- Formações antigas conferidas com os minutos oficiais. Jogos com mais de 3 min de divergência em algum atleta: de cerca de 80 para 6 em 31 temporadas.
- Placar ao vivo com reserva na ESPN quando a NBA recusa o acesso. Aviso de onde o arquivo foi salvo. Números dos relatórios no padrão brasileiro.
- Pacote de atualização com complemento de dados (`internal/atualiza/complemento.go`). Assinatura opcional por QUADRA_ASSINAR.

## Testes realizados (Linux x64, Go 1.27.4 e 1.27.5, Chromium, Wine 9)
| O quê | Comando | Resultado |
|---|---|---|
| Análise estática, Linux e Windows | `go vet -buildvcs=false ./...` | sem avisos |
| Testes Go com a base real | `go test -buildvcs=false ./...` | todos passaram |
| Interface | `python tools/testar_10.py <binário> <Chromium> <Dados>` | todas as verificações passaram |
| Executável do Windows no Wine | o mesmo script sobre o .exe (segurança, gráficos, Franquia, caderno, relatórios) | todas passaram |
| Instalador e desinstalador no Wine | instalação silenciosa, comparação de arquivos, remoção | passou; preferências preservadas |
| Janela guardada e janela única, no Wine | `GOOS=windows go test -c ./cmd/quadra` e o .exe no Wine | passou; usa uma janela comum, sem o WebView2 |
| Atualização da 10.0.0, 10.1.0, 10.2.0, 10.2.1 e 10.3.0 para a 10.4.0, e retorno, no Wine | pacote aplicado sobre os ZIPs originais | passou; preferências preservadas |
| Código-fonte em pasta limpa, sem rede | vet, testes e compilação | executável idêntico byte a byte |
| Gerar_Executavel.cmd no Wine, com Go 1.27.4 para Windows | análise, testes Go com a base real e compilação | passou |
| Android 14 simulado (x86_64), APK com 3 temporadas | percurso pelas 48 telas, claro e escuro, botão Voltar, exportar para Downloads, compartilhar, abrir `.quadra` do PC pelo seletor, reabrir, girar | sem erro; a temporada atual foi baixada e convertida dentro do aplicativo, e o placar veio da ESPN |
| Android 14 simulado, APK com as 31 temporadas | 12 telas, inclusive 1996–97, 1997–98 e 2005–06 | sem erro; abre em cerca de 6 s e usa 303 MB de memória |
| Android 14 simulado, 10.4.1 com 2 temporadas | Início, Jogos, Boletim, Previsões, pré-jogo, jogo, equipe, atleta e Sobre | sem erro; nenhum controle além da borda e nenhum nome cortado, por medição na página |
| Ollama 0.40.26 no Linux | lista de modelos, confirmação e resposta, com um modelo minúsculo | passou; o texto do modelo de teste não tem valor |
| Motor em ARM64 com qemu | API de estado, tabelas, arremessos, jogo e previsões; conversão de 2023–24 | respostas certas; conversão com as mesmas contagens |
| iPhone simulado em um Mac do GitHub | `ios/simular.sh` no iPhone 16 (16 páginas, em três execuções) e no iPhone SE (tela inicial): sai e volta, tema claro e escuro | todas as telas conferidas por imagem e nenhum relatório de queda; em Mac lento, o simulador passou do tempo em três aberturas |
| PostgreSQL 16 | réplica executada duas vezes | 98.709 linhas, sem duplicar |
| Logos e fotos do site da NBA | 30 logos e 5 fotos baixados e exibidos na interface | todos corretos; o Chromium de teste não os baixou sozinho, então os arquivos reais foram entregues a ele |
| Box score refeito pelos lances, 30 jogos | 7.932 valores | 7.914 iguais; faltas e assistências divergem em 18 |

## Windows real
Em 29/12/2026 a 10.0.0 foi aberta em um Windows 10 Pro 22H2: janela, F11, redimensionar, minimizar, maximizar, fechar, logos, fotos e PDF funcionaram. A NBA LiveData respondeu 403 também ali.
No mesmo dia, a 10.2.0: instalador, atalhos, 31 temporadas, caderno SQL e Python, janela lembrada, janela única, F11, exportações, diagnóstico, atualização da 10.0.0 e retorno funcionaram. A barra de título só mudava de cor ao reabrir (corrigido na 10.2.1).

## Pendências
- No Windows real: serviço na entrada da sessão, troca de cópia do serviço e a barra de título da 10.2.1.
- Android: nenhum teste em aparelho real. O caderno em Python não foi aberto no Android simulado.
- iPhone: a 10.4.1 foi instalada com o Sideloadly 0.80 e abriu em um aparelho real com iOS 27.0.1 (29/12/2026). Falta percorrer as telas, exportar, abrir um `.quadra` e usar o caderno em Python nele. O .ipa entregue recebe `saida/temporadas.zip` depois de montado, porque as temporadas não vão ao repositório público.
- OpenAI: a tela e a confirmação existem, mas nenhuma chamada real foi feita.
- Assinatura digital: depende de um certificado.

## Limites conhecidos
- Jogo 0029800661 (1998–99): a fonte publica box de 101–97 e placar de 101–93.
- Sem salários (nenhuma fonte encontrada permite redistribuir) nem votação de prêmios em curso. Tipos de jogada desde 2015–16, rastreamento desde 2013–14, esforço desde os playoffs de 2015–16, movimentações desde janeiro de 2026.
- Formações antes de 2015–16 vêm do lance a lance, conferidas com o box score; 2003–04 e 2004–05 têm minutos arredondados na fonte. Boletins desde 2018–19; marcação individual desde 2017–18.

## Próximo comando
`QUADRA_DADOS_ANTERIORES=<Dados da 10.0.0> python recursos/empacotar.py exe portatil instalador atualizacao 10.0.0 fonte`
