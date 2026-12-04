# Mejoras recomendadas para SQLTerm

Catálogo de mejoras derivado de comparar esta implementación con Harlequin
(`github.com/tconbeer/harlequin`) y con la evidencia pública de lo que usuarios y
mantenedores de herramientas similares reclaman.

No es una lista de deseos: cada entrada tiene un anclaje en el código actual, la
evidencia externa que la justifica y un criterio de aceptación verificable. Las
fuentes están en el [anexo](#anexo-fuentes).

## Cómo usar este documento

1. Cada entrada se convierte en una tarea de ODD (`odd/tasks/<nombre>.md`) cuando
   se autoriza su implementación, con sus `S#` citando el criterio de aceptación.
2. Las entradas `P0` son las que hoy no tienen red de seguridad: se atienden antes
   que cualquier mejora cosmética.
3. El orden dentro de cada nivel es de menor a mayor costo, no de importancia.
4. Una entrada `Descartar` no se implementa salvo pedido explícito; está aquí para
   documentar la decisión, no el olvido.

## Resumen ejecutivo

| ID | Mejora | Nivel | Prioridad | Costo |
|---|---|---|---|---|
| [C1](#c1-límite-de-filas-y-truncamiento-visible) | Límite de filas y truncamiento visible | Código | P0 | Medio |
| [C2](#c2-timeout-por-consulta-y-cancelación-honesta) | Timeout por consulta y cancelación honesta | Código | P0 | Bajo |
| [C3](#c3-modelo-de-motor-por-capacidades) | Modelo de motor por capacidades, no por `switch` | Código | P1 | Medio |
| [C4](#c4-clasificación-de-sentencias-con-corpus-por-motor) | Clasificación de sentencias con corpus por motor | Código | P1 | Bajo |
| [C5](#c5-desacoplar-el-núcleo-de-ejecución-de-la-interfaz) | Desacoplar el núcleo de ejecución de la interfaz | Código | P1 | Alto |
| [C6](#c6-estado-de-transacción-en-el-núcleo) | Estado de transacción en el núcleo | Código | P1 | Medio |
| [C7](#c7-portapapeles-con-varios-backends) | Portapapeles con varios backends | Código | P1 | Bajo |
| [C8](#c8-redacción-de-secretos-frente-a-comillas-escapadas) | Redacción de secretos frente a comillas escapadas | Código | P1 | Bajo |
| [C9](#c9-pruebas-de-integración-que-incluyan-la-interfaz) | Pruebas de integración que incluyan la interfaz | Código | P1 | Medio |
| [C10](#c10-escalón-de-análisis-estático) | Escalón de análisis estático | Código | P2 | Bajo |
| [U1](#u1-búsqueda-dentro-de-resultados) | Búsqueda dentro de resultados | Interfaz | P0 | Medio |
| [U2](#u2-estado-visible-de-la-sesión-y-de-la-consulta-en-curso) | Estado visible de la sesión y de la consulta | Interfaz | P0 | Bajo |
| [U3](#u3-guardas-al-salir) | Guardas al salir | Interfaz | P1 | Bajo |
| [U4](#u4-no-color-y-degradación-de-color) | `NO_COLOR` y degradación de color | Interfaz | P1 | Bajo |
| [U5](#u5-color-como-señal-no-como-única-señal) | Color como señal, no como única señal | Interfaz | P1 | Bajo |
| [U6](#u6-todas-las-acciones-enlazables) | Todas las acciones enlazables | Interfaz | P1 | Bajo |
| [U7](#u7-paleta-de-comandos) | Paleta de comandos | Interfaz | P1 | Medio |
| [U8](#u8-soporte-de-ratón) | Soporte de ratón | Interfaz | P1 | Medio |
| [U9](#u9-búsqueda-y-filtro-en-el-historial) | Búsqueda y filtro en el historial | Interfaz | P1 | Bajo |
| [U10](#u10-errores-del-motor-traducidos-a-acciones) | Errores del motor traducidos a acciones | Interfaz | P1 | Medio |
| [U11](#u11-copia-con-formatos-alternativos) | Copia con formatos alternativos | Interfaz | P2 | Bajo |
| [P1](#p1-licencia) | Licencia | Profesional | P0 | Bajo |
| [P2](#p2-changelog-y-versión) | Changelog y versión | Profesional | P0 | Bajo |
| [P3](#p3-política-de-divulgación-de-seguridad) | Política de divulgación de seguridad | Profesional | P1 | Bajo |
| [P4](#p4-guía-de-contribución-y-plantillas) | Guía de contribución y plantillas | Profesional | P1 | Bajo |
| [P5](#p5-release-automatizado-con-binarios-verificables) | Release automatizado con binarios verificables | Profesional | P1 | Medio |
| [P6](#p6-atajos-documentados-desde-el-código) | Atajos documentados desde el código | Profesional | P1 | Bajo |
| [P7](#p7-cobertura-medida-incluida-la-de-integración) | Cobertura medida, incluida la de integración | Profesional | P1 | Bajo |
| [P8](#p8-dependencias-vigiladas) | Dependencias vigiladas | Profesional | P2 | Bajo |

---

## Nivel código

### C1. Límite de filas y truncamiento visible

**Qué.** Un tope de filas por ejecución, configurable y mostrado en pantalla,
que corte la recepción y avise que el resultado está truncado.

**Por qué.** Hoy no existe ningún tope: `internal/db/execute.go:24-79` recibe
filas hasta que el motor termina, con respaldo en disco cada 256 filas pero sin
límite superior. Es la única forma de que una consulta accidental contra
producción no bloquee la terminal durante minutos. La evidencia externa es
contundente en los dos sentidos: un límite que se aplica en silencio es un
defecto (Harlequin lo corrigió en el *Results Viewer*, #1190) y la ausencia de
límite termina en cuelgue y caída por memoria (Harlequin #875, abierto). `pgcli`
expone `--row-limit` con `0` para desactivarlo.

**Anclaje.** `internal/db/execute.go` (bucle de recepción), `internal/ui/session.go`
(consumo de eventos), `internal/config/config.go` (claves de perfil).

**Aceptación.**
- El límite por omisión está en la configuración del perfil y se puede desactivar.
- Al alcanzarlo, la recepción se detiene, la consulta se cancela y la barra de
  estado lo dice con la palabra «truncado».
- Un test verifica que con límite `n` se reciben exactamente `n` filas y que el
  evento de truncamiento se emite una sola vez.

**Fuentes.** [h1190], [h875], [pgcli-row-limit].

### C2. Timeout por consulta y cancelación honesta

**Qué.** Un tiempo máximo por ejecución, con cancelación real del lado del
servidor; y que la tecla de cancelar informe si el motor no puede cancelar.

**Por qué.** Hay una asimetría difícil de explicar: las consultas de
introspección sí tienen deadline fijo de 20–30 s (`internal/db/types.go:98`,
`internal/ui/session.go:20,116,156`), mientras que la consulta del usuario no
tiene ninguno y solo se detiene si se pulsa cancelar (`internal/ui/app.go:283-304`,
`internal/ui/workspace.go:136-141`). `hsql` de Harlequin hace lo correcto: si el
adaptador no implementa cancelación, se niega a arrancar con `--timeout` en lugar
de fingir que lo aplica (`src/harlequin/hsql/timeout.py`).

**Anclaje.** `internal/db/execute.go`, `internal/db/connect.go`, `internal/ui/execution_policy.go`.

**Aceptación.**
- Timeout configurable por perfil con valor por omisión.
- Al vencer, se cancela el contexto y se distingue el mensaje «cancelado por
  tiempo» del error del motor.
- Un test con un contexto ya vencido comprueba el mensaje y que no se emiten
  filas parciales como resultado completo.

**Fuentes.** [hsql-timeout].

### C3. Modelo de motor por capacidades

**Qué.** Sustituir el `switch` por motor por capacidades opcionales declaradas,
detectadas con aserción de tipo sobre la interfaz `Adapter`.

**Por qué.** `internal/db/types.go:40-81` define una interfaz con ocho métodos
obligatorios y una única implementación `adapter{engine string}` que resuelve cada
diferencia con un `switch`. Añadir un motor obliga a tocar catálogo, invocación,
DDL y comillas a la vez, y a responder «no soportado» desde dentro. Harlequin
modela lo contrario: un contrato base y capacidades que cada adaptador declara
(`IMPLEMENTS_CANCEL`, `IMPLEMENTS_READ_ONLY`, `IMPLEMENTS_VALIDATE_SQL` en
`src/harlequin/adapter.py:253-256`), y la interfaz muestra u oculta el botón según
la capacidad. El conjunto de motores ya es cerrado y validado
(`internal/config/config.go:228-231`), así que esto no pretende abrir un sistema
de plugins: pretende que la cuarta incorporación no toque cinco archivos.

**Anclaje.** `internal/db/types.go`, `internal/db/catalog.go:9-18`,
`internal/db/invoke.go:9-118`, `internal/db/table_definition.go:11-16`.

**Aceptación.**
- Las capacidades se consultan antes de ofrecer la acción en la interfaz.
- Un motor sin capacidad de invocación no muestra la acción en lugar de fallar al
  usarla.
- La prueba de que el refactor no cambió comportamiento es la suite actual en
  verde sin modificaciones, más un test por capacidad declarada.

### C4. Clasificación de sentencias con corpus por motor

**Qué.** Un corpus de sentencias por motor con el resultado esperado
(`ejecutar` u `obtener resultados`), y la heurística actual corregida contra ese
corpus.

**Por qué.** `internal/db/sql.go:9-19` decide por la primera palabra y parchea
con `strings.Contains` para `RETURNING` y `OUTPUT`. Esa heurística no cubre
`WITH ... INSERT`, `EXEC` con salida, ni `INSERT ... OUTPUT` en medio de un lote.
El propio comentario reconoce el riesgo («la clasificación ambigua se queda en la
ruta de resultados»), lo que significa que un `INSERT` ambiguo se ejecuta igual,
pero un `MERGE` con `OUTPUT` podría mostrar filas que ya se escribieron sin
avisar. La separación de sentencias vecina ya es correcta y amplia
(`internal/db/script.go:13-45`, con `GO [n]` y `DELIMITER`), así que el punto
débil está concentrado.

**Anclaje.** `internal/db/sql.go`.

**Aceptación.**
- Corpus en tabla: sentencia, motor, resultado esperado, incluidos `GO`, `DELIMITER`,
  CTE de escritura y `OUTPUT`.
- Ningún caso del corpus cambia de clasificación sin que el test cambie también.

### C5. Desacoplar el núcleo de ejecución de la interfaz

**Qué.** Que `internal/db` y `internal/result` no necesiten `internal/ui` para
ejecutar y acumular resultados: un puerto de ejecución con eventos de dominio.

**Por qué.** Hoy `internal/ui/session.go` es quien compone sesión, ejecución,
pestañas y mensajes; no hay forma de ejecutar una consulta sin arrancar la TUI.
Eso bloquea tres cosas de valor desigual pero real: un modo headless para
automatización, pruebas de ejecución sin tview, y la importación de resultados en
otros procesos. Harlequin separó su producto en dos superficies y esa es su
decisión más costosa de replicar (`src/harlequin/hsql/`). No hace falta ese
alcance: con `internal/db` + `internal/result`, más un `Runner` con canal de
eventos, ya se gana casi todo.

**Anclaje.** `internal/ui/session.go`, `internal/ui/workspace.go`, `internal/db/execute.go`.

**Aceptación.**
- `internal/db` no importa `internal/ui` (verificable con un test de imports o con
  `go list -deps`).
- Existe una prueba que ejecuta una consulta contra `sqlmock` y acumula resultados
  sin construir la UI.

**Fuentes.** [harlequin-repo].

### C6. Estado de transacción en el núcleo

**Qué.** Conocer en qué modo está la conexión (automático o manual) y ofrecer
confirmar y deshacer como acciones de primera clase, no como SQL que el usuario
escribe.

**Por qué.** `BEGIN/COMMIT/ROLLBACK` están solo clasificados como palabras de la
ruta de ejecución (`internal/db/sql.go:19`); no hay estado, ni indicador, ni botón.
En un cliente serio eso obliga a escribir transacciones a mano y a recordar si
quedó abierta. La evidencia comunitaria es vieja y consistente: la petición de
transacciones en `pgcli` (#410) estuvo abierta diez años, y `pgcli` terminó
añadiendo `destructive_statements_require_transaction`; Harlequin añadió botones
de modo y de confirmación en 1.20.0. Además, `confirm_execution`
(`internal/config/config.go:130,170`) dice explícitamente en
`internal/ui/execution_policy.go:11,39` que no es un permiso de base de datos.

**Anclaje.** `internal/db/types.go` (estado en `Session`), `internal/ui/session.go`,
`internal/ui/execution_policy.go`.

**Aceptación.**
- El modo se muestra en la barra de estado por sesión.
- Confirmar y deshacer funcionan y quedan registrados en el canal de mensajes.
- Desconectar con transacción abierta pide confirmación.

**Fuentes.** [pgcli-410], [harlequin-changelog].

### C7. Portapapeles con varios backends

**Qué.** Detección de backend, y `OSC 52` como alternativa cuando no hay
portapapeles local, con aviso claro si no hay ninguno disponible.

**Por qué.** `internal/clipboardtext/write.go:11-18` aísla el pánico de la llamada
al sistema, que es un buen mínimo, pero copiar sigue dependiendo del entorno: es
la clase de defecto que aparece una y otra vez en estas herramientas. Harlequin
tuvo el caso exacto de copiar desde Windows a través de SSH a un servidor Debian
(#950) y su 2.7.0 reporta copia funcionando «sobre ssh y en terminales donde
`pyperclip` no tiene backend». Dado que copiar es la operación más frecuente de
este programa, una degradación silenciosa es peor que un error.

**Anclaje.** `internal/clipboardtext/`, `internal/ui/copy.go`, `internal/result/copy.go`.

**Aceptación.**
- Si el backend falla, se intenta `OSC 52` cuando el terminal lo soporta.
- Si ninguno funciona, el mensaje indica la causa y sugiere usar la exportación.
- Un test cubre la ruta de fallo sin depender del portapapeles real.

**Fuentes.** [h950].

### C8. Redacción de secretos frente a comillas escapadas

**Qué.** Ampliar la redacción a valores con comillas escapadas y a formas
alternativas del mismo secreto.

**Por qué.** `internal/diagnostic/redact.go:16-60` ya hace un trabajo serio:
reemplaza el secreto crudo, su forma escapada para consultas, su forma escapada
para rutas, la de `userinfo` y las variantes de escape porcentual con plegado de
mayúsculas, en una sola pasada de más largo a más corto. Harlequin tenía el mismo
diseño y aun así filtró el resto de un valor cuando este contenía `\'` o `''`
(#1236, corregido en 2.18.0). Es exactamente el borde donde este tipo de código
falla, y aquí el secreto termina en un archivo de registro
(`cmd/sqlterm/main.go:46-50`).

**Anclaje.** `internal/diagnostic/redact.go`, `internal/diagnostic/*_test.go`.

**Aceptación.**
- Casos de prueba con comilla simple duplicada, barra invertida, comilla dentro de
  comilla y valor presente dos veces en la misma línea.
- Ninguna línea de registro contiene el secreto completo ni su cola.

**Fuentes.** [h1236], [dbeaver-35145].

### C9. Pruebas de integración que incluyan la interfaz

**Qué.** Que la suite de integración cubra también el flujo de la interfaz contra
un motor real, no solo la capa `db`.

**Por qué.** El pipeline de integración ejecuta únicamente
`go test ./internal/db -run TestIntegration` contra PostgreSQL, MySQL y SQL Server
(`.github/workflows/ci.yml:64`). La capa `internal/ui` es la más grande del
proyecto (80 archivos) y la que más pruebas tiene (44 archivos), pero contra
`go-sqlmock`. Eso está bien para unidades y deja sin cubrir la costura real:
driver, tipos de columna, `NextResultSet` del servidor y mensajes de error del
motor. La consecuencia práctica es que un cambio de driver se detecta en la
máquina del mantenedor, no en CI.

**Anclaje.** `.github/workflows/ci.yml`, `internal/db/integration_test.go`,
`internal/ui/workflows_test.go`.

**Aceptación.**
- Al menos un flujo completo (conectar, ejecutar, recibir, exportar) corre contra
  los tres motores en CI.
- El flujo reutiliza el mismo perfil por variables `SQLTERM_TEST_*_PROFILE` ya
  existentes.

### C10. Escalón de análisis estático

**Qué.** Añadir `staticcheck` (o `golangci-lint` con su conjunto por omisión) al
pipeline, con la configuración versionada.

**Por qué.** Hoy CI ejecuta `go test`, `go vet` y `go build`
(`.github/workflows/ci.yml:16-18`); no hay archivo de configuración de lint en el
repositorio. El conjunto que `golangci-lint` trae activo por omisión es exactamente
`errcheck`, `govet`, `ineffassign`, `staticcheck`, `unused`: es decir, `go vet` más
tres comprobaciones que hoy no corren.

**Anclaje.** `.github/workflows/ci.yml`, configuración nueva.

**Aceptación.**
- El paso falla el pipeline y la configuración excluye solo lo justificado por
  escrito.

**Fuentes.** [golangci].

---

## Nivel usabilidad, calidad de vida e interfaz

### U1. Búsqueda dentro de resultados

**Qué.** Buscar y filtrar dentro del conjunto de resultados activo, con salto
entre coincidencias.

**Por qué.** Es la carencia más visible frente a cualquier cliente con interfaz.
Harlequin tiene abierta la petición de un selector de columnas con búsqueda en el
visor de resultados (#1187); en una tabla de miles de filas, sin búsqueda el
usuario exporta a CSV y sale de la herramienta, que es exactamente lo que este
programa quiere evitar. El panel de resultados ya tiene foco, selección y copia
separados (`internal/ui/grid_selection.go`, `internal/ui/copy_grid_scope.go`), que
es la base necesaria.

**Aceptación.**
- La búsqueda no mueve la selección de datos y se puede limpiar con una tecla.
- Se indica el número de coincidencias y la posición actual.

**Fuentes.** [h1187].

### U2. Estado visible de la sesión y de la consulta en curso

**Qué.** Una línea de estado por sesión con motor, base, usuario, modo de
transacción, filas recibidas y tiempo transcurrido, más la tecla de cancelar a la
vista mientras corre.

**Por qué.** Con varias pestañas y varios perfiles, hoy hay que deducir el contexto
del árbol de conexiones. `usql` demuestra lo barato que es llevarlo al indicador
(`pg:postgres@localhost=>`). Y una consulta larga sin señal de progreso invita a
matar el proceso, lo que en un cliente con escritura es peligroso. La recepción
incremental ya emite el progreso (`internal/db/execute.go`), así que la información
existe: falta mostrarla.

**Aceptación.**
- Con una consulta en curso, el estado muestra filas y segundos, y la tecla de
  cancelar está escrita en pantalla.
- Al terminar, el estado vuelve al contexto de la sesión.

**Fuentes.** [usql].

### U3. Guardas al salir

**Qué.** Confirmar al salir si hay pestañas SQL con cambios sin guardar o una
transacción abierta.

**Por qué.** `pgcli` incluye en su changelog la confirmación al salir con una
transacción abierta, precisamente por el daño de dejarla a medias. En este
programa cada pestaña es una sesión Neovim con archivos reales
(`internal/editor/neovim.go`), así que el riesgo de perder un cambio es alto y el
aviso es la solución más económica.

**Aceptación.**
- Salir con cambios sin guardar pide confirmación y nombra las pestañas afectadas.
- Salir con transacción abierta lo dice y ofrece cerrar la sesión.

**Fuentes.** [pgcli-changelog].

### U4. `NO_COLOR` y degradación de color

**Qué.** Respetar `NO_COLOR`, permitir elegir la profundidad de color y no
depender de 24 bits.

**Por qué.** `NO_COLOR` es un estándar de facto documentado en no-color.org, y las
guías de accesibilidad de CLI lo tratan como requisito, no como cortesía. `tcell`
ya detecta la profundidad y permite desactivar truecolor con
`TCELL_TRUECOLOR=disable`; los temas actuales (`internal/ui/themes.go`) declaran
colores completos sin ofrecer una variante reducida. En una terminal de 16 colores
o por SSH con `TERM` limitado, el resultado es ilegible.

**Anclaje.** `internal/ui/themes.go`, `internal/ui/app.go` (inicialización de pantalla).

**Aceptación.**
- Con `NO_COLOR` definido, la aplicación no emite secuencias de color y sigue
  siendo usable.
- Con 8 o 16 colores, los estados se distinguen sin pérdida de información.

**Fuentes.** [no-color], [primer-cli], [tcell].

### U5. Color como señal, no como única señal

**Qué.** Que ningún estado dependa solo del color; que exista un símbolo o una
palabra que lo acompañe.

**Por qué.** El commit `f846c95` añadió rojo y naranja a las carpetas para
distinguirlas; si el color es la única diferencia, quien no distingue esos tonos
—o quien usa `NO_COLOR`, o un terminal de 8 colores— pierde la información. Las
guías de accesibilidad de GitHub para CLI lo enuncian como regla: la información
crítica debe seguir disponible con el color, la animación y la paginación
desactivados.

**Anclaje.** `internal/ui/folders.go`, `internal/ui/themes.go`.

**Aceptación.**
- Cada color de carpeta tiene un carácter o etiqueta asociada.
- Una prueba con tema monocromo conserva la distinción.

**Fuentes.** [primer-cli].

### U6. Todas las acciones enlazables

**Qué.** Que cada acción ejecutable tenga nombre estable y pueda enlazarse a una
tecla desde la configuración, con detección de colisión.

**Por qué.** Los atajos ya son configurables por acción (`internal/ui/keys.go:14`,
`u.cfg.Keys`), lo cual es más de lo que ofrecen muchos clientes. El límite está en
`customKey`: un `switch` con doce acciones y un `default: return false`, de modo
que acciones como copiar, exportar, buscar en el historial o cambiar de panel no
se pueden enlazar. La petición con más reacciones de Harlequin es justamente esa,
que cualquier acción sea enlazable (#541), y su 2.16.2 añadió acciones enlazables
junto con la paleta de comandos.

**Anclaje.** `internal/ui/keys.go`, `internal/ui/leader.go`, `internal/config/config.go`.

**Aceptación.**
- Existe un registro único de acciones del que se derivan el despacho y la
  validación de la configuración.
- Una tecla asignada a dos acciones produce un error de configuración al arrancar,
  no un comportamiento dependiente del orden del mapa.

**Fuentes.** [h541].

### U7. Paleta de comandos

**Qué.** Un buscador de acciones por texto, además del menú actual, que no exige
memorizar atajos.

**Por qué.** El menú de Espacio (`internal/ui/leader.go`) ya resuelve el
descubrimiento, pero es de un nivel y no busca. Harlequin añadió `ctrl+p` con
búsqueda y acciones enlazables en 2.16.2; `usql` expone `--help=commands`. Con la
lista de acciones creciendo, una paleta es la forma más barata de no perder
ninguna.

**Aceptación.**
- La paleta lista solo acciones disponibles en el contexto actual y las ejecuta.
- Coincidencia por subcadena, insensible a mayúsculas, con la tecla que la activa
  a la vista.

**Fuentes.** [harlequin-changelog].

### U8. Soporte de ratón

**Qué.** Clic para foco y desplazamiento con rueda en catálogo y resultados.

**Por qué.** `btop` lo pone el primero en su lista de características («Full mouse
support: all buttons with a highlighted key are clickable and mouse scrolling
works»), lo que da idea de cuánto se espera. En `tview` es una línea de
inicialización y los manejadores de los widgets ya reciben eventos; el riesgo es
que compita con la selección de texto del terminal, así que conviene que sea
opcional.

**Aceptación.**
- La rueda desplaza sin mover la selección de datos, coherente con
  `internal/ui/grid_selection.go`.
- Se puede desactivar por configuración.

**Fuentes.** [btop].

### U9. Búsqueda y filtro en el historial

**Qué.** Filtrar el historial por texto y navegarlo sin salir de la pantalla
actual.

**Por qué.** `internal/history/history.go` guarda el historial, pero consultarlo
es secuencial. Harlequin añadió filtrado con `ctrl+f` en su visor de historial
(#429) y `pgcli` tiene abierta desde hace años la petición de historial por base
de datos (#535). Con perfiles por carpeta, el segundo punto importa: mezclar el
historial de producción y de desarrollo en una lista es ruido.

**Aceptación.**
- Filtro incremental con la tecla de escape para limpiar.
- El historial se puede filtrar por perfil.

**Fuentes.** [harlequin-changelog], [pgcli-535].

### U10. Errores del motor traducidos a acciones

**Qué.** Un mapa de errores frecuentes por motor a mensajes en el idioma de
interfaz, con la acción siguiente: permisos, objeto inexistente, conexión caída,
tiempo agotado, sintaxis en un dialecto distinto del de la sesión.

**Por qué.** `internal/ui/localization.go` y los diálogos ya traducen mensajes
propios, pero el error del motor llega tal cual. Es donde el usuario novel se
atasca y donde el cliente puede aportar más: decir «la conexión se cerró, vuelve a
conectar con Ctrl+… » en lugar de `TCP Provider: Error code 0x68`. El paquete
`internal/diagnostic` ya tiene el punto de entrada natural.

**Aceptación.**
- Cada error traducido conserva el texto original consultable.
- Hay pruebas con los códigos de error reales de los tres motores, tomados de la
  suite de integración.

### U11. Copia con formatos alternativos

**Qué.** Mantener TSV como formato principal y añadir copia como JSON y como
tabla Markdown.

**Por qué.** Copiar es la operación central de este programa y hoy solo produce
TSV (`internal/result/copy.go:13`), con variantes de alcance bien resueltas
(filas, proyección, celda con cabecera, celda segura para hoja de cálculo) y
protección real contra inyección de fórmulas
(`internal/result/spreadsheet.go:7-21`). Añadir JSON y Markdown es de bajo costo y
cubre el uso de pegar en un informe o en un issue. Harlequin ofrece formatos de
copia declarados por adaptador con muchas opciones (`csv, parquet, json, orc,
feather`); no hace falta ese catálogo, solo el que corresponde a un cliente de
terminal.

**Aceptación.**
- El formato elegido se conserva entre sesiones.
- Los formatos nuevos usan la misma proyección y orden que TSV y comparten pruebas
  de escape.

---

## Nivel trabajo profesional

### P1. Licencia

**Qué.** Un archivo `LICENSE` con la licencia elegida, y una línea en el README.

**Por qué.** El repositorio no tiene licencia. Sin ella, por omisión se aplica
copyright total: nadie puede usar, copiar ni contribuir con seguridad jurídica, y
el código no es software libre aunque esté público. Es el defecto más grave de
este listado y el más barato de resolver, y bloquea cualquier otra conversación
sobre distribución o contribuciones.

**Aceptación.** Existe `LICENSE`, el README lo menciona y el texto coincide con la
licencia declarada en la configuración de releases.

### P2. Changelog y versión

**Qué.** `CHANGELOG.md` en formato Keep a Changelog, con sección `Unreleased`, y
versiones etiquetadas en SemVer.

**Por qué.** Los mensajes de commit ya siguen Conventional Commits con prefijo
(`feat(editor):`, `fix(ui):`), que es la mitad del trabajo y la que permite
derivar el resto. Falta el registro para humanos: Keep a Changelog lo describe
como el documento «para humanos, no para máquinas», con seis tipos de cambio
explícitos, y Conventional Commits declara encajar con SemVer. Para una
herramienta de terminal instalada desde binarios, «qué cambió entre la versión que
tengo y la nueva» es información operativa.

**Aceptación.**
- Cada release tiene entrada con fecha y las seis categorías disponibles.
- La versión que imprime el binario (`cmd/sqlterm/main.go:21-40`) coincide con la
  última entrada del changelog.

**Fuentes.** [keepachangelog], [conventional-commits], [semver].

### P3. Política de divulgación de seguridad

**Qué.** `SECURITY.md` con canal privado, alcance y expectativas de tiempo.

**Por qué.** Un cliente SQL con almacén de credenciales (`internal/credentials/`)
y redacción de secretos en registros (`internal/diagnostic/redact.go`) tiene una
superficie de seguridad real, pero hoy el único camino para reportar es un issue
público, que es lo peor para un fallo de filtración. La guía de mantenedores de
OSSF describe el proceso coordinado mínimo y `go.dev/security/policy` sirve de
modelo de redacción.

**Aceptación.** Existe `SECURITY.md` y la política se puede seguir sin contacto
previo.

**Fuentes.** [ossf-guide], [go-security].

### P4. Guía de contribución y plantillas

**Qué.** `CONTRIBUTING.md` y plantillas de issue y de pull request, con el flujo
que ya se usa: rama, commits convencionales en español, pruebas y documentación en
el mismo commit.

**Por qué.** `AGENTS.md` documenta las reglas para agentes, pero no hay nada
equivalente para una persona que llega desde GitHub, y `.github/` solo contiene
`ci.yml`. Las dos reglas que más se incumplen en la primera contribución —commit
por funcionalidad y pruebas junto al cambio— ya están escritas en `AGENTS.md` y
solo necesitan un destinatario humano.

**Aceptación.** Las plantillas piden la información que hace falta para reproducir
y para revisar, y `CONTRIBUTING.md` no repite lo que ya está en `AGENTS.md`: lo
enlaza.

### P5. Release automatizado con binarios verificables

**Qué.** Versión inyectada por enlace, compilación con `-trimpath`, sumas
publicadas y un flujo de release reproducible para las plataformas que ya se
compilan.

**Por qué.** `scripts/main.go:35-41` construye las seis combinaciones
windows/linux/darwin × amd64/arm64 a mano y `dist/` no está versionado, así que el
binario que usa la gente no es objeto de ninguna verificación. GoReleaser exige
etiquetas SemVer válidas y puede generar SBOM por artefacto; la definición de
compilación reproducible exige que cualquiera pueda reconstruir la misma salida
bit a bit, lo que en Go significa `-trimpath` y ausencia de rutas locales.

**Aceptación.**
- El binario publica su versión y su commit.
- Cada release incluye sumas de verificación y un SBOM.

**Fuentes.** [goreleaser], [goreleaser-sbom], [reproducible].

### P6. Atajos documentados desde el código

**Qué.** Que la tabla de atajos de `INSTRUCTIONS.md` se genere desde el registro
de acciones y que CI falle si quedó desactualizada.

**Por qué.** `INSTRUCTIONS.md` dedica una sección completa a atajos y el código los
despacha en `internal/ui/keys.go` mientras `internal/ui/leader.go` define el menú
de Espacio: tres fuentes que hoy se mantienen a mano. Ya hay precedente de esta
clase de deriva resuelta en el proyecto (la ayuda de resultados se unificó en
`baa850a`). Una tabla generada elimina la categoría entera del defecto.

**Aceptación.**
- Un comando regenera la tabla y CI comprueba que el archivo coincide.

### P7. Cobertura medida, incluida la de integración

**Qué.** Reportar cobertura de la suite unitaria y de la de integración en CI.

**Por qué.** Con 86 archivos de prueba y 11.6k líneas de prueba el proyecto ya
invierte en calidad, pero sin número no se ve dónde duele. Go permite instrumentar
binarios con `go build -cover` desde 1.20, que es la forma de medir la capa `ui`
en la suite de integración, donde hoy no se mide nada.

**Aceptación.**
- CI publica el porcentaje por paquete y el de la suite de integración.
- Un paquete sin pruebas queda visible en el reporte.

**Fuentes.** [go-cover].

### P8. Dependencias vigiladas

**Qué.** Actualizaciones automatizadas y `govulncheck` en el pipeline.

**Por qué.** El proyecto depende de drivers, `tcell`, `tview`, `go-keyring` y un
cliente Neovim; los drivers de base de datos son superficie de seguridad y sus
avisos se publican como CVE. Ni `ci.yml` ni el repositorio tienen hoy nada que
vigile eso. `golangci-lint` no cubre vulnerabilidades conocidas: `govulncheck` sí.

**Aceptación.** Una dependencia con vulnerabilidad conocida falla CI, no se
descubre al leer el registro de avisos.

---

## Evaluado y descartado

Decisiones tomadas para no reabrirlas sin motivos nuevos:

| Idea de Harlequin | Por qué no ahora |
|---|---|
| Sistema de plugins de terceros | El conjunto de motores es cerrado por diseño (`internal/config/config.go:228-231`) y la distribución es un binario Go. El costo de mantener un contrato público de plugins supera el beneficio para tres motores propios. C3 da el 80% del beneficio con un 10% del costo. |
| Exportación a Parquet, ORC, Feather | Ningún consumidor de un cliente de terminal lo pide; añade dependencia pesada. `xlsx`, CSV y JSON cubren el uso real. Revisar solo si aparece un caso concreto. |
| Sesiones headless por socket para agentes | Requiere C5 primero y un caso de uso que aún no existe. Cuando C5 esté hecho, la decisión se vuelve barata. |
| Túneles SSH gestionados | Valioso para producción detrás de bastión, pero es un proceso hijo con ciclo de vida, puertos libres y teardown; merece su propio diseño, no una entrada en esta lista. |
| Proxy de introspección con caché en disco | El catálogo actual (`internal/db/catalog.go`) tarda poco con los tres motores soportados. La caché añade invalidación y estados obsoletos a cambio de un beneficio no medido. |

---

## Anexo: fuentes

Evidencia externa citada, agrupada por tema. Las referencias a código propio usan
`archivo:línea` sobre el estado actual de la rama principal.

**Herramientas comparables**

- [harlequin-repo] Repositorio de Harlequin — <https://github.com/tconbeer/harlequin>
- [harlequin-changelog] Changelog de Harlequin — <https://github.com/tconbeer/harlequin/blob/main/CHANGELOG.md>
- [usql] README de usql — <https://github.com/xo/usql/blob/main/README.md>
- [pgcli-changelog] Changelog de pgcli — <https://github.com/dbcli/pgcli/blob/main/changelog.rst>
- [pgcli-row-limit] README de pgcli (opción `--row-limit`) — <https://github.com/dbcli/pgcli/blob/main/README.rst>

**Peticiones y defectos que fijan expectativas**

- [h541] Harlequin #541, atajos configurables y plugins de keymap — <https://github.com/tconbeer/harlequin/issues/541>
- [h875] Harlequin #875, resultados gigantes cuelgan y agotan la memoria — <https://github.com/tconbeer/harlequin/issues/875>
- [h950] Harlequin #950, copiar al portapapeles a través de SSH — <https://github.com/tconbeer/harlequin/issues/950>
- [h1187] Harlequin #1187, selector de columnas con búsqueda — <https://github.com/tconbeer/harlequin/issues/1187>
- [h1190] Harlequin #1190, límite de filas aplicado en silencio — <https://github.com/tconbeer/harlequin/blob/main/CHANGELOG.md>
- [h1236] Harlequin #1236, la redacción se corta en comillas escapadas — <https://github.com/tconbeer/harlequin/issues/1236>
- [pgcli-410] pgcli #410, transacciones — <https://github.com/dbcli/pgcli/issues/410>
- [pgcli-535] pgcli #535, historial por base de datos — <https://github.com/dbcli/pgcli/issues/535>
- [dbeaver-35145] DBeaver #35145, contraseña en el registro — <https://github.com/dbeaver/dbeaver/issues/35145>

**Interfaz de terminal y accesibilidad**

- [no-color] `NO_COLOR` — <https://no-color.org/>
- [primer-cli] Accesibilidad de CLI (GitHub Primer) — <https://primer.style/accessibility/foundations/cli-accessibility/>
- [tcell] tcell, detección y límites de color — <https://github.com/gdamore/tcell>
- [btop] btop, soporte de ratón y color — <https://github.com/aristocratos/btop>

**Práctica de ingeniería**

- [conventional-commits] <https://www.conventionalcommits.org/en/v1.0.0/>
- [keepachangelog] <https://keepachangelog.com/en/1.1.0/>
- [semver] <https://semver.org/>
- [golangci] Conjunto por omisión de golangci-lint — <https://golangci-lint.run/docs/welcome/quick-start/>
- [go-cover] Cobertura de pruebas de integración en Go — <https://go.dev/doc/go1.20>
- [goreleaser] <https://goreleaser.com/getting-started/how-it-works/>
- [goreleaser-sbom] SBOM en GoReleaser — <https://goreleaser.com/customization/sbom/>
- [reproducible] <https://reproducible-builds.org/docs/definition/>
- [ossf-guide] Guía de divulgación para mantenedores (OSSF) — <https://github.com/ossf/oss-vulnerability-guide/blob/main/maintainer-guide.md>
- [go-security] Política de seguridad de Go — <https://go.dev/security/policy/>
- [hsql-timeout] hsql, timeout que se niega sin cancelación — <https://github.com/tconbeer/harlequin/blob/main/src/harlequin/hsql/timeout.py>

**No verificado.** No se encontró una comparación primaria reciente de clientes
SQL de terminal, ni documentación oficial de un motor sobre gestión de
credenciales por keyring frente a variable de entorno. Las afirmaciones que
dependen de eso están redactadas sin apoyarse en ellas.
