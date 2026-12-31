//! Tabla de factores con versión y vigencia (AGENTS.md, regla 2).
//!
//! La tabla llega como CSV con una fila por combustible y periodo:
//!
//! ```text
//! fuel,unit,ttw_kg_per_unit,wtt_kg_per_unit,valid_from,valid_to
//! diesel_b10,litre,2.61,0.62,2024-01-01,
//! ```
//!
//! `valid_to` vacío significa vigente hasta nuevo aviso. Los periodos de un
//! mismo combustible no se pueden solapar: para una fecha hay un solo factor.

use std::fmt;

use thiserror::Error;

use crate::{FactorSource, FuelFactor, FuelUnit};

/// Fecha de calendario. La librería no lee el reloj: quien llama dice la fecha
/// del viaje.
#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord)]
pub struct Date {
    pub year: u16,
    pub month: u8,
    pub day: u8,
}

impl Date {
    /// `AAAA-MM-DD`.
    pub fn parse(text: &str) -> Option<Self> {
        let mut parts = text.trim().split('-');
        let year = parts.next()?.parse().ok()?;
        let month: u8 = parts.next()?.parse().ok()?;
        let day: u8 = parts.next()?.parse().ok()?;
        if parts.next().is_some() || !(1..=12).contains(&month) || !(1..=31).contains(&day) {
            return None;
        }
        Some(Self { year, month, day })
    }
}

impl fmt::Display for Date {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{:04}-{:02}-{:02}", self.year, self.month, self.day)
    }
}

#[derive(Debug, Error, PartialEq)]
pub enum TableError {
    #[error("la tabla no tiene la cabecera esperada: {EXPECTED_HEADER}")]
    Header,
    #[error("fila {line}: {reason}")]
    Row { line: usize, reason: String },
    #[error("{fuel}: los periodos desde {a} y desde {b} se solapan")]
    Overlap { fuel: String, a: Date, b: Date },
}

const EXPECTED_HEADER: &str = "fuel,unit,ttw_kg_per_unit,wtt_kg_per_unit,valid_from,valid_to";

#[derive(Debug, Clone, PartialEq)]
pub struct FactorRow {
    pub fuel: String,
    pub unit: FuelUnit,
    pub ttw_kg_per_unit: f64,
    pub wtt_kg_per_unit: f64,
    pub valid_from: Date,
    /// Último día de vigencia, incluido. `None`: sin fecha de fin.
    pub valid_to: Option<Date>,
}

impl FactorRow {
    fn covers(&self, day: Date) -> bool {
        self.valid_from <= day && self.valid_to.is_none_or(|to| day <= to)
    }
}

/// Una versión publicada de la tabla de factores.
#[derive(Debug, Clone, PartialEq)]
pub struct FactorTable {
    pub from: FactorSource,
    pub rows: Vec<FactorRow>,
}

fn unit(text: &str) -> Option<FuelUnit> {
    match text.trim() {
        "litre" => Some(FuelUnit::Litre),
        "kilogram" => Some(FuelUnit::Kilogram),
        "kwh" => Some(FuelUnit::KilowattHour),
        _ => None,
    }
}

fn amount(text: &str, field: &str, line: usize) -> Result<f64, TableError> {
    let value: f64 = text.trim().parse().map_err(|_| TableError::Row {
        line,
        reason: format!("{field} no es un número"),
    })?;
    if !value.is_finite() || value < 0.0 {
        return Err(TableError::Row {
            line,
            reason: format!("{field} debe ser finito y no negativo"),
        });
    }
    Ok(value)
}

