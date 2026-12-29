"""Consulta de leitura em DuckDB. Recebe JSON na entrada e responde JSON."""
import datetime, decimal, json, math, os, sys
import duckdb

def limpo(v):
    if isinstance(v, float) and (math.isnan(v) or math.isinf(v)):
        return None
    if isinstance(v, decimal.Decimal):
        return float(v)
    if isinstance(v, (datetime.date, datetime.datetime, datetime.time)):
        return v.isoformat()
    if isinstance(v, (list, tuple, dict, bytes)):
        return str(v)
    return v

def main():
    p = json.loads(sys.stdin.buffer.read().decode("utf-8"))
    con = duckdb.connect()
    dados = p["dados"].replace("\\", "/")
    q = lambda s: s.replace("'", "''")
    con.execute(f"SET allowed_directories=['{q(dados)}/']")
    con.execute("SET memory_limit='1GB'")
    con.execute("SET threads=2")
    con.execute("SET autoinstall_known_extensions=false")
    con.execute("SET autoload_known_extensions=false")
    con.execute("SET enable_external_access=false")
    ano = int(p["ano"])
    for t in ("jogos", "atuacoes", "arremessos", "posses", "lances", "jogadores", "equipes", "impacto", "lesoes", "arbitros", "tecnicos", "draft", "confrontos"):
        f = f"{dados}/{ano}/{t}.parquet"
        if os.path.exists(f):
            con.execute(f"CREATE VIEW {t} AS SELECT * FROM read_parquet('{q(f)}')")
    con.execute(f"CREATE VIEW temporadas AS SELECT * FROM read_parquet('{q(dados)}/*/resumo.parquet')")
    con.execute("CREATE VIEW partidas AS SELECT * FROM jogos")
    con.execute("SET lock_configuration=true")
    st = con.extract_statements(p["sql"])
    if len(st) != 1 or st[0].type not in (duckdb.StatementType.SELECT, duckdb.StatementType.EXPLAIN):
        raise ValueError("Use uma única consulta de leitura (SELECT ou WITH).")
    cur = con.execute(st[0])
    cols = [d[0] for d in cur.description]
    ln = cur.fetchmany(int(p.get("limite", 1000)) + 1)
    lim = int(p.get("limite", 1000))
    return {"colunas": cols, "linhas": [[limpo(v) for v in l] for l in ln[:lim]], "cortado": len(ln) > lim}

try:
    r = main()
except Exception as e:  # o erro vai para a tela do caderno
    r = {"erro": str(e)}
sys.stdout.reconfigure(encoding="utf-8")
json.dump(r, sys.stdout, ensure_ascii=False)
