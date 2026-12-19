# Cursos guiados hasta el nivel C1, desde el inglés, el francés y el español

Los cursos guiados ya no se detienen en A2. Cada curso va ahora desde tus primeras palabras hasta el nivel C1, y cada idioma se enseña desde el inglés, el francés y el español: veinte cursos en total.

## Novedades

- **Cuatro tramos.** Cada curso tiene unas 48 unidades en cuatro tramos: A1–A2, luego B1 (relato, opiniones, planes, los tiempos y modos que faltan: subjuntivo, condicional, pasiva, estilo indirecto, aspecto), B2 (argumentación, actualidad, trabajo y estudios, sociedad, registro y expresiones idiomáticas) y C1 (temas abstractos y especializados, estilo, ironía, lengua formal y literaria, sintaxis compleja). Las lecturas pasan de textos cortos a 200–400 palabras en B1, 400–700 en B2 y 700–1000 en C1, con preguntas de comprensión.
- **Ejercicios más exigentes a medida que se avanza.** Menos fichas y más traducción escrita en los dos sentidos, huecos sobre gramática y colocaciones, y escucha a velocidad natural en los idiomas que tienen voz.
- **Cursos para francófonos e hispanohablantes.** El español, el italiano, el alemán, el ruso, el ucraniano, el griego y el latín se enseñan desde el francés (`es-fr`, `it-fr`, `de-fr`, `ru-fr`, `uk-fr`, `el-fr`, `la-fr`), y todos salvo el español, desde el español (`it-es`, `de-es`, `ru-es`, `uk-es`, `el-es`, `la-es`). Cada uno está escrito para quien habla esa lengua, no traducido: las respuestas aceptadas son las que escribiría un francófono o un hispanohablante, y los consejos tratan sus propias dificultades y falsos amigos.
- **El camino por niveles.** El camino de un curso agrupa sus unidades bajo un encabezado por nivel (A1 Principiante, A2 Elemental, B1 Intermedio, B2 Intermedio alto, C1 Avanzado), con el progreso de cada nivel. Un nivel terminado aparece plegado.
- **Los textos de los cursos en el idioma de tu interfaz.** La descripción de un curso, los títulos y descripciones de sus unidades, los títulos de sus lecciones y sus consejos se muestran en inglés, francés o español, según tu interfaz, sea cual sea el idioma desde el que se enseña el curso.
- **El latín hasta los clásicos.** Después de A1–A2, los cursos de latín pasan por la prosa sencilla y los textos clásicos adaptados hasta César, Cicerón, Ovidio y Virgilio en el original. El MCER no se usa para el latín: sus tramos llevan estos nombres en lugar de B1, B2 y C1.

La lista completa de los cursos, con sus unidades y lecciones, está en la [documentación de los cursos guiados](../../web/resources/docs/courses.es.mdx); la [nota en inglés](guided-courses-c1.md) da también el número de ejercicios de cada uno.

## Qué tiene que hacer quien administra el servidor

- **Volver a importar los cursos**: `./openlingq courses:import` después de `migrate` (Docker Compose hace las dos cosas al arrancar). Solo cambia lo que cambió y conserva el progreso de todos: quien terminó las unidades A2 sigue en B1.
- Nada más: ningún ajuste nuevo y ninguna voz nueva.

## Limitaciones conocidas

- Los cursos se escribieron y releyeron con cuidado, pero todavía no los ha revisado un profesor nativo; algunos puntos están señalados para que un hablante nativo los confirme.
- Las lecturas son textos originales, al estilo de géneros reales. Las lecturas de latín C1 solo citan a los autores clásicos en versos o frases breves, señalados como citas.
- El formato de los cursos mantiene los límites de la [primera nota](guided-courses.md).