impl FactorTable {
    /// Lee la tabla y la valida completa: si una fila está mal, no se carga nada.
    pub fn parse_csv(text: &str, from: FactorSource) -> Result<Self, TableError> {
        let mut lines = text
            .lines()
            .enumerate()
            .filter(|(_, l)| !l.trim().is_empty() && !l.starts_with('#'));
        match lines.next() {
            Some((_, header)) if header.trim() == EXPECTED_HEADER => {}
            _ => return Err(TableError::Header),
        }
        let mut rows = Vec::new();
        for (i, line) in lines {
            let n = i + 1;
            let cols: Vec<&str> = line.split(',').collect();
            if cols.len() != 6 {
                return Err(TableError::Row {
                    line: n,
                    reason: "se esperaban 6 columnas".into(),
                });
            }
            let fuel = cols[0].trim();
            if fuel.is_empty() {
                return Err(TableError::Row {
                    line: n,
                    reason: "falta el combustible".into(),
                });
            }
            let bad = |reason: &str| TableError::Row {
                line: n,
                reason: reason.into(),
            };
            let unit = unit(cols[1]).ok_or_else(|| bad("unidad desconocida (litre, kilogram o kwh)"))?;
            let valid_from = Date::parse(cols[4]).ok_or_else(|| bad("valid_from no es una fecha AAAA-MM-DD"))?;
            let valid_to = match cols[5].trim() {
                "" => None,
                t => Some(Date::parse(t).ok_or_else(|| bad("valid_to no es una fecha AAAA-MM-DD"))?),
            };
            if valid_to.is_some_and(|to| to < valid_from) {
                return Err(bad("valid_to es anterior a valid_from"));
            }
            rows.push(FactorRow {
                fuel: fuel.to_owned(),
                unit,
                ttw_kg_per_unit: amount(cols[2], "ttw_kg_per_unit", n)?,
                wtt_kg_per_unit: amount(cols[3], "wtt_kg_per_unit", n)?,
                valid_from,
                valid_to,
            });
        }
        let table = Self { from, rows };
        table.check_overlaps()?;
        Ok(table)
    }

    fn check_overlaps(&self) -> Result<(), TableError> {
        let mut sorted: Vec<&FactorRow> = self.rows.iter().collect();
        sorted.sort_by(|a, b| (&a.fuel, a.valid_from).cmp(&(&b.fuel, b.valid_from)));
        for pair in sorted.windows(2) {
            let (a, b) = (pair[0], pair[1]);
            if a.fuel == b.fuel && a.valid_to.is_none_or(|to| to >= b.valid_from) {
                return Err(TableError::Overlap {
                    fuel: a.fuel.clone(),
                    a: a.valid_from,
                    b: b.valid_from,
                });
            }
        }
        Ok(())
    }

