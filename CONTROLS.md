# Auditoría de controles de SQLTerm

Inventario completo de la entrada del usuario: atajos globales, menú `Espacio`, teclas por panel, ratón y lo que se delega a Neovim. Documento de referencia para reordenar la experiencia; no describe intenciones, solo lo que el código hace hoy.

- Referencia de uso: `INSTRUCTIONS.md`. Estado del editor Neovim: `INSTRUCTIONS.md` §Editor.
- Evidencia: rutas `archivo:línea` sobre el árbol actual. Lo que depende de `tview`/`tcell` se marca **UNVERIFIED** porque es código de biblioteca.

Estados usados: ✔ funciona · ⚠ revisar (funciona pero promete otra cosa) · ✖ no funciona en terminales que informan `ModShift` · 🌐 depende de la terminal.

---

## 1. Orden de captura

Cada tecla pasa por esta cadena en `internal/ui/app.go:425`. La primera capa que la consume gana:

1. Menú `Espacio` abierto (`app.go:426`): el panel absorbe casi todo.
2. Diálogo abierto (`app.go:439`): Esc/Ctrl+C cierran; F1-F4 y F6-F8 cierran y siguen.
3. IntelliSense visible (`app.go:449`): flechas, Ctrl+P/N, Tab, Enter, Esc.
4. `F3` temas o atajo configurable (`app.go:455`).
5. Atajos fijos de SQLTerm (§2).
6. Panel con foco: cabecera de pestañas, grilla, catálogo, buscador o editor.
7. Si el foco es el editor SQL y nada anterior lo consumió, la tecla va a Neovim.

Consecuencia útil: el editor solo ve lo que SQLTerm no reclama; §6 lista las excepciones.

---

## 2. Atajos globales

| Tecla | Acción | Dónde |
| --- | --- | --- |
| `F1` | Ayuda buscable | `app.go:526` |
| `F2` | Conexiones | `app.go:527` |
| `F3` | Temas (o atajo configurado) | `app.go:455` |
| `F4` | Cambiar base de datos | `app.go:483` |
| `F5` | Ejecutar SQL | `app.go:530` |
| `F6` | Foco al buscador del catálogo | `app.go:538` |
| `F7` | Foco al editor | `app.go:541` |
| `F8` | Foco a resultados | `app.go:544` |
| `F9` | Invocar procedimiento o función | `app.go:547` |
| `F10` | Cancelar la operación en curso | `app.go:549` |
| `Ctrl+C` | Copia según el foco: editor → selección SQL; grilla → celdas; ocupado con resultados → aviso | `app.go:513` |
| `Ctrl+N` | Pestaña nueva (no cuando la grilla tiene foco) | `app.go:550` |
| `Ctrl+S` | Guardar SQL | `app.go:556` |
| `Ctrl+Shift+S` | Guardar como | `app.go:392` |
| `Ctrl+O` | Abrir SQL | `app.go:559` |
| `Ctrl+Space` | Autocompletar | `app.go:562` |
| `Ctrl+.` (y `Ctrl+Shift+.`) | Ir a la definición, con foco en el editor | `app.go:470` |
| `Alt+Z` | Ajuste de línea | `app.go:498` |
| `Tab` / `Shift+Tab` | Ciclo de foco entre paneles visibles | `app.go:565` |
| `H` / `L` | Pestaña anterior / siguiente, solo en NORMAL del editor | `app.go:490` |
| `:` | Aviso de que los comandos Ex están desactivados (se consume) | `app.go:493` |
| `Espacio` | Menú líder | `app.go:502` |
| `gd` | Ir a la definición, solo en NORMAL (alias independiente del terminal) | `internal/nvim/options.go:24` |

Notas de coherencia:

- `F4` se intercepta **antes** de los atajos configurables (`app.go:483`), así que un atajo propio en F4 nunca se usa. `F3` sí los respeta (`app.go:455`). ⚠
- Los atajos configurables (`internal/ui/keys.go:9`) admiten teclas de función y combinaciones con Ctrl/Alt, pero excluyen runas, F11 y Ctrl+P.
- Con el menú `Espacio` abierto se absorben `F5`, `F9`, `F10`, `Tab`, `Ctrl+N` y `Ctrl+S` (`leader.go:84`): hay que cerrar con `Esc`. ⚠

---

## 3. Menú `Espacio`

