#!/usr/bin/env python3
"""Carga una tabla de factores (CSV de data/) en la API de Huella.

Cada fila se envía a POST /v1/factors con la fuente y la versión de la tabla;
la API rechaza los periodos que se solapen con factores ya cargados (409), y
este script lo informa sin detenerse. Solo usa la biblioteca estándar.

Uso:
  HUELLA_API_TOKEN=... python3 scripts/load-factors.py \\
      --api https://huella.example --source UPME \\
      --version "SIN 2019-2024 (Res. UPME 085 de 2026)" \\
      data/factores-upme-electricidad.csv

Una tabla marcada como muestra se carga con --source muestra: sus factores
quedan fuera de los reportes (AGENTS.md, regla 3).
"""

import argparse
import csv
import json
import os
import sys
import urllib.error
import urllib.request

HEADER = ["fuel", "unit", "ttw_kg_per_unit", "wtt_kg_per_unit", "valid_from", "valid_to"]


def rows(path):
    with open(path, encoding="utf-8") as f:
        lines = [l for l in f if l.strip() and not l.startswith("#")]
    reader = csv.reader(lines)
    if next(reader, None) != HEADER:
        sys.exit(f"{path}: la cabecera debe ser {','.join(HEADER)}")
    for r in reader:
        yield dict(zip(HEADER, (c.strip() for c in r)))


def main():
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--api", required=True, help="URL base de la API")
    ap.add_argument("--source", required=True)
    ap.add_argument("--version", required=True)
    ap.add_argument("csv")
    a = ap.parse_args()
    token = os.environ.get("HUELLA_API_TOKEN")
    if not token:
        sys.exit("falta HUELLA_API_TOKEN")
    if not a.api.startswith(("https://", "http://localhost", "http://127.0.0.1")):
        sys.exit("--api debe ser https (o localhost)")
    loaded = skipped = 0
    for r in rows(a.csv):
        body = {
            "fuel": r["fuel"],
            "unit": r["unit"],
            "ttw_kg_per_unit": float(r["ttw_kg_per_unit"]),
            "wtt_kg_per_unit": float(r["wtt_kg_per_unit"]),
            "valid_from": r["valid_from"],
            "source": a.source,
            "version": a.version,
        }
        if r["valid_to"]:
            body["valid_to"] = r["valid_to"]
        req = urllib.request.Request(
            a.api.rstrip("/") + "/v1/factors",
            data=json.dumps(body).encode(),
            headers={"Authorization": f"Bearer {token}", "Content-Type": "application/json"},
            method="POST",
        )
        try:
            with urllib.request.urlopen(req, timeout=30):
                loaded += 1
        except urllib.error.HTTPError as e:
            msg = json.loads(e.read() or b"{}").get("error", e.reason)
            if e.code == 409:
                skipped += 1
                print(f"{r['fuel']} desde {r['valid_from']}: {msg}")
                continue
            sys.exit(f"{r['fuel']} desde {r['valid_from']}: {e.code} {msg}")
    print(f"cargados {loaded}, ya existentes {skipped}")


if __name__ == "__main__":
    main()