    /// El factor vigente de un combustible en una fecha, listo para el cálculo.
    /// Lleva la fuente y la versión de la tabla, así el resultado dice cuál usó.
    pub fn factor(&self, fuel: &str, day: Date) -> Option<FuelFactor> {
        self.rows
            .iter()
            .find(|r| r.fuel == fuel && r.covers(day))
            .map(|r| FuelFactor {
                fuel: r.fuel.clone(),
                unit: r.unit,
                ttw_kg_per_unit: r.ttw_kg_per_unit,
                wtt_kg_per_unit: r.wtt_kg_per_unit,
                from: self.from.clone(),
            })
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn src() -> FactorSource {
        FactorSource {
            source: "muestra".into(),
            version: "2026-1".into(),
        }
    }

    fn d(s: &str) -> Date {
        Date::parse(s).expect("fecha de prueba")
    }

    const TABLE: &str = "\
# comentario
fuel,unit,ttw_kg_per_unit,wtt_kg_per_unit,valid_from,valid_to
diesel_b10,litre,2.5,0.6,2024-01-01,2025-12-31
diesel_b10,litre,2.6,0.6,2026-01-01,
gnv,kilogram,2.7,0.5,2024-01-01,
";

    #[test]
    fn picks_the_factor_in_force_on_the_trip_date() {
        let t = FactorTable::parse_csv(TABLE, src()).expect("tabla válida");
        let old = t.factor("diesel_b10", d("2025-06-30")).expect("vigente en 2025");
        assert_eq!(old.ttw_kg_per_unit, 2.5);
        assert_eq!(
            t.factor("diesel_b10", d("2025-12-31")).map(|f| f.ttw_kg_per_unit),
            Some(2.5)
        );
        assert_eq!(
            t.factor("diesel_b10", d("2026-01-01")).map(|f| f.ttw_kg_per_unit),
            Some(2.6)
        );
        assert_eq!(old.from, src());
        assert!(old.from.is_sample());
        assert_eq!(t.factor("diesel_b10", d("2023-12-31")), None);
        assert_eq!(t.factor("hidrogeno", d("2026-01-01")), None);
    }

    #[test]
    fn rejects_overlapping_periods() {
        let t = "fuel,unit,ttw_kg_per_unit,wtt_kg_per_unit,valid_from,valid_to\n\
                 diesel,litre,2.5,0.6,2024-01-01,2025-06-30\n\
                 diesel,litre,2.6,0.6,2025-06-30,\n";
        assert!(matches!(
            FactorTable::parse_csv(t, src()),
            Err(TableError::Overlap { .. })
        ));
        let open = "fuel,unit,ttw_kg_per_unit,wtt_kg_per_unit,valid_from,valid_to\n\
                    diesel,litre,2.5,0.6,2024-01-01,\n\
                    diesel,litre,2.6,0.6,2026-01-01,\n";
        assert!(matches!(
            FactorTable::parse_csv(open, src()),
            Err(TableError::Overlap { .. })
        ));
    }

    #[test]
    fn rejects_bad_rows_without_loading_anything() {
        let head = "fuel,unit,ttw_kg_per_unit,wtt_kg_per_unit,valid_from,valid_to\n";
        for (row, why) in [
            ("diesel,litre,-1,0.6,2024-01-01,", "negativo"),
            ("diesel,litre,NaN,0.6,2024-01-01,", "no finito"),
            ("diesel,galon,2.5,0.6,2024-01-01,", "unidad"),
            ("diesel,litre,2.5,0.6,2024-13-01,", "mes"),
            ("diesel,litre,2.5,0.6,2025-01-01,2024-01-01", "fin antes del inicio"),
            ("diesel,litre,2.5,0.6", "columnas"),
            (",litre,2.5,0.6,2024-01-01,", "sin combustible"),
        ] {
            assert!(
                matches!(
                    FactorTable::parse_csv(&format!("{head}{row}\n"), src()),
                    Err(TableError::Row { line: 2, .. })
                ),
                "{why}"
            );
        }
        assert_eq!(FactorTable::parse_csv("a,b\n", src()), Err(TableError::Header));
    }

    #[test]
    fn bundled_sample_table_loads_and_is_marked_as_sample() {
        let text = include_str!("../../../data/factores-muestra.csv");
        let t = FactorTable::parse_csv(text, src()).expect("la tabla de muestra es válida");
        assert!(t.factor("diesel_b10", d("2026-06-01")).is_some());
        assert!(t.from.is_sample());
    }

    #[test]
    fn official_upme_grid_table_loads_with_one_factor_per_year() {
        let text = include_str!("../../../data/factores-upme-electricidad.csv");
        let from = FactorSource {
            source: "UPME".into(),
            version: "SIN 2019-2024 (Res. UPME 085 de 2026)".into(),
        };
        let t = FactorTable::parse_csv(text, from).expect("la tabla de la UPME es válida");
        assert!(!t.from.is_sample());
        let f = |day: &str| t.factor("electricidad_sin", d(day)).expect("hay factor");
        assert_eq!(f("2023-07-01").wtt_kg_per_unit, 0.177);
        assert_eq!(f("2024-03-01").wtt_kg_per_unit, 0.220);
        // El último publicado sigue vigente hasta el siguiente.
        assert_eq!(f("2026-12-31").wtt_kg_per_unit, 0.220);
        assert_eq!(f("2026-12-31").ttw_kg_per_unit, 0.0);
        assert!(t.factor("electricidad_sin", d("2018-12-31")).is_none());
    }
}