Abre el menú líder; cada letra entra a un grupo y la siguiente ejecuta la acción. Las acciones condicionadas muestran `Unavailable in this context: <acción>` y no corren (`leader.go:105`). `Esc` cierra y `Retroceso` vuelve a la raíz, salvo en el grupo de resultados, donde cierra (`leader.go:89`). ⚠

### Raíz

| Tecla | Acción | Atajo | Qué hace | Estado |
| --- | --- | --- | --- | --- |
| `?` | Ayuda | `F1` | Ayuda buscable por sección y filtro | ✖ |
| `x` | Cancelar operación | `F10` | Cancela la tarea en curso; solo disponible si hay algo corriendo | ✔ |

### Archivo (`f`)

| Tecla | Acción | Atajo | Qué hace | Estado |
| --- | --- | --- | --- | --- |
| `e` | Abrir SQL | `Ctrl+O` | Explorador de archivos; carga en la pestaña actual y confirma si hay cambios sin guardar | ✔ |
| `n` | Sesión nueva | `Ctrl+N` | Pestaña nueva con el mismo perfil, autoconecta | ✔ |
| `s` | Guardar SQL | `Ctrl+S` | Guarda en la ruta actual; sin ruta abre «guardar como» | ✔ |
| `S` | Guardar como | `Ctrl+Shift+S` | Fuerza el explorador de guardado | ✖ |

### Pestañas (`b`)

| Tecla | Acción | Atajo | Qué hace | Estado |
| --- | --- | --- | --- | --- |
| `d` | Cerrar pestaña | — | Rechaza si está ocupada; confirma si hay cambios | ✔ |

### Consulta y código (`c`)

| Tecla | Acción | Atajo | Qué hace | Disponible |
| --- | --- | --- | --- | --- |
| `x` | Ejecutar SQL | `F5` | Divide el script, aplica la política de confirmaciones y ejecuta | conexión |
| `A` | Aplicar definición | — | Previsualiza el diff y lo aplica al servidor (✖ tecla) | conexión |
| `p` | Invocar procedimiento o función | `F9` | Pide parámetros y ejecuta el objeto seleccionado | conexión |
| `t` | Plantilla de rutina | — | Pide nombre y escribe un esqueleto (✖ tecla) | conexión |
| `T` | Plantilla de tabla | — | Pide nombre y escribe `CREATE TABLE` (✖ tecla) | conexión |
| `i` | Insertar nombre de objeto | — | Inserta `esquema.objeto` calificado en el cursor o reemplaza la selección | objeto |
| `q` | Generar SELECT | — | Inserta `SELECT * FROM esquema.objeto;` | tabla o vista |

### Conexión y catálogo (`d`)

| Tecla | Acción | Atajo | Qué hace | Disponible |
| --- | --- | --- | --- | --- |
| `c` | Conexiones | `F2` | Explorador de conexiones por carpeta | — |
| `b` | Cambiar base | `F4` | Lista bases por RPC y reconecta | conexión |
| `d` | Desconectar | — | Cierra la sesión y limpia catálogo y filtros | conexión |
| `r` | Actualizar catálogo | — | Recarga catálogo y bases por RPC | conexión |
| `e` | Confirmaciones de ejecución | — | Política: desactivada / escrituras PROD / cada ejecución | — |

### Buscar y objetos (`s`)

| Tecla | Acción | Atajo | Qué hace | Disponible |
| --- | --- | --- | --- | --- |
| `o` | Buscar objetos | `F6` | Lleva el foco al buscador del catálogo | — |
| `d` | Ver definición | — | Trae la definición al editor, **sobrescribiendo la pestaña actual** (⚠) | objeto |
| `g` | Catálogo agrupado / plano | — | Alterna y guarda la preferencia | — |
| `h` | Historial | — | Historial de consultas; pregunta antes de habilitarlo | — |
| `j` | Ir a la definición | `Ctrl+.` / `gd` | Abre la definición del objeto bajo el cursor en pestaña nueva | conexión |

### Resultados (`r`)

Con el foco en la grilla, `Espacio` abre directamente este grupo, y las teclas de una letra funcionan también sin menú.

