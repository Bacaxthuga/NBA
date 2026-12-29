#!/usr/bin/env python3
"""Teste de aceitação da interface.  Uso: python tools/testar_10.py <binário_local> <caminho_do_Chromium> [pasta_Dados]
Abre o programa em modo servidor numa pasta temporária, percorre a interface com o Playwright e confere os arquivos exportados."""
import asyncio, http.server, io, json, os, re, shutil, subprocess, sys, tempfile, threading, time, zipfile
from pathlib import Path
from playwright.async_api import async_playwright, expect

BIN, CR = sys.argv[1], sys.argv[2]
DADOS = sys.argv[3] if len(sys.argv) > 3 else str(Path(BIN).resolve().parent / 'Dados')
SO = os.environ.get('SO')  # nomes separados por vírgula, para repetir só o que falhou
R = []
U_PASTA = {}
def ok(nome, c, det=''):
    R.append((nome, bool(c), str(det))); print(('PASSOU  ' if c else 'FALHOU  ') + nome + (f'  [{det}]' if det != '' else ''), flush=True)

async def main():
    tmp = tempfile.mkdtemp(prefix='quadra-teste-'); poucas, leve = tmp + '/poucas', tmp + '/leve'; aqui = Path(DADOS).is_dir()
    if aqui:  # poucas: duas temporadas; leve: as mesmas duas e, das outras, só o que vai no pacote leve do celular
        [shutil.copytree(Path(DADOS, a), Path(x, a)) for a in ('2025', '2026') for x in (poucas, leve)]
        for a in range(1996, 2025): os.makedirs(f'{leve}/{a}'); [shutil.copy(Path(DADOS, str(a), n + '.parquet'), f'{leve}/{a}/') for n in ('resumo', 'draft', 'jogos', 'equipes')]
    async with async_playwright() as pw:
        b = await pw.chromium.launch(executable_path=CR, args=['--autoplay-policy=no-user-gesture-required']); sem = asyncio.Semaphore(3)
        async def um(f):
            async with sem:  # cada teste usa um programa próprio, com preferências próprias
                pasta = f'{tmp}/{f.__name__}'; os.makedirs(pasta); U_PASTA[f.__name__] = pasta; p = subprocess.Popen([BIN, '-servidor', '-dados', poucas if f is t_coleta else leve if f is t_leve else pasta + '/nada' if f is t_vazio else DADOS], stdout=subprocess.PIPE, stderr=open(pasta + '/erros.txt', 'w'), env={**os.environ, 'QUADRA_PASTA': pasta, **({'HTTPS_PROXY': 'http://127.0.0.1:9'} if f is t_rede_fora else {}), **({'QUADRA_BAIXADOS': pasta} if f in (t_salvar, t_pessoal) else {})}, text=True); U = p.stdout.readline().strip()
                c = await b.new_context(viewport={'width': 1440, 'height': 900}, locale='pt-BR', accept_downloads=True); pg = await c.new_page(); pg.set_default_timeout(20000); er = []; ini = time.time()
                pg.on('pageerror', lambda e: None if f is t_caderno and 'call stack' in str(e) else er.append(str(e)[:200])); pg.on('console', lambda m: er.append(m.text[:200]) if m.type == 'error' and 'ERR_' not in m.text and '403' not in m.text and not (f in (t_caderno, t_salvar, t_pessoal, t_rede_fora, t_coleta, t_ollama, t_vazio) and '400' in m.text) and not (f is t_caderno and ('fatal error' in m.text or 'call stack' in m.text)) else None)
                try: await f(pg, U)
                except Exception as e: ok(f.__name__[2:] + ': concluiu', False, repr(e)[:300]); await pg.screenshot(path=f'{tmp}/{f.__name__}.png')
                finally: p.terminate()
                ok(f.__name__[2:] + ': sem erro no console', not er, er[:2] or f'{time.time() - ini:.0f} s'); await c.close()
        fs = [f for n, f in globals().items() if n.startswith('t_') and (aqui or f not in (t_coleta, t_leve)) and (not SO or n[2:] in SO.split(','))]
        await asyncio.gather(*[um(f) for f in fs]); await b.close()
    n = sum(x[1] for x in R); print(f'\n{n} de {len(R)} verificações passaram. Pasta temporária: {tmp}'); sys.exit(n != len(R))

async def espera(pg, js, timeout=20000):
    fim = time.time() + timeout / 1000  # a CSP do aplicativo proíbe eval, usado pelo wait_for_function
    while not await pg.evaluate(js):
        if time.time() > fim: raise TimeoutError(js)
        await pg.wait_for_timeout(80)
async def ir(pg, U, r, esp='#conteudo h1', t=20000):
    await pg.goto(U + '#/' + r); await pg.wait_for_selector(esp, timeout=t); await espera(pg, "!document.querySelector('.carga')", timeout=60000)
async def api(pg, U, cam, corpo=None, metodo=None):
    return await pg.evaluate("async([u,c,m])=>{const r=await fetch(u,{method:m||(c?'POST':'GET'),headers:c?{'Content-Type':'application/json','X-Quadra':'1'}:{},body:c?JSON.stringify(c):undefined});const t=await r.text();try{return JSON.parse(t)}catch{return t}}", [U + 'api/' + cam, corpo, metodo])
async def baixa(pg, faz):
    async with pg.expect_download(timeout=90000) as d: await faz()
    d = await d.value; return d.suggested_filename, Path(await d.path()).read_bytes()
ALVO = "document.querySelector('#conteudo')"

async def t_temporadas(pg, U):
    await ir(pg, U, 'jogador/1641824?ano=2024')
    ids = await api(pg, U, 'tabela?ano=2024&fase=TODAS'); bz = next(x for x in ids['linhas'] if x['nome'] == 'Matas Buzelis'); await ir(pg, U, f"jogador/{bz['pid']}")
    o = await pg.evaluate("[...document.querySelectorAll('select[aria-label=Temporada] option')].map(o=>[+o.value,o.disabled])"); d = dict(map(tuple, o))
    ok('Matas Buzelis não permite 2020–21', d.get(2020) is True); ok('Matas Buzelis permite 2024–25', d.get(2024) is False)
    leb = next(x for x in ids['linhas'] if x['nome'] == 'LeBron James'); vis = []
    await ir(pg, U, f"jogador/{leb['pid']}")
    for a, idade, eqp in (('2009', 25, 'Cavaliers'), ('2012', 28, 'Heat'), ('2024', 40, 'Lakers')):
        await pg.select_option('select[aria-label=Temporada]', a); await pg.wait_for_selector(f'text={idade} anos', timeout=30000); vis.append(await pg.inner_text('#conteudo'))
    ok('Trocar a temporada muda equipe e idade', 'Cavaliers' in vis[0] and 'Heat' in vis[1] and 'Lakers' in vis[2] and len({re.search(r'\d+ jogos?', v)[0] if re.search(r'\d+ jogos?', v) else v[:900] for v in vis}) >= 1)

async def t_vinculos(pg, U):
    await ir(pg, U, 'inicio')
    def nomes(e): return {x['nome'] for x in e}
    tm = {'DEN': 1610612743, 'IND': 1610612754}
    async def el(t): d = await api(pg, U, f'equipe/{t}?ano=2026&corte=2026-12-17'); return nomes(d['elenco'])
    den, ind = await el(tm['DEN']), await el(tm['IND']); tres = {'Nikola Jokić', 'Christian Braun', 'Jamal Murray'}
    ok('Jokić, Braun e Murray em Denver até 17/12/2026', tres <= den, sorted(den)[:4]); ok('Nenhum dos três em Indiana', not tres & ind)
    t = await api(pg, U, 'tabela?ano=2024&fase=RS'); luka = next(x for x in t['linhas'] if x['nome'] == 'Luka Dončić'); a = await api(pg, U, f"jogador/{luka['pid']}?ano=2024&corte=2025-01-15"); z = await api(pg, U, f"jogador/{luka['pid']}?ano=2024&corte=2025-04-10")
    ok('Atleta realmente trocado muda de equipe na data certa', a['bio']['time'] == 1610612742 and z['bio']['time'] == 1610612747, (a['bio']['time'], z['bio']['time']))

