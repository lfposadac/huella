# ADR 0001: un solo cálculo, en Rust

**Estado:** aceptada

## Contexto

Las emisiones se muestran en el navegador (simulador), se calculan en la API al cerrar un viaje y se analizan en Python. Tres implementaciones de la misma fórmula terminan dando tres números distintos.

## Decisión

El cálculo es una librería de Rust sin dependencias de red, base de datos ni reloj. Se compila a WebAssembly para el navegador y a un módulo de Python con PyO3; la API la usa como librería nativa.

## Consecuencias

- Una prueba de la librería cubre a todos los consumidores.
- Los factores entran como datos: la librería no sabe de dónde salen, solo los usa y devuelve cuál usó.