| Tecla | Acción | Atajo | Qué hace | Disponible |
| --- | --- | --- | --- | --- |
| `y` | Copiar resultados | `Ctrl+C` / `y` | Copia celda, fila, columna o selección explícita | resultados |
| `Y` | Copiar con cabeceras | `Y` | Igual, incluyendo la fila de cabeceras | resultados |
| `h` | Copiar cabeceras | — | Copia solo la fila de cabeceras | resultados |
| `v` | Alternar rango de filas | `v` | Fija un rango por esquina | selección |
| `e` | Exportar resultados | `e` | CSV / JSON / XLSX con alcance elegido | resultados |
| `m` | Mensajes técnicos | `m` | Muestra los mensajes técnicos del resultado | resultados |

### Editor y apariencia (`u`)

| Tecla | Acción | Atajo | Qué hace | Estado |
| --- | --- | --- | --- | --- |
| `w` | Ajuste de línea | `Alt+Z` | Aplica y guarda el ajuste en todas las pestañas | ✔ |
| `l` | Números de línea | — | Aplica y guarda los números de línea | ✔ |
| `C` | Temas | `F3` | Selector con vista previa | ✖ |
| `i` | Idioma | — | Cambia el idioma de la interfaz | ✔ |

### Ventana (`w`)

| Tecla | Acción | Qué hace | Estado |
| --- | --- | --- | --- |
| `b` | Equilibrado | Reparto por defecto, se guarda | ✔ |
| `e` | Editar | Editor al 70 % | ✔ |
| `d` | Explorar datos | Editor al 25 % | ✔ |
| `m` | Maximizar editor | Oculta el catálogo y enfoca el editor | ✔ |
| `r` | Maximizar resultados | Oculta el catálogo y enfoca la grilla | ✔ |
| `c` | Mostrar / ocultar catálogo | Alterna la visibilidad | ✔ |
| `>` | Catálogo más ancho | +4 columnas | ✖ |
| `<` | Catálogo más estrecho | −4 columnas | ✖ |
| `+` | Editor más ancho | +10 % | ✖ |
| `-` | Resultados más anchos | −10 % | ✔ |

### Salir

| Tecla | Acción | Qué hace |
| --- | --- | --- |
| `q` `q` | Salir | Guarda el espacio de trabajo, cancela tareas y cierra |

---

## 4. Teclas por panel

### Editor SQL (Neovim)

Todo lo no reclamado por §2 llega a Neovim: modos, movimientos, operadores, registros, macros, búsqueda, autocompletado interno. Además:

| Tecla | Efecto |
| --- | --- |
| `Espacio` en NORMAL | Menú líder |
| `gd` en NORMAL | Ir a la definición del objeto bajo el cursor |
| `:` en NORMAL o VISUAL | Aviso; los comandos Ex no se exponen |
| `H` / `L` en NORMAL | Pestaña anterior / siguiente |
| Rueda | Desplaza; no termina una selección |
| Arrastre izquierdo | Selección por caracteres |

### Grilla de resultados

| Tecla | Efecto |
| --- | --- |
| Flechas | Mover celda |
| `Shift+flechas` | Extender selección rectangular |
| `Enter` | Marcar una selección anclada: celda, fila completa o columna completa según el cursor |
| `Ctrl+A` | Seleccionar todo |
| `Esc` | Limpiar selección |
| `Ctrl+N` | Fila siguiente (remapeado, no abre pestaña) |
| `+` / `-` | Ancho de columna |
| `v` | Fijar una fila ancla para copiar el rango hasta el foco |
| `y` | Copiar la selección activa |
| `Y` | Copiar con cabeceras |
| `c` | Copiar la celda actual |
| `r` / `R` | Copiar la fila actual, con o sin cabeceras |
| `s` / `S` | Ordenar por la columna actual, ascendente o descendente |
| `m` | Mensajes técnicos |
| `[` / `]` | Conjunto de resultados anterior / siguiente |
| `e` | Exportar |
| `/` | Buscar en resultados |
| `Espacio` | Menú de resultados |

Durante la recepción de filas la grilla bloquea teclas y rueda (`app.go:166`, `grid.go:124`): hay que detener con `F10`.

### Catálogo

Sin captura propia: se usan las teclas de `tview.List` (flechas, Enter). `Enter` ejecuta la acción del objeto seleccionado: abre su definición en la pestaña actual (⚠ comparte efecto con `Espacio s d`: sobrescribe la pestaña actual). Acciones por `Espacio s *` y `Espacio c i`/`c q`.