async def t_bolhas(pg, U):
    await ir(pg, U, 'graficos'); await pg.wait_for_selector('svg circle')
    await pg.get_by_label('até', exact=True).fill('25'); await pg.keyboard.press('Tab'); await pg.wait_for_timeout(600)
    await pg.get_by_label('Destacar equipe').select_option(label='Chicago Bulls'); await pg.wait_for_timeout(900)
    esperado = {x['pid']: x for x in (await api(pg, U, 'tabela?ano=2026&fase=RS'))['linhas'] if x['v']['mint'] >= 500 and x['idade'] and x['idade'] <= 25 and x['v'].get('usg') is not None and x['v'].get('ts') is not None}
    na = await pg.evaluate("[...document.querySelectorAll('#conteudo svg circle[data-i]')].filter(c=>c.dataset.i).map(c=>[+c.dataset.i,+c.getAttribute('stroke-width')])"); ids = {i for i, _ in na}; bulls = {i for i, w in na if w > 2}
    ok('Bolhas: amostra igual à tabela (até 25 anos, 500 minutos ou mais)', ids == set(esperado), f'{len(ids)} atletas'); ok('Bolhas: Chicago Bulls destacado', bulls == {i for i in ids if esperado[i]['time'] == 1610612741}, len(bulls))
    await pg.get_by_role('button', name='Exportar').first.click(); n, x = await baixa(pg, lambda: pg.get_by_role('menuitem', name=re.compile('SVG')).first.click()); ok('Gráfico em SVG', x.lstrip().startswith(b'<svg') and b'Fonte' in x, n)
    await pg.get_by_role('button', name='Exportar').first.click(); n, x = await baixa(pg, lambda: pg.get_by_role('menuitem', name=re.compile('PNG')).first.click()); ok('Gráfico em PNG', x[:4] == b'\x89PNG', n)
    await pg.get_by_role('button', name='Salvar gráfico').click(); await pg.locator('dialog input').fill('Jovens'); await pg.locator('dialog button.p').click(); await pg.wait_for_timeout(600); ok('Gráfico salvo com filtros', any(d['dados']['nome'] == 'Jovens' and d['dados']['cfg']['imax'] == 25 for d in await api(pg, U, 'doc/graficos')))
    await pg.get_by_role('button', name='Levar para relatório').click(); await pg.wait_for_selector('text=Amostra do gráfico'); await pg.wait_for_timeout(500); n, x = await baixa(pg, lambda: pg.get_by_role('button', name='Excel').click())
    import openpyxl; w = openpyxl.load_workbook(io.BytesIO(x)); cel = {str(c.value) for s in w for l in s.iter_rows() for c in l if c.value is not None}; falta = [e['nome'] for e in esperado.values() if e['nome'] not in cel]; ok('Relatório em Excel traz a mesma amostra do gráfico', not falta, falta[:3] or f'{len(esperado)} atletas')
    ok('Relatório traz fonte, período e filtros', all(any(k in c for c in cel) for k in ('sportsdataverse', '2026–27', '500 minutos')))

async def t_relatorios(pg, U):
    import openpyxl
    for t in ('scouting&a=203999', 'comparacao&a=203999&b=1641705', 'prejogo', 'posjogo&jogo=0022600247', 'evolucao&a=203999', 'validacao'):
        nome = t.split('&')[0]; await ir(pg, U, 'inicio'); await ir(pg, U, 'relatorios?t=' + t); await pg.wait_for_selector('h2:text-is("Prévia") ~ * section.bloco', timeout=60000); await pg.wait_for_timeout(300)
        for fmt, bt in (('pdf', 'PDF'), ('xlsx', 'Excel'), ('pptx', 'PowerPoint'), ('html', 'HTML')):
            if nome != 'scouting' and fmt in ('html', 'xlsx') and nome != 'posjogo': continue
            n, x = await baixa(pg, lambda: pg.get_by_role('button', name=bt, exact=True).click())
            if fmt == 'pdf': c = x[:5] == b'%PDF-' and b'%%EOF' in x[-1024:]
            elif fmt == 'html': s = x.decode(); c = '127.0.0.1' not in s and 'data:image/png' in s and 'src="http' not in s
            else: z = zipfile.ZipFile(io.BytesIO(x)); c = z.testzip() is None and not any(b'127.0.0.1' in z.read(i) for i in z.namelist()); c = c and (fmt != 'xlsx' or len(openpyxl.load_workbook(io.BytesIO(x)).sheetnames) > 0)
            ok(f'Relatório {nome} em {bt}', c, f'{len(x) // 1024} KB')
            if os.environ.get('GUARDAR'): Path(os.environ['GUARDAR'], f'{nome}.{fmt}').write_bytes(x)

async def t_jogadas(pg, U):
    linhas = "document.querySelectorAll('#conteudo tbody tr').length"
    await ir(pg, U, 'jogadas'); a = await pg.inner_text('#conteudo table'); n = await pg.evaluate(linhas)
    await pg.get_by_text('Defesa', exact=True).first.click(); await pg.wait_for_timeout(600); b = await pg.inner_text('#conteudo table'); ok('Tipos de jogada: ataque e defesa diferem', n > 20 and a != b, n)
    for v, col in (('rastreio', 'Infiltrações'), ('esforco', 'Desvios'), ('mov', 'Nota')):
        await ir(pg, U, 'jogadas?v=' + v); ok(f'Jogadas e rastreamento: {v} tem dados', await pg.evaluate(linhas) > 20 and col in await pg.inner_text('#conteudo table'))
    await pg.select_option('header select:has(option[value="2003"])', '2003'); await pg.wait_for_timeout(2500); await ir(pg, U, 'jogadas'); ok('Temporada sem tipos de jogada avisa', 'a partir de' in await pg.inner_text('#conteudo'))
    await pg.select_option('header select:has(option[value="2003"])', '2025'); await pg.wait_for_timeout(2500); await ir(pg, U, 'jogador/203999?aba=jogadas'); await pg.wait_for_selector('text=Km por jogo', timeout=30000); t = await pg.inner_text('#conteudo'); ok('Atleta mostra jogadas, rastreamento e esforço', all(x in t for x in ('Pick and roll', 'Km por jogo', 'Desvios')))
    await ir(pg, U, 'equipe/1610612743?aba=mov'); ok('Equipe mostra movimentações', await pg.evaluate(linhas) > 0)

async def t_previsoes(pg, U):
    await ir(pg, U, 'inicio'); js = await api(pg, U, 'jogos?ano=2025&fase=TODAS'); j = next(x for x in js if x['data'] == '2026-01-10'); d = await api(pg, U, f"prever/{j['id']}?ano=2025"); m = max((x for x in d['casa'] if x['min'] > 25), key=lambda x: x['valor']); e = await api(pg, U, f"prever/{j['id']}?ano=2025&fora={m['pid']}")
    ok('Sem o atleta mais valioso a chance da equipe cai', e['chanceCasa'] < d['chanceCasa'], f"{m['nome']}: {d['chanceCasa']} para {e['chanceCasa']}"); s = sum(x['media']['pts'] or 0 for x in d['casa'] if x['min']); ok('Pontos dos atletas somam o placar previsto', abs(s - d['ptsCasa']) < .5, s)
    v = await api(pg, U, 'avaliar'); q = {k: {x['nome']: x for x in v[k]} for k in ('validacao', 'teste', 'atual')}; r = next(n for n in q['teste'] if n.startswith('Ref'))
    ok('Modelo em uso supera a referência nos três períodos', all(q[k][v['escolhido']]['logloss'] < q[k][r]['logloss'] for k in q), {k: (q[k][v['escolhido']]['logloss'], q[k][r]['logloss']) for k in q})
    j = next(x for x in await api(pg, U, 'jogos?ano=2026&fase=TODAS') if not x['final']); await ir(pg, U, f"previsoes/{j['id']}"); await pg.wait_for_selector("#conteudo th[data-k='valor']", timeout=60000); ok('Pré-jogo mostra o valor dos atletas', 'Valor' in await pg.inner_text('#conteudo')); await ir(pg, U, 'laboratorio'); ok('Laboratório mostra a temporada em curso', 'Temporada em curso' in await pg.inner_text('#conteudo'))

