"""El módulo de Python da exactamente lo mismo que la librería de Rust."""

import pytest

from huella import calculate

SAMPLE = {"source": "muestra", "version": "prueba"}
DIESEL = {"fuel": "diésel", "unit": "litre", "used": 30, "ttw_kg_per_unit": 2.7, "wtt_kg_per_unit": 0.7, **SAMPLE}


def test_primary_fuel_and_allocation():
    r = calculate(
        shipments=[
            {"id": "a", "mass_kg": 1000, "distance_km": 100},
            {"id": "b", "mass_kg": 1000, "distance_km": 200},
            {"id": "c", "mass_kg": 0, "distance_km": 300},
        ],
        fuel=DIESEL,
    )
    assert r["method"] == "primary_fuel"
    assert r["sample"] is True
    assert (r["ttw_g"], r["wtt_g"], r["wtw_g"]) == (81_000, 21_000, 102_000)
    assert [a["wtw_g"] for a in r["allocations"]] == [34_000, 68_000, 0]
    assert sum(a["wtw_g"] for a in r["allocations"]) == r["wtw_g"]


def test_default_intensity():
    r = calculate(
        shipments=[{"id": "a", "mass_kg": 2000, "distance_km": 100}, {"id": "b", "mass_kg": 3000, "distance_km": 100}],
        intensity={"wtw_g_per_tkm": 80, "vehicle": "rígido 12 t", **SAMPLE},
    )
    assert r["method"] == "default_intensity"
    assert r["ttw_g"] is None
    assert [a["wtw_g"] for a in r["allocations"]] == [16_000, 24_000]


@pytest.mark.parametrize(
    ("kwargs", "message"),
    [
        ({"shipments": [], "fuel": DIESEL}, "no tiene envíos"),
        ({"shipments": [{"id": "a", "mass_kg": -1, "distance_km": 1}], "fuel": DIESEL}, "mass_kg"),
        ({"shipments": [{"id": "a", "distance_km": 1}], "fuel": DIESEL}, "falta «mass_kg»"),
        ({"shipments": [{"id": "a", "mass_kg": 1, "distance_km": 1}]}, "exactamente una base"),
        ({"shipments": [{"id": "a", "mass_kg": 1, "distance_km": 1}], "fuel": {**DIESEL, "unit": "galón"}}, "unidad"),
    ],
)
def test_invalid_input_raises_value_error(kwargs, message):
    with pytest.raises(ValueError, match=message):
        calculate(**kwargs)
