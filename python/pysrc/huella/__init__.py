"""Cálculo de emisiones de Huella para Python.

Es la misma librería de Rust que usan la API y el navegador
(docs/adr/0001-un-solo-calculo-en-rust.md): un viaje da la misma huella en
todas partes.

>>> from huella import calculate
>>> r = calculate(
...     shipments=[{"id": "a", "mass_kg": 10_000, "distance_km": 400}],
...     fuel={"used": 120, "ttw_kg_per_unit": 2.7, "wtt_kg_per_unit": 0.7,
...           "fuel": "diésel", "unit": "litre", "source": "muestra", "version": "prueba"},
... )
>>> r["wtw_g"]
408000
"""

from ._huella import calculate

__all__ = ["calculate"]