async def t_franquia(pg, U):
    await ir(pg, U, 'studio/franquia'); await pg.get_by_label('Sua equipe').select_option(label='Chicago Bulls'); await pg.get_by_role('button', name='Criar franquia').click(); await pg.locator('dialog input').fill('Teste'); await pg.locator('dialog button.p').click(); await pg.wait_for_selector('text=Jogar 10 rodadas')
    await pg.get_by_role('button', name='Jogar 10 rodadas').click(); await pg.wait_for_selector('text=rodada 10 de'); u = pg.url.split('u=')[1]; d = await api(pg, U, 'franquias/' + u); await pg.reload(); await pg.wait_for_selector('text=rodada 10 de'); ok('Franquia: reabrir conserva o estado', (await api(pg, U, 'franquias/' + u)) == d)
    await pg.get_by_role('button', name='Até os playoffs').click(); await pg.wait_for_selector('text=1.230 V, 1.230 D', timeout=30000); d = await api(pg, U, 'franquias/' + u); ok('Franquia: 1.230 vitórias, 1.230 derrotas e 82 jogos por equipe', sum(t['v'] for t in d['times']) == 1230 and all(t['v'] + t['d'] == 82 for t in d['times']))
    ok('Franquia: 16 classificados pela campanha', len({s['a'] for s in d['series']} | {s['b'] for s in d['series']}) == 16)
    for _ in range(5):
        if await pg.get_by_role('button', name='Jogar próxima fase').count() == 0: break
        await pg.get_by_role('button', name='Jogar próxima fase').click(); await pg.wait_for_timeout(500)
    await pg.get_by_role('button', name='Escolher').first.click(); await pg.wait_for_timeout(700); d = await api(pg, U, 'franquias/' + u); ok('Franquia: campeão no histórico e nova temporada', len(d['historico']) == 1 and d['ano'] == d['anoIni'] + 1 and d['fase'] == 'regular', d['historico'][0]['time'])
    await pg.get_by_role('button', name='Troca', exact=True).click(); c = pg.locator('#conteudo ul.lista'); await c.nth(0).locator('input').last.check(); await c.nth(1).locator('input').last.check(); await pg.get_by_role('button', name='Propor troca').click(); await pg.wait_for_timeout(700); n = await api(pg, U, 'franquias/' + u); av = await pg.locator('#avisos .falha').all_inner_texts(); ok('Franquia: proposta de troca aceita ou recusada com motivo', (n != d) != bool(av), av or 'aceita')
    r = await api(pg, U, 'equipe/1610612741?ano=2026'); ok('Franquia não altera os dados reais', all(not x.get('ficticio') for x in r['elenco']))

async def t_caderno(pg, U):
    await ir(pg, U, 'studio/caderno'); cel = pg.locator('.cel'); await cel.nth(1).get_by_role('button', name='Executar').click(); await cel.nth(1).locator('table tbody tr').first.wait_for(timeout=20000); ok('SQL executado', await cel.nth(1).locator('tbody tr').count() == 10)
    await cel.nth(2).get_by_role('button', name='Executar').click(); await cel.nth(2).locator('table tbody tr').first.wait_for(timeout=60000); ok('Python isolado executado com os dados do recorte', await cel.nth(2).locator('tbody tr').count() == 10)
    tx = cel.nth(2).locator('textarea'); await tx.fill("import js\nr=[]\nfor f in ('fetch','XMLHttpRequest','WebSocket'):\n    try:\n        getattr(js,f)('http://127.0.0.1/'); r.append(f)\n    except Exception as e: pass\nr"); await cel.nth(2).get_by_role('button', name='Executar').click(); await cel.nth(2).locator('pre').first.wait_for(); ok('Python sem acesso à rede', '[]' in await cel.nth(2).locator('pre').first.inner_text())
    await pg.get_by_label('Limite do Python').fill('2'); await pg.keyboard.press('Tab'); await tx.fill('while True: pass'); await cel.nth(2).get_by_role('button', name='Executar').click(); await pg.wait_for_selector('text=O limite de 2 segundos', timeout=20000); ok('Python interrompido pelo limite de tempo', True)
    await pg.get_by_label('Limite do Python').fill('60'); await pg.keyboard.press('Tab'); await cel.nth(2).get_by_role('button', name='Executar').click(); await pg.wait_for_timeout(1500); await cel.nth(2).get_by_role('button', name='Cancelar').click(); await pg.wait_for_selector('text=Execução cancelada', timeout=5000); ok('Python cancelado pelo usuário', True)
    q = cel.nth(1).locator('textarea')
    for s in ("DELETE FROM jogos", "COPY jogos TO '/tmp/x.csv'", "SELECT * FROM read_csv('/etc/passwd')", "ATTACH '/tmp/x.db'"):
        await q.fill(s); await cel.nth(1).get_by_role('button', name='Executar').click(); await cel.nth(1).locator('.erro').wait_for(timeout=15000); ok('SQL recusa: ' + s[:24], True); await cel.nth(1).get_by_role('button', name='Executar').is_enabled()
    await q.fill("SELECT 31.9 AS a, 0.6125 AS b, 25.46666 AS c, 7 AS d UNION ALL SELECT 28.5, 0.5, 12, 8 ORDER BY d"); await cel.nth(1).get_by_role('button', name='Executar').click(); await cel.nth(1).locator('table').wait_for(); v = await cel.nth(1).locator('tbody tr').first.locator('td').all_inner_texts(); ok('SQL mostra só as casas decimais necessárias', v == ['31,9', '0,613', '25,47', '7'], v)
    await tx.fill("print('oi')"); await cel.nth(2).get_by_role('button', name='Executar').click(); await cel.nth(2).locator('pre').first.wait_for(); v = await cel.nth(2).locator('pre').all_inner_texts(); ok('Python com print mostra só o print', [x.strip() for x in v] == ['oi'], v)
    await tx.fill('import sys\nsys.setrecursionlimit(10**9)\ndef f(n): return f(n+1)\nf(0)'); await cel.nth(2).get_by_role('button', name='Executar').click(); await cel.nth(2).locator('text=O Python parou por uma falha interna').wait_for(timeout=60000); await tx.fill("print('de volta')"); await cel.nth(2).get_by_role('button', name='Executar').click(); await cel.nth(2).locator('pre:text("de volta")').wait_for(timeout=60000); ok('Falha fatal no Python é explicada e a próxima execução funciona', True)
    await q.fill('SELECT 1 AS um'); await cel.nth(1).get_by_role('button', name='Executar').click(); await cel.nth(1).locator('table').wait_for(); await tx.fill('6*7')
    async def exp(r): await pg.get_by_role('button', name=re.compile('^Caderno')).click(); return await baixa(pg, lambda: pg.get_by_role('menuitem', name=r).click())
    n, x = await exp('Exportar Jupyter Notebook'); j = json.loads(x); ok('Caderno em Jupyter', j['nbformat'] == 4 and len(j['cells']) == 3, n); n, h = await exp('Exportar HTML interativo'); ok('Caderno em HTML autônomo', b'127.0.0.1' not in h and b'<table' in h, n)
    j['cells'].append({'cell_type': 'code', 'source': ["raise SystemExit('nao rodar')"], 'metadata': {}, 'outputs': []}); await pg.get_by_role('button', name=re.compile('^Caderno')).click()
    async with pg.expect_file_chooser() as fc: await pg.get_by_role('menuitem', name='Importar JSON ou Jupyter').click()
    await (await fc.value).set_files({'name': 'de-fora.ipynb', 'mimeType': 'application/json', 'buffer': json.dumps(j).encode()}); await pg.get_by_role('button', name='Descartar').click(); await espera(pg, "document.querySelectorAll('.cel').length===4"); ok('Importar não executa código', await pg.locator('.cel table, .cel pre').count() == 0)
    await pg.get_by_role('button', name='Salvar caderno').click(); await pg.locator('dialog button.p').click(); await pg.wait_for_timeout(500); await pg.get_by_role('button', name='Salvar caderno').click(); await pg.locator('dialog button.p').click(); await pg.wait_for_timeout(500); ok('Caderno salvo com versão anterior', len((await api(pg, U, 'doc/cadernos'))[0]['dados']['versoes']) == 1)

