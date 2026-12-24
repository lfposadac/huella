# Interfaz

El simulador lo miran personas de logística y de sostenibilidad: jefes de flota, analistas que reportan emisiones a un cliente o a la gerencia. Están acostumbradas a los tableros de las plataformas de carga (Flexport, project44): datos densos, cifras grandes arriba y poco adorno. La interfaz toma ese lenguaje.

## Decisiones

- **Barra azul marino y fondo gris claro.** El azul marino es el color de la marca y de lo seleccionado. El verde se reserva para las emisiones, para que una cifra verde siempre signifique CO₂e.
- **Etiquetas en mayúsculas con fuente monoespaciada** (IBM Plex Mono) para títulos de panel, encabezados de tabla y códigos de envío, como en un manifiesto. El texto corrido va en IBM Plex Sans. Las dos fuentes van empaquetadas: la CSP no admite fuentes externas.
- **Cifras clave arriba.** Emisiones del viaje, intensidad, actividad y envíos se leen antes que el formulario, y cambian mientras se escribe.
- **La ruta dibujada.** Cada envío es una línea: el largo es su distancia y el grosor, su masa. Así se ve de un vistazo por qué un envío pesado y largo se lleva la mayor parte.
- **Desglose y participación.** Una barra divide combustión (TTW) y producción del combustible (WTT); la tabla de asignación muestra t·km, participación y kg CO₂e por envío.
- **El aviso de factores de muestra siempre visible** junto a los parámetros, para que nadie copie una cifra de prueba en un reporte.

## Accesibilidad

- Contraste AA en todo el texto, incluido el texto claro sobre azul marino.
- La base del cálculo es un grupo de radios con apariencia de control segmentado: se opera con teclado y muestra el foco.
- Los dibujos (ruta, barras) son decorativos (`aria-hidden`); las mismas cifras están en texto.
- Todo dibujo es SVG con atributos, porque la CSP no permite estilos en línea.
