# Cours guidés jusqu’au niveau C1, depuis l’anglais, le français et l’espagnol

Les cours guidés ne s’arrêtent plus à A2. Chaque cours va désormais de vos premiers mots jusqu’au niveau C1, et chaque langue est enseignée depuis l’anglais, le français et l’espagnol : vingt cours en tout.

## Nouveautés

- **Quatre paliers.** Chaque cours compte environ 48 unités en quatre paliers : A1–A2, puis B1 (récit, opinions, projets, les temps et modes restants : subjonctif, conditionnel, passif, discours rapporté, aspect), B2 (argumentation, actualité, travail et études, société, registre et expressions idiomatiques) et C1 (sujets abstraits et spécialisés, style, ironie, langue soutenue et littéraire, syntaxe complexe). Les lectures passent de textes courts à 200–400 mots en B1, 400–700 en B2 et 700–1 000 en C1, avec des questions de compréhension.
- **Des exercices plus exigeants au fil des niveaux.** Moins de tuiles et davantage de traduction à taper, dans les deux sens, des textes à trous sur la grammaire et les collocations, et une écoute à vitesse naturelle pour les langues qui ont une voix.
- **Des cours pour les francophones et les hispanophones.** L’espagnol, l’italien, l’allemand, le russe, l’ukrainien, le grec et le latin sont enseignés depuis le français (`es-fr`, `it-fr`, `de-fr`, `ru-fr`, `uk-fr`, `el-fr`, `la-fr`), et toutes ces langues sauf l’espagnol depuis l’espagnol (`it-es`, `de-es`, `ru-es`, `uk-es`, `el-es`, `la-es`). Chacun est écrit pour ce locuteur, pas traduit : les réponses acceptées sont celles qu’un francophone ou un hispanophone taperait, et les astuces traitent de ses propres difficultés et faux amis.
- **Le parcours par niveau.** Le parcours d’un cours regroupe ses unités sous un en-tête par niveau (A1 Débutant, A2 Élémentaire, B1 Intermédiaire, B2 Intermédiaire avancé, C1 Avancé), avec la progression de chaque niveau. Un niveau terminé est replié.
- **Les textes des cours dans la langue de votre interface.** La description d’un cours, les titres et descriptions de ses unités, les titres de ses leçons et ses astuces s’affichent en anglais, en français ou en espagnol, selon votre interface, quelle que soit la langue depuis laquelle le cours est enseigné.
- **Le latin jusqu’aux classiques.** Après A1–A2, les cours de latin passent par la prose simple et les textes classiques adaptés, jusqu’à César, Cicéron, Ovide et Virgile dans le texte. Le CECRL ne s’applique pas au latin : ses paliers portent ces noms au lieu de B1, B2 et C1.

La liste complète des cours, avec leurs unités et leurs leçons, est dans la [documentation des cours guidés](../../web/resources/docs/courses.fr.mdx) ; la [note en anglais](guided-courses-c1.md) donne aussi le nombre d’exercices de chacun.

## Ce que l’administrateur doit faire

- **Importer de nouveau les cours** : `./openlingq courses:import` après `migrate` (Docker Compose fait les deux au démarrage). Seul ce qui a changé est modifié et la progression de chacun est conservée : qui a fini les unités A2 continue en B1.
- Rien d’autre : aucun nouveau réglage et aucune nouvelle voix.

## Limites connues

- Les cours ont été écrits et relus avec soin, mais pas encore par des enseignants natifs ; quelques points sont signalés pour qu’un locuteur natif les confirme.
- Les lectures sont des textes originaux, dans le style de genres réels. Les lectures de latin C1 ne citent les auteurs classiques que par vers ou phrases courtes, signalés comme citations.
- Le format des cours garde les limites listées dans la [première note](guided-courses.md).