FAZ = """async()=>{const c=document.createElement('canvas');c.width=640;c.height=360;const g=c.getContext('2d'),s=c.captureStream(30),r=new MediaRecorder(s,{mimeType:'video/webm;codecs=vp8'}),p=[];r.ondataavailable=e=>p.push(e.data);let t0=performance.now(),vivo=true;
const f=()=>{const t=(performance.now()-t0)/1000;g.fillStyle='#caa472';g.fillRect(0,0,640,360);for(let i=0;i<40;i++){g.fillStyle=`hsl(${i*47%360} 40% ${30+i}%)`;g.fillRect(i*97%640,i*53%360,26,18)}g.fillStyle='#fff';g.beginPath();g.arc(100+90*t,180,16,0,7);g.fill();g.fillStyle='#102';g.beginPath();g.arc(104+90*t,176,7,0,7);g.fill();vivo&&requestAnimationFrame(f)};f();r.start(200);await new Promise(r=>setTimeout(r,4000));r.stop();await new Promise(x=>r.onstop=x);vivo=false;const b=new Uint8Array(await new Blob(p).arrayBuffer());let z='';for(let i=0;i<b.length;i+=8192)z+=String.fromCharCode(...b.subarray(i,i+8192));return btoa(z)}"""
async def t_video(pg, U):
    import base64
    await ir(pg, U, 'studio/video'); v = base64.b64decode(await pg.evaluate(FAZ))
    for i in (0, 1):
        async with pg.expect_file_chooser() as fc: await pg.get_by_role('button', name='Abrir vídeo').nth(i).click()
        await (await fc.value).set_files({'name': f'lance{i}.webm', 'mimeType': 'video/webm', 'buffer': v}); await espera(pg, f"document.querySelectorAll('video')[{i}].videoWidth===640&&document.querySelectorAll('canvas')[{i}].width===640&&document.querySelectorAll('video')[{i}].currentTime===0")
    ok('Vídeo: dois arquivos locais abertos', True); await pg.get_by_label('Deslocamento em segundos').fill('0.5'); await pg.keyboard.press('Tab'); await pg.get_by_role('button', name='Reproduzir ou pausar').click(); await pg.wait_for_timeout(1500); d = await pg.evaluate("(()=>{const v=document.querySelectorAll('video');return v[1].currentTime-v[0].currentTime})()"); await pg.get_by_role('button', name='Reproduzir ou pausar').click(); ok('Vídeo: sincronizados com deslocamento de 0,5 s', abs(d - .5) < .2, round(d, 3))
    await pg.evaluate("document.querySelectorAll('video')[0].currentTime=0.5"); await pg.wait_for_timeout(500); bx = await pg.locator('.video canvas').first.bounding_box(); k = bx['width'] / 640; alt = (bx['height'] - 360 * k) / 2
    x0 = await pg.evaluate("(()=>{const v=document.querySelector('video'),c=document.createElement('canvas');c.width=640;c.height=360;const g=c.getContext('2d');g.drawImage(v,0,0);const d=g.getImageData(0,165,640,30).data;let s=0,n=0;for(let i=0;i<d.length;i+=4)if(d[i]>245&&d[i+1]>245&&d[i+2]>245){s+=(i/4)%640;n++}return s/n})()")
    await pg.get_by_role('radio', name='Ponto').or_(pg.get_by_role('button', name='Ponto', exact=True)).first.click(); await pg.mouse.click(bx['x'] + x0 * k, bx['y'] + alt + 180 * k); await pg.get_by_role('button', name='Acompanhar ponto').click(); await pg.wait_for_selector('text=pixels percorridos', timeout=60000); s = await pg.inner_text('p:has-text("pixels percorridos")'); m = re.search(r'(\d+) posições em ([\d,]+) s, cerca de ([\d.]+) pixels', s); v0 = float(m[3].replace('.', '')) / float(m[2].replace(',', '.')); ok('Vídeo: ponto acompanhado perto dos 90 px/s do vídeo sintético', 80 < v0 < 105 and float(m[2].replace(',', '.')) > 2, f'{v0:.0f} px/s')
    await pg.get_by_role('radio', name='Seta').or_(pg.get_by_role('button', name='Seta', exact=True)).first.click(); await pg.mouse.move(bx['x'] + 60, bx['y'] + 80); await pg.mouse.down(); await pg.mouse.move(bx['x'] + 200, bx['y'] + 120); await pg.mouse.up()
    await pg.get_by_role('button', name='Marcar evento').click(); await pg.locator('dialog button.p').click(); await pg.wait_for_selector('#conteudo table'); ok('Vídeo: marcação associada a evento', True)
    await pg.get_by_role('button', name='Exportar trecho').first.click(); i = pg.locator('dialog input'); await i.nth(0).fill('0.5'); await i.nth(1).fill('2'); n, x = await baixa(pg, lambda: pg.locator('dialog button.p').click()); ok('Vídeo: trecho exportado', len(x) > 5000 and (x[4:8] == b'ftyp' or x[:4] == b'\x1aE\xdf\xa3'), f'{n}, {len(x) // 1024} KB')
    await pg.get_by_role('button', name='Salvar sessão').click(); await pg.locator('dialog button.p').click(); await pg.wait_for_timeout(500); ok('Vídeo: sessão salva', len((await api(pg, U, 'doc/marcacoes'))[0]['dados']['marcs']) == 1)

async def t_teclado(pg, U):
    await ir(pg, U, 'inicio'); await pg.keyboard.press('Control+k'); ok('Ctrl+K foca a busca', await pg.evaluate("document.activeElement.id") == 'busca-global'); await pg.keyboard.type('jokic'); await pg.wait_for_timeout(900); await pg.keyboard.press('ArrowDown'); await pg.keyboard.press('Enter'); await pg.wait_for_timeout(900); ok('Busca sem acento abre o atleta pelo teclado', '/jogador/203999' in pg.url, pg.url.split('#')[1])
    await pg.keyboard.press('Escape'); await pg.evaluate('document.activeElement.blur()'); await pg.keyboard.press('Alt+j'); await pg.wait_for_timeout(500); ok('Alt+J abre o Studio', 'studio/boletim' in pg.url); w = await pg.evaluate("document.querySelector('#lateral').offsetWidth"); await pg.keyboard.press('Alt+b'); await pg.wait_for_timeout(400); ok('Alt+B recolhe o menu', await pg.evaluate("document.querySelector('#lateral').offsetWidth") < w); await pg.keyboard.press('Alt+b')
    await pg.goto(U + '#/estatisticas'); await pg.wait_for_selector('table'); await pg.evaluate("document.body.focus()"); n = 0; semf = []
    for _ in range(30):
        await pg.keyboard.press('Tab'); s = await pg.evaluate("(()=>{const e=document.activeElement;if(!e||e===document.body||e.tabIndex<0)return null;const s=getComputedStyle(e);return [e.tagName+' '+((e.getAttribute('aria-label')||e.textContent||'')+' '+e.type+' '+e.className+' '+s.outlineStyle).slice(0,90),s.outlineStyle!=='none'||s.boxShadow!=='none']})()"); n += bool(s); s and not s[1] and semf.append(s[0])
    ok('Navegação por Tab com foco visível', n > 25 and not semf, semf[:3] or n)