### Buscador del catálogo

Campo de texto normal; `Tab`/`Shift+Tab` siguen ciclando paneles cuando no hay lista de sugerencias visible.

---

## 5. Ratón

| Zona | Acción | Efecto | Dónde |
| --- | --- | --- | --- |
| Barra de pestañas | Clic izquierdo | Activa la pestaña | `tab_header.go:115` |
| Barra de pestañas | Clic en `×` | Cierra la pestaña (con las mismas guardas) | `tab_header.go:90` |
| Barra de pestañas | Clic derecho / medio | Nada | `tab_header.go:115` |
| Grilla | Clic izquierdo | Coloca la celda y limpia la selección | `grid_selection.go:149` |
| Grilla | Arrastre con botón izquierdo | Selección rectangular | `grid_selection.go:166` |
| Grilla | Clic en número de fila o cabecera de columna | Marca fila o columna | `grid_selection.go:207` |
| Grilla | Rueda durante la recepción de filas | Bloqueada | `app.go:166` |
| Grilla | Rueda en reposo | Desplazamiento de `tview.Table` (**UNVERIFIED**) | — |
| Diálogos | Clic fuera del diálogo | Lo cierra | `app.go:153` |
| Diálogos | Clic dentro | Lo maneja `tview` (**UNVERIFIED**) | — |
| Lista de sugerencias | Clic | Selecciona la sugerencia | `intellisense.go:42` |
| Editor | Botón izquierdo | Coloca el cursor | `internal/editor/neovim_view.go:87` |
| Editor | Arrastre | Selección por caracteres | `neovim_view.go:130` |
| Editor | Rueda | Desplaza sin perder la selección | `neovim_view.go:118` |
| Catálogo | Clic | Lo maneja `tview.List` (**UNVERIFIED**) | `catalog.go:71` |

Solo se reenvía `Shift` desde el ratón al editor: Alt y Ctrl se descartan a propósito, porque convierten un arrastre en selección por bloques y algunos terminales los informan sin que el usuario los pulse (`neovim_view.go:138`).

---

## 6. Conflictos y deudas detectadas

| # | Hallazgo | Evidencia | Efecto |
| --- | --- | --- | --- |
| 1 | El menú líder descarta toda tecla con modificador, salvo `Y`+Shift en resultados | `leader.go:98`, prueba que lo fija en `leader_test.go:277` | ✖ `f S`, `c A`, `c T`, `u C`, `w +`, `w >`, `w <` y `?` no responden en terminales que informan `ModShift` |
| 2 | `Ver definición` sobrescribe el buffer actual | `session.go:186` frente a la etiqueta en `commands.go:63` | ⚠ Pérdida de lo escrito sin aviso; debería abrir pestaña nueva como `s j` |
| 3 | «Actions palette» anunciada en la ayuda pero sin llamador en producción | `commands.go:77`, `commands.go:145` | ⚠ Ruta muerta |
| 4 | `F4` cableado antes de los atajos configurables | `app.go:483` | ⚠ Un atajo propio en F4 nunca se usa |
| 5 | Con el menú abierto se absorben `F5`, `F9`, `F10`, `Tab`, `Ctrl+N`, `Ctrl+S` | `leader.go:84` | ⚠ Hay que cerrar el menú primero |
| 6 | `Retroceso` en el menú de resultados cierra en vez de volver a la raíz | `leader.go:89` | ⚠ Incoherente con el resto de grupos |
| 7 | El nombre de pestaña de una definición incluía firma y parámetros | `workspace.go:37` | ✔ Corregido: ahora `esquema.nombre.sql` |
| 8 | Objetos sin esquema mostraban un punto inicial (`.vista`) | `workspace.go:37` | ✔ Corregido en la misma función |

---

## 7. Cómo mantener este documento

- Toda entrada nueva del menú va en `internal/ui/commands.go`; si no aparece aquí, el documento está incompleto.
- Atajos globales: `internal/ui/app.go` y `internal/ui/keys.go`.
- Teclas de la grilla: `internal/ui/grid.go` y `internal/ui/grid_selection.go`.
- Ratón: `internal/ui/tab_header.go`, `internal/ui/grid_selection.go`, `internal/editor/neovim_view.go` y el mapa de `app.go:149`.
- Al corregir un hallazgo de §6, cambia su estado y cita la prueba que lo fija.