async def t_intervalo(pg, U):
    await ir(pg, U, 'jogo/0022600247'); d = await api(pg, U, 'jogo/0022600247?ano=2026'); fx = pg.locator('.fixo'); await fx.locator('select').select_option('3'); await pg.wait_for_timeout(300); await fx.get_by_label('De', exact=True).fill('8:00'); await fx.get_by_label('Até', exact=True).fill('3:00'); await pg.get_by_role('button', name='Aplicar intervalo').click(); await pg.wait_for_timeout(600)
    na = lambda v: [x for x in v if x['per'] == 3 and 180 <= x['rel'] <= 480]; ar, la = na(d['arremessos']), na(d['lances']); tx = await pg.inner_text('#conteudo'); g = lambda r: int(re.search(re.escape(r) + r'\s+(\d+)', tx)[1])
    ok('Intervalo de 8:00 a 3:00 do 3º quarto filtra arremessos e lances', g('Arremessos no trecho') == len(ar) and g('Lances no trecho') == len(la), (len(ar), len(la)))
    feitas = [int(x) for x in re.findall(r': (\d+) de \d+ \(', tx)]; ok('Mapa do intervalo traz os mesmos arremessos', sum(feitas[:2]) == sum(a['made'] for a in ar), feitas[:2])
async def t_zonas(pg, U):
    await ir(pg, U, 'studio/zonas?j=203999'); q = pg.locator('svg.qd'); await q.first.wait_for(); ok('Zonas: duas temporadas lado a lado', await q.count() == 2); b = await q.first.bounding_box(); await pg.mouse.move(b['x'] + b['width'] * .4, b['y'] + b['height'] * .6); await pg.mouse.down(); await pg.mouse.move(b['x'] + b['width'] * .65, b['y'] + b['height'] * .95, steps=5); await pg.mouse.up(); await pg.wait_for_timeout(1500)
    n = await pg.locator('#conteudo table').first.locator('tbody tr').all_inner_texts(); ok('Zonas: o retângulo vale para as duas temporadas', len(n) >= 2 and '2026–27' in n[0] + n[1] and '2025–26' in n[0] + n[1] and '502' not in n[0].split('\t'), n[:2])
async def t_filtros(pg, U):
    await ir(pg, U, 'estatisticas'); await pg.select_option('select[aria-label=Período]', 'u10'); await pg.wait_for_timeout(1500); await pg.get_by_role('button', name=re.compile('^Filtros')).click(); await pg.get_by_role('menuitem', name=re.compile('Salvar')).click(); await pg.locator('dialog input').fill('Dez jogos'); await pg.locator('dialog button.p').click(); await pg.wait_for_timeout(400); await pg.select_option('select[aria-label=Período]', 'tudo'); await pg.wait_for_timeout(1200)
    await pg.get_by_role('button', name=re.compile('^Filtros')).click(); await pg.get_by_role('menuitem', name='Abrir combinações salvas').click(); await pg.locator('dialog').get_by_role('button', name='Dez jogos').click(); await pg.wait_for_timeout(1500); ok('Combinação de filtros salva e reaplicada', await pg.input_value('select[aria-label=Período]') == 'u10'); await pg.reload(); await pg.wait_for_selector('table'); ok('Filtros continuam depois de reabrir', await pg.input_value('select[aria-label=Período]') == 'u10')

async def t_acabamento(pg, U):
    await ir(pg, U, 'inicio'); js = await api(pg, U, 'previsoes?ano=2026'); ok('Chances dos próximos jogos entre 0 e 100', len(js) > 5 and all(0 < x['casa'] < 100 for x in js.values()), len(js))
    i = next(iter(js)); p = await api(pg, U, f'prever/{i}?ano=2026'); ok('Cartão e página do jogo mostram a mesma chance', p['chanceCasa'] == js[i]['casa'] and p['ptsCasa'] == js[i]['pc'], (p['chanceCasa'], js[i]))
    await ir(pg, U, 'previsoes'); await pg.wait_for_selector('.jg .chance', timeout=60000); await pg.wait_for_timeout(500); await pg.wait_for_selector('.jg .chance'); v = await pg.evaluate("[...document.querySelectorAll('.jg')].map(e=>[...e.querySelectorAll('.chance')].map(x=>parseInt(x.textContent))).filter(x=>x.length)"); ok('As chances de cada cartão somam 100%', v and all(sum(x) == 100 for x in v), v[:4])
    for r in 'studio/boletim studio/eras studio/franquia classificacao equipes estatisticas arremessos formacoes laboratorio'.split(): await ir(pg, U, r)
    vis = "s=>{const e=document.querySelector(s),p=e.closest('#abas,#lateral').getBoundingClientRect(),r=e.getBoundingClientRect();return r.left>=p.left-1&&r.right<=p.right+1&&r.top>=p.top-1&&r.bottom<=p.bottom+1}"
    ok('Aba atual visível com nove abas', await pg.evaluate(vis, '#abas [data-at]')); ok('Item atual visível no menu', await pg.evaluate(vis, '#lateral [aria-current]')); ok('Seções do Studio recolhidas fora dele', await pg.locator('#sub-studio').is_hidden())
    await ir(pg, U, 'studio/integracoes'); ok('Seções do Studio abertas dentro dele', await pg.locator('#sub-studio').is_visible() and await pg.evaluate(vis, '#lateral [aria-current]'))
    await ir(pg, U, 'studio/eras'); await pg.wait_for_selector('svg.gr text', timeout=60000); t = await pg.evaluate("[...document.querySelectorAll('svg.gr text')].map(e=>e.textContent)"); ok('Eixo de temporadas sem ponto de milhar', '2010' in t and '2.010' not in t)
    await ir(pg, U, 'painel'); await pg.get_by_label('Acompanhar atleta').fill('jokic'); await pg.locator('.sug button').first.click(); await pg.wait_for_selector("#conteudo td a:has-text('Jokić')", timeout=30000); ok('Favorito incluído pelo próprio painel', True)
    await pg.evaluate(r"dispatchEvent(new ErrorEvent('error',{message:'falha de teste C:\\Users\\Fulano\\x'}))"); await pg.wait_for_timeout(400); d = (await api(pg, U, 'diagnostico'))['texto']; tok = U.split('/')[3]
    ok('Diagnóstico tem versão, temporadas e falhas da interface', 'Quadra NBA 1' in d and '2026–27: dados até' in d and 'falha de teste' in d, d[-200:]); ok('Diagnóstico sem usuário nem prefixo da sessão', 'Fulano' not in d and tok not in d)
    await ir(pg, U, 'sobre'); await pg.get_by_role('button', name='Ver registro de diagnóstico').click(); await pg.wait_for_selector('dialog pre'); ok('Sobre mostra o diagnóstico antes de salvar', 'Quadra NBA 1' in await pg.inner_text('dialog pre'))

async def t_salvar(pg, U):
    # como na janela do aplicativo: o programa grava em Downloads e só então avisa
    await ir(pg, U, 'jogadas?v=mov'); await espera(pg, "document.querySelectorAll('#conteudo tbody tr').length>20", timeout=60000)
    l = (await api(pg, U, 'avancado?ano=2025&tabela=transacoes'))['linhas']; en = [x['texto'] for x in l if not x.get('pt')]
    ok('Movimentações da base em português', len(l) > 100 and not en, (len(l), en[:2])); ok('Texto original na dica', (await pg.locator('#conteudo tbody [title^="Texto original"]').count()) > 0)
    async def csv():
        await pg.get_by_role('button', name='Tabela').first.click(); await pg.get_by_text('Baixar CSV').click(); await pg.wait_for_selector('#avisos .salvo'); t = await pg.locator('#avisos .salvo b').last.inner_text(); await pg.evaluate("document.querySelector('#avisos').replaceChildren()"); return t
    a = await csv(); b = await csv(); ex = [x.name for x in Path(U_PASTA['t_salvar']).glob('*.csv')]
    ok('Aviso cita arquivos que existem, sem substituir o primeiro', sorted([a, b]) == sorted(ex) and a != b and b.endswith(' (2).csv'), (a, b, ex))
    x = Path(U_PASTA['t_salvar'], a).read_text('utf-8-sig'); ok('CSV salvo com a tradução', ('Dispensou' in x or 'Assinou' in x) and not re.search(r';([A-Z]{3})\1;', x), x[:80])
    r = await pg.evaluate("async u=>{const f=(c,b)=>fetch(u+'api/'+c,{method:'POST',headers:{'X-Quadra':'1'},body:b}).then(async r=>[r.status,(await r.json()).erro]);return[await f('arquivos?nome=x.exe','a'),await f('arquivos/mostrar',JSON.stringify({caminho:'/etc/passwd'}))]}", U)
    ok('Recusa formato estranho e caminho de fora', [y[0] for y in r] == [400, 400], r)
    await pg.evaluate("async()=>{const m=await import('./js/pg_dados.js');window.__c=e=>{const d=m.cartaoServico({temServico:true,servico:!!e,estadoServico:e||{}},()=>()=>{});return[d.innerText||d.textContent,[...d.querySelectorAll('button')].map(b=>b.textContent)]}}")
    v = [await pg.evaluate('e=>window.__c(e)', e) for e in (None, {'caminho': 'C:\\A\\QuadraNBA.exe', 'aqui': True, 'existe': True}, {'caminho': 'C:\\B\\QuadraNBA.exe', 'aqui': False, 'existe': True}, {'caminho': '', 'aqui': False, 'existe': False}, {'caminho': 'C:\\A', 'aqui': True, 'existe': True, 'trocando': True})]
    ok('Serviço mostra a cópia e oferece a troca só quando precisa', [x[1] for x in v] == [['Ligar serviço'], ['Desligar serviço'], ['Usar esta cópia', 'Desligar serviço'], ['Usar esta cópia', 'Desligar serviço'], []] and 'C:\\A' in v[1][0] and 'Não apague' in v[2][0], [x[1] for x in v])

async def t_pessoal(pg, U):
    await ir(pg, U, 'ajustes'); b = pg.locator('.bloco', has_text='Computador e celular'); await b.get_by_role('button', name='Gerar arquivo').click(); await pg.wait_for_selector('#avisos .salvo'); n = await pg.locator('#avisos .salvo b').last.inner_text()
    f = Path(U_PASTA['t_pessoal'], n); ok('Arquivo para outro aparelho é um banco SQLite', n.endswith('.quadra') and f.read_bytes()[:15] == b'SQLite format 3', n)
    async def abrir(c):
        async with pg.expect_file_chooser() as e: await b.get_by_role('button', name='Abrir arquivo').click()
        await (await e.value).set_files(c); await pg.locator('dialog[open]').get_by_role('button', name='Trocar').click()
    await abrir(f); await pg.wait_for_selector('dialog[open] h2:has-text("Reabrir o Quadra NBA")'); ok('Arquivo do outro aparelho aceito e pronto para reabrir', 'conferido' in await pg.locator('dialog[open]').inner_text())
    await pg.locator('dialog[open]').get_by_role('button', name='Depois').click(); r = f.with_name('ruim.quadra'); r.write_text('isto não é um banco'); await abrir(r); await pg.wait_for_selector('#avisos :text("não é um banco pessoal")'); ok('Arquivo estranho é recusado com explicação', True)

async def t_celular(pg, U):
    await pg.set_viewport_size({'width': 390, 'height': 844}); await ir(pg, U, 'inicio'); g = "document.body.dataset.gaveta||''"
    ok('Celular: menu começa fechado e fora do foco', await pg.evaluate("getComputedStyle(document.querySelector('#lateral')).visibility==='hidden'&&document.querySelector('#lateral').inert"))
    await pg.locator('#baixo button').click(); await pg.wait_for_timeout(300); ok('Celular: menu abre com foco dentro', await pg.evaluate("document.querySelector('#lateral').contains(document.activeElement)&&document.querySelector('#conteudo').inert"))
    await pg.locator('#lateral a', has_text='Classificação').click(); await pg.wait_for_selector('h1:has-text("Classificação")'); ok('Celular: escolher uma página fecha o menu', await pg.evaluate(g) == '')
    await pg.locator('#bt-recorte').click(); await pg.locator('#recorte select').nth(1).select_option('PO'); await pg.wait_for_timeout(500); a = await pg.evaluate(g); v = await pg.evaluate('quadraVoltar()')
    ok('Celular: recorte continua aberto depois da escolha e o Voltar fecha', a == 'recorte' and v and await pg.evaluate(g) == '' and await pg.evaluate("document.querySelector('#bt-recorte').classList.contains('on')")); await pg.evaluate('quadraVoltar()'); await espera(pg, "/inicio/.test(location.hash)"); ok('Celular: Voltar sem nada aberto volta uma tela e, no início, sai', not await pg.evaluate('quadraVoltar()'))
    await pg.evaluate("location.hash='#/sobre'"); await pg.get_by_role('button', name='Ver registro de diagnóstico').click(); await pg.wait_for_selector('dialog[open]'); ok('Celular: Voltar fecha a janela aberta', await pg.evaluate('quadraVoltar()') and not await pg.locator('dialog[open]').count())
    await ir(pg, U, 'estatisticas?ano=2025'); await pg.locator('#bt-recorte').click(); await pg.locator('#recorte select').nth(1).select_option('RS'); await pg.evaluate('quadraVoltar()'); await espera(pg, "document.querySelectorAll('#conteudo tbody tr').length>20"); x = await pg.evaluate("(()=>{const r=document.querySelector('.rol');r.scrollLeft=400;return document.querySelector('tbody .fx').getBoundingClientRect().left-r.getBoundingClientRect().left})()"); ok('Celular: nome do atleta fica preso ao rolar a tabela', 0 <= x < 4, x)
    p = await pg.evaluate("[...document.querySelectorAll('#baixo a,#baixo button,#topo>.bt,#conteudo .bt')].filter(e=>e.offsetParent&&e.getBoundingClientRect().height<40).map(e=>e.textContent)"); ok('Celular: botões com altura para o toque', not p, p[:5] or '')
    await pg.set_viewport_size({'width': 1440, 'height': 900}); await pg.wait_for_timeout(200); ok('Voltar ao computador mostra o menu lateral', await pg.evaluate("!document.querySelector('#lateral').inert&&getComputedStyle(document.querySelector('#lateral')).visibility==='visible'&&getComputedStyle(document.querySelector('#baixo')).display==='none'"))

ROTAS = 'inicio painel sobre aovivo calendario classificacao equipes estatisticas confrontos historico arremessos formacoes defesa jogadas jogadas?v=rastreio jogadas?v=esforco jogadas?v=mov jogador/203999?aba=jogadas lesoes previsoes simulacao laboratorio graficos relatorios tarefas ajustes jogador/203999 equipe/1610612741 jogo/0022600247'.split() + ['studio/' + s for s in 'boletim perfis trajetorias zonas projecoes plano rotacao tecnicos arbitragem propostas draft recordes premios eras franquia video perguntar caderno integracoes'.split()]
async def larguras(pg, U, rotas):
    ruim, err, vazias = [], [], []
    for r in rotas:
        await pg.set_viewport_size({'width': 1440, 'height': 900}); await pg.goto(U + '#/' + r); await pg.wait_for_timeout(350); await espera(pg, "!document.querySelector('.carga')", timeout=60000)
        if r != 'aovivo' and await pg.locator('#conteudo .erro').count():  # aovivo depende da rede e tem teste próprio
            err.append(r + ': ' + (await pg.locator('#conteudo .erro').first.inner_text())[:80])
        if len(await pg.inner_text('#conteudo')) < 40: vazias.append(r)
        for w, a in ((1920, 800), (1280, 800), (1024, 800), (820, 800), (640, 800), (412, 800), (360, 800), (869, 412), (667, 375)):
            await pg.set_viewport_size({'width': w, 'height': a}); await pg.wait_for_timeout(110); s = await pg.evaluate(f"Math.max({ALVO}.scrollWidth-{ALVO}.clientWidth,document.documentElement.scrollWidth-innerWidth)")
            if s > 1: ruim.append(f'{r}@{w}x{a}:{s}')
    ok(f'{len(rotas)} telas sem mensagem de erro', not err and not vazias, err or vazias or ''); ok(f'{len(rotas)} telas sem rolagem horizontal de 360 a 1920 px, em pé e deitado', not ruim, ruim[:6] or '')
async def t_larguras1(pg, U): await larguras(pg, U, ROTAS[::3])
async def t_larguras2(pg, U): await larguras(pg, U, ROTAS[1::3])
async def t_larguras3(pg, U): await larguras(pg, U, ROTAS[2::3])

CONTR = """()=>{const L=c=>{const a=c.match(/[\\d.]+/g).map(Number).slice(0,3).map(v=>(v/=255)<=.03928?v/12.92:((v+.055)/1.055)**2.4);return .2126*a[0]+.7152*a[1]+.0722*a[2]},out=[];const F=e=>{for(;e;e=e.parentElement){const b=getComputedStyle(e).backgroundColor;if(!/, 0\\)|transparent/.test(b))return b}return 'rgb(255,255,255)'};
for(const e of document.querySelectorAll('#corpo *,#lateral *')){if(!e.childNodes.length||![...e.childNodes].some(n=>n.nodeType===3&&n.textContent.trim())||!e.offsetParent||e.closest('svg,.logo,.foto,[disabled],option'))continue;const s=getComputedStyle(e);const a=L(s.color),b=L(F(e)),r=(Math.max(a,b)+.05)/(Math.min(a,b)+.05);if(r<(parseFloat(s.fontSize)>=24?3:4.5)&&+s.opacity===1)out.push([e.textContent.trim().slice(0,24),e.className,+r.toFixed(2)])}return out.slice(0,6)}"""
async def t_temas(pg, U):
    for tema in ('claro', 'escuro'):
        ruins = {}
        for r in ('inicio', 'jogador/203999', 'estatisticas', 'studio/perfis', 'graficos', 'jogo/0022600247', 'ajustes', 'lesoes'):
            await ir(pg, U, r); await pg.evaluate(f"document.documentElement.dataset.tema='{tema}'"); await pg.wait_for_timeout(300); x = await pg.evaluate(CONTR)
            if x: ruins[r] = x[:3]
        ok(f'Contraste de texto no tema {tema}', not ruins, ruins or '')

async def t_rede_fora(pg, U):
    await ir(pg, U, 'aovivo'); s = await pg.inner_text('#conteudo'); ok('Fonte ao vivo indisponível mostra motivo e mantém o restante', ('indispon' in s.lower() or 'tentar' in s.lower() or 'não respondeu' in s.lower()) and len(s) > 80, s[:120].replace('\n', ' '))
    await ir(pg, U, 'classificacao'); await pg.wait_for_selector('#conteudo table tbody tr', timeout=60000); ok('Consulta local segue funcionando sem rede', await pg.locator('#conteudo table tbody tr').count() >= 30)
    await ir(pg, U, 'tarefas'); await pg.locator('tr:has-text("2025–26")').last.get_by_role('button', name='Atualizar').click(); await pg.wait_for_selector('[role=status]:has-text("Baixando")'); await pg.wait_for_selector('[role=status] .ruim', timeout=30000)
    t = await pg.locator('[role=status] .ruim').inner_text(); ok('Sem internet, a temporada pedida explica a falha em uma frase', 'conexão com github.com falhou' in t and 'http' not in t, t); await pg.wait_for_selector('td:has-text("Temporada pedida")', timeout=12000)

async def t_coleta(pg, U):  # a base deste teste tem só as duas temporadas mais novas; a rede é simulada
    pedidos = []
    async def baixar(r):
        pedidos.append(r.request.url.split('/')[-2]); await asyncio.sleep(1.2); await r.fulfill(json={'registros': 10, 'mensagem': 'ok'} if len(pedidos) < 3 else {'erro': 'A temporada não foi baixada: sem conexão com a internet'}, status=200 if len(pedidos) < 3 else 400)
    await pg.route('**/api/temporadas/*/baixar', baixar); await ir(pg, U, 'tarefas'); b = pg.locator('button:has-text("que faltam")'); await b.wait_for(); n = int((await b.inner_text()).split()[2])
    ok('Com temporadas faltando, a lista delas vem primeiro na página', await pg.evaluate("document.querySelector('.pag > .bloco h2').innerText") == 'Temporadas instaladas' and n == 29, n)
    await b.click(); await pg.locator('dialog[open]').get_by_role('button', name='Baixar').click(); await pg.wait_for_selector('[role=status] :text(", 1 de 29")'); await pg.evaluate("location.hash='#/classificacao'"); await pg.wait_for_selector('#conteudo table'); await pg.evaluate("location.hash='#/tarefas'"); await pg.wait_for_selector('[role=status] button:has-text("Parar")')
    ok('A coleta continua ao trocar de tela', True); await pg.wait_for_selector('[role=status] .ruim', timeout=15000); ok('A fila segue a ordem e para na primeira falha, com o motivo', pedidos == ['2024', '2023', '2022'], pedidos)
    pedidos.clear(); await pg.evaluate("document.querySelector('#topo')"); await pg.locator('#recorte select').first.select_option('2010'); await pg.goto(U + '#/classificacao'); await pg.wait_for_selector('.falta-temporada'); ok('Temporada ausente oferece o download na própria tela', '2010–11 não está neste computador' in await pg.inner_text('#conteudo'))
    await pg.get_by_role('button', name='Baixar 2010–11').click(); await pg.get_by_role('button', name='Parar').click(); await pg.wait_for_selector(':text("Coleta interrompida")'); await pg.get_by_role('button', name='Ver 2025–26').click(); await pg.wait_for_selector('#conteudo table'); await ir(pg, U, 'studio/recordes', '#conteudo h1:text("Recordes")'); ok('Sem os resumos, os recordes dizem o que cobrem', 'Só 1 das 30 temporadas' in await pg.inner_text('#conteudo'), (await pg.inner_text('#conteudo'))[:200]); await ir(pg, U, 'classificacao'); ok('Parar e voltar a uma temporada instalada', pedidos == ['2010'], pedidos)

async def t_rotacao(pg, U):
    linhas = lambda: pg.evaluate("[...document.querySelectorAll('.blocos[role=table] > span:not(.fraco)')].map(e => e.innerText).filter(Boolean)")
    for t in range(1, 8):  # primeira equipe com alguém fora no boletim
        await ir(pg, U, 'studio/rotacao'); await pg.locator('#conteudo label:has-text("Equipe") select').first.select_option(index=t); await pg.wait_for_selector('.blocos[role=table]'); await pg.wait_for_timeout(400); b = pg.locator('#conteudo p button:text-matches("^Poupar")')
        if await b.count(): break
    antes = await linhas(); fora = re.search(r'Fora no boletim mais recente: (.+?)\.?\s*(?:Poupar|$)', (await b.first.locator('xpath=..').inner_text()).replace('\n', ' '))[1].split(', '); await b.click(); await espera(pg, "document.querySelectorAll('input[aria-label^=Poupar]:checked').length > 0"); await pg.wait_for_timeout(600); depois = await linhas()
    ok('Rotação: dez atletas e quem está fora no boletim é poupado', len(antes) == 10 and len(depois) == 10 and not set(fora) & set(depois), (fora, depois))
    await pg.get_by_label('Atletas na rotação').fill('8'); await pg.keyboard.press('Tab'); await espera(pg, "document.querySelectorAll('.blocos[role=table] > b').length === 8"); ok('Rotação: tamanho escolhido', len(await linhas()) == 8, await linhas())

async def t_lesoes(pg, U):
    await ir(pg, U, 'lesoes'); await pg.wait_for_selector('#conteudo .rol tbody tr'); d = (await api(pg, U, 'lesoes?ano=2026&fase=REGULAR'))['linhas']; aberta = [x for x in d if x['status'] != 'Available' and not x['voltou']]; gl = [x for x in aberta if x['regiao'] == 'G League']
    cont = lambda: pg.locator('#conteudo').get_by_text(re.compile(r'^[\d.]+ linhas?$')).first.inner_text()
    antes = await cont(); await pg.get_by_label('Incluir G League').check(); await pg.wait_for_timeout(300); depois = await cont()
    ok('Lesões: G League separada das lesões', (antes, depois) == (f'{len(aberta) - len(gl)} linhas', f'{len(aberta)} linhas') and gl and not any(x['tipico'] for x in gl), (antes, depois, len(aberta), len(gl)))
    med = lambda g: next((x['tipico'] for x in d if x['grupo'].endswith(g)), None); grave, leve = med('cirurgia, fratura ou ruptura'), med('Tornozelo, entorse ou distensão')
    ok('Lesões: cirurgia e fratura com prazo próprio', grave and leve and grave > 3 * leve, (grave, leve)); ok('Lesões: dias fora e casos parecidos na tabela', bool(re.search(r'\d+ dias\s+(?:Mais de )?\d+ dias \(\d+\)', await pg.inner_text('#conteudo'))))

class Ollama(http.server.BaseHTTPRequestHandler):  # mesmo formato do Ollama 0.40, usado quando nenhum está aberto
    def log_message(self, *a): pass
    def manda(self, x, c=200): b = json.dumps(x).encode(); self.send_response(c); self.send_header('Content-Type', 'application/json'); self.send_header('Content-Length', str(len(b))); self.end_headers(); self.wfile.write(b)
    def do_GET(self): self.manda({'models': [{'name': 'nomic-embed-teste:latest', 'details': {'family': 'nomic-bert'}}, {'name': 'quadra-teste:latest', 'details': {'family': 'llama'}, 'capabilities': ['completion']}]})
    def do_POST(self): x = json.loads(self.rfile.read(int(self.headers['Content-Length']))); Ollama.pedido = x; self.manda({'choices': [{'message': {'role': 'assistant', 'content': '<think>rascunho</think>\n\nComentário de teste.'}}]})

async def t_ollama(pg, U):
    try: srv = http.server.ThreadingHTTPServer(('127.0.0.1', 11434), Ollama); threading.Thread(target=srv.serve_forever, daemon=True).start()
    except OSError: srv = None  # há um Ollama de verdade aberto
    try:
        await ir(pg, U, 'studio/perguntar?q=Top 5 em assistências'); await pg.get_by_role('button', name='Comentar com Ollama').click(); j = pg.locator('dialog[open]'); ms = await j.locator('select option').all_inner_texts()
        ok('Ollama: só modelos de conversa na lista', ms and not any('embed' in m for m in ms), ms)
        ok('Ollama: nada é enviado antes da confirmação', not srv or not hasattr(Ollama, 'pedido')); tx = await j.locator('textarea').input_value(); await j.get_by_role('button', name='Enviar este texto').click()
        await pg.wait_for_selector('#conteudo h2:has-text("Comentário gerado por IA")', timeout=60000); r = await pg.locator('#conteudo pre').inner_text(); ok('Ollama: resposta exibida, sem o rascunho do modelo', r.strip() and 'think>' not in r and (not srv or r == 'Comentário de teste.'), r[:60] + ('' if srv else ' (Ollama de verdade)'))
        if srv: ok('Ollama: vai exatamente o texto mostrado', Ollama.pedido['messages'][1]['content'] == tx and Ollama.pedido['model'] == ms[0])
        r = await api(pg, U, 'ia/enviar', {'destino': 'ollama', 'modelo': 'outro', 'texto': 'x', 'confirmado': True}); ok('Ollama: modelo que não existe é recusado', 'não está mais instalado' in json.dumps(r, ensure_ascii=False), r)
    finally: srv and srv.shutdown()

async def t_vazio(pg, U):  # primeira abertura sem nenhuma temporada, como no iPhone
    pedidos = []
    async def baixar(r): pedidos.append(r.request.url.split('/')[-2]); await r.fulfill(json={'erro': 'A temporada não foi baixada: sem conexão com a internet'}, status=400)
    await pg.route('**/api/temporadas/*/baixar', baixar); await pg.goto(U); await pg.wait_for_selector('.falta-temporada'); v = await pg.inner_text('#conteudo'); ok('Sem dados, a primeira tela oferece baixar a temporada atual', 'Nenhuma temporada instalada' in v and 'Baixar 2026–27' in v, v[:200])
    await pg.get_by_role('button', name='Baixar 2026–27').click(); await pg.wait_for_selector('.falta-temporada .ruim'); ok('Sem dados e sem internet, a falha é explicada e o botão continua', pedidos == ['2026'] and await pg.get_by_role('button', name='Baixar 2026–27').count() == 1, pedidos)

async def t_leve(pg, U):  # pacote leve do celular: carreiras, recordes, draft e campeões seguem completos
    tx = lambda: pg.inner_text('#conteudo')
    await ir(pg, U, 'studio/recordes'); await pg.wait_for_selector('#conteudo tbody tr'); v = await tx(); ok('Pacote leve: recordes desde 1996–97', 'De 1996–97' in v and 'James Harden' in (await pg.inner_text('#conteudo tbody tr >> nth=0')), v[:200])
    await ir(pg, U, 'studio/draft?classe=2003'); await pg.wait_for_selector('#conteudo tbody tr'); ok('Pacote leve: turma de 2003 no draft', 'LeBron James' in await pg.inner_text('#conteudo tbody tr >> nth=0'))
    await ir(pg, U, 'historico', 'h2:text("Campeões")'); v = await pg.locator('.bloco:has(h2:text("Campeões")) tbody tr').last.inner_text(); ok('Pacote leve: campeões desde 1996–97', '1996–97' in v and 'Chicago Bulls' in v, v)
    await ir(pg, U, 'studio/premios'); v = await pg.inner_text('.bloco:has(h2:text("Novato"))'); ok('Pacote leve: novatos são estreantes de verdade', 'LeBron' not in v and len(v.split('\n')) > 8, v[:200])
    await ir(pg, U, 'jogador/893'); await pg.wait_for_selector('.falta-temporada table'); v = await tx(); ok('Pacote leve: carreira de quem só jogou em temporadas ausentes', 'Michael Jordan' in v and 'Baixar 2002–03' in v and '29,6' in v, v[:300])
    await ir(pg, U, 'studio/eras?met=fg3p'); await pg.wait_for_selector('#conteudo tbody tr'); v = await pg.locator('#conteudo tbody tr >> nth=0').locator('td').all_inner_texts(); ok('Entre eras: 3P% mostra porcentagem', 40 < float(v[3].replace(',', '.')) < 70, v)

async def t_seguranca(pg, U):
    import urllib.request, urllib.error
    def cod(u, m='GET', h={}, d=None):
        try: return urllib.request.urlopen(urllib.request.Request(u, method=m, headers=h, data=d), timeout=5).status
        except urllib.error.HTTPError as e: return e.code
    base = '/'.join(U.split('/')[:3]) + '/'; ok('Sem o prefixo da sessão a API responde 404', cod(base + 'api/estado') == 404); ok('Escrita de outra origem é recusada', cod(U + 'api/franquias', 'POST', {'Origin': 'http://exemplo.invalid', 'Content-Type': 'application/json'}, b'{}') == 403); ok('Escuta apenas em 127.0.0.1', U.startswith('http://127.0.0.1:')); await pg.goto(U)

if __name__ == '__main__': asyncio.run(main())
