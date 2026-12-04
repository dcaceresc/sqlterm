# Instrucciones de SQLTerm

Español (predeterminado) · [English](INSTRUCTIONS.en.md)

Esta guía explica cómo instalar, configurar y usar SQLTerm. El cliente está orientado al flujo personal para el que fue creado, tiene Linux y Windows como plataformas principales y admite SQL Server, MySQL y PostgreSQL.

## Contenido

- [Instalación recomendada](#instalación-recomendada)
- [Automatización local](#automatización-local)
- [Primer flujo de trabajo](#primer-flujo-de-trabajo)
- [Editor y archivos SQL](#editor-y-archivos-sql)
- [Conexiones, perfiles y bases de datos](#conexiones-perfiles-y-bases-de-datos)
- [Catálogo, tablas y rutinas](#catálogo-tablas-y-rutinas)
- [Ejecución y confirmaciones](#ejecución-y-confirmaciones)
- [Resultados, copia y exportación](#resultados-copia-y-exportación)
- [IntelliSense](#intellisense)
- [Interfaz, temas y carpetas](#interfaz-temas-y-carpetas)
- [Atajos](#atajos)
- [Configuración y credenciales](#configuración-y-credenciales)
- [Registro de errores e historial](#registro-de-errores-e-historial)
- [Scripts y comportamiento por motor](#scripts-y-comportamiento-por-motor)
- [Pruebas](#pruebas)
- [Límites conocidos](#límites-conocidos)
- [Estructura del repositorio](#estructura-del-repositorio)

## Instalación recomendada

Instala SQLTerm una vez desde la raíz del repositorio y después ejecútalo desde cualquier carpeta. Go 1.24 o posterior solo es necesario para compilar o instalar desde el código fuente. El binario instalado no necesita Go, pero sí **Neovim 0.11 o posterior**, disponible como `nvim` en `PATH`. Comprueba la dependencia con `nvim --version` antes de iniciar SQLTerm.

```sh
go install ./cmd/sqlterm
sqlterm --version
```

`go install` escribe el ejecutable en `GOBIN` cuando está configurado. En caso contrario, usa el subdirectorio `bin` de la primera entrada de `GOPATH`. Consulta los valores reales de tu entorno con:

```sh
go env GOBIN
go env GOPATH
```

Con el destino de usuario predeterminado, la instalación no requiere `sudo` ni permisos de administrador. Si configuraste otro `GOBIN`, necesitas permiso de escritura en ese directorio. La instalación puede reemplazar una versión anterior de `sqlterm` en el mismo destino. El comando no agrega ni persiste automáticamente ese directorio en `PATH`.

### Linux

El ejecutable se llama `sqlterm`. Si el directorio de instalación todavía no está en `PATH`, este ejemplo determina `GOBIN` o la primera entrada de `GOPATH` y lo agrega solo a la sesión actual, sin reemplazar la configuración ni el resto de `PATH`:

```sh
gobin=$(go env GOBIN)
if [ -n "$gobin" ]; then
  install_dir=$gobin
else
  gopath=$(go env GOPATH)
  install_dir=${gopath%%:*}/bin
fi
case ":$PATH:" in
  *":$install_dir:"*) ;;
  *) export PATH="$install_dir:$PATH" ;;
esac
sqlterm --version
```

Para conservarlo en terminales futuras, agrega por tu cuenta una instrucción con el directorio real, por ejemplo `export PATH="/ruta/real/bin:$PATH"`, al archivo de inicio de tu shell de usuario. No reemplaces el archivo ni modifiques la configuración global del sistema.

En sesiones gráficas X11, copiar al portapapeles puede requerir `xclip` o `xsel`. Guardar credenciales puede requerir Secret Service y una sesión que exponga ese servicio.

### Windows

El ejecutable instalado se llama `sqlterm.exe`, pero se invoca como `sqlterm`. Localiza el directorio con `go env GOBIN` o, si está vacío, usa `bin` bajo la primera entrada mostrada por `go env GOPATH`. Agrega ese directorio al `Path` del usuario desde la configuración de variables de entorno de Windows y vuelve a abrir la terminal; no es necesario modificar el `Path` del sistema ni usar privilegios de administrador.

SQLTerm usa los servicios de Windows disponibles para el portapapeles y el almacén de credenciales. Su disponibilidad también depende de la sesión en la que se ejecute.

### Usar un binario existente sin Go

También puedes colocar en un directorio de tu `PATH` un binario de SQLTerm que corresponda exactamente a tu sistema y arquitectura. Para ejecutarlo no necesitas Go. El repositorio puede generar esos binarios, pero esta guía no presupone que exista una descarga pública.

Para actualizar una instalación hecha desde código, actualiza primero tu copia del repositorio por el medio que elijas y vuelve a ejecutar `go install ./cmd/sqlterm` desde su raíz. SQLTerm no descarga cambios ni actualiza el repositorio automáticamente.

### Alternativas para desarrollo

Para una ejecución puntual desde la raíz del repositorio:

```sh
go run ./cmd/sqlterm
```

Para generar un binario local de desarrollo:

```sh
go build ./cmd/sqlterm
```

Estas alternativas son útiles durante el desarrollo, pero no son necesarias para iniciar normalmente una instalación ya realizada. SQLTerm necesita una terminal interactiva; se recomienda un tamaño de 120×35 o mayor. Los diálogos se adaptan al espacio disponible y no requieren una extensión de editor.

Go permite generar compilaciones para distintos sistemas y arquitecturas, pero no garantiza por sí solo toda la funcionalidad en tiempo de ejecución. Linux y Windows son los destinos principales; macOS se conserva como destino adicional de compilación. La compatibilidad práctica depende también del terminal, el portapapeles, el almacén de credenciales, las dependencias de la sesión, los controladores, la red y los servidores de bases de datos disponibles.

## Automatización local

La automatización portátil del repositorio se ejecuta con Go y no requiere PowerShell ni Bash:

```sh
go run ./scripts build
go run ./scripts check
go run ./scripts check -integration
```

`build` genera, en este orden, binarios para Windows, Linux y macOS, cada uno para `amd64` y `arm64`, con CGO desactivado. Los resultados se guardan en `dist/sqlterm-<sistema>-<arquitectura>`; solo los binarios de Windows usan el sufijo `.exe`.

`check` ejecuta `go test ./...` y después `go vet ./...`. La opción `-integration` añade las pruebas de `internal/db`; úsala únicamente con perfiles y bases desechables, nunca con datos reales o de producción.

Estas automatizaciones configuran cachés locales de Go bajo `.cache/build`, `.cache/go` y `.cache/mod` solo para sus procesos secundarios. Los comandos manuales de Go siguen disponibles para compilaciones y comprobaciones individuales.

## Primer flujo de trabajo

1. Pulsa **F2**, selecciona una carpeta y usa **a** o **Añadir conexión**.
2. Completa motor, servidor, base y usuario. **Folder** indica la carpeta lógica del perfil.
3. Introduce la contraseña en el campo oculto. **Test connection** verifica los datos sin guardar el perfil ni la contraseña; durante la prueba cambia a **Cancel test** y la conexión temporal se cierra al terminar.
4. Guarda y selecciona el perfil. Si cambias motor, servidor, puerto efectivo o usuario de un perfil con credencial guardada, vuelve a introducir la contraseña antes de probar o guardar.
5. Pulsa **F6** para buscar un procedimiento, función, tabla o vista por texto continuo en el nombre, esquema o tipo. Separa los términos con espacios (por ejemplo, `dbo procedure`). El selector también permite filtrar por tipo.
6. **Enter** abre la definición del objeto. En rutinas, **F9** abre el formulario de parámetros y permite usar un valor, `NULL` o el valor predeterminado cuando el catálogo o la definición lo permite.
7. Ejecuta la rutina desde el formulario. `[` y `]` cambian entre conjuntos, incluidos los parámetros de salida y el retorno cuando el motor los ofrece.
8. Para editar una definición, pulsa **F7**, entra en INSERT con `i`, escribe y vuelve a NORMAL con **Esc**. **Espacio c A** muestra los cambios y el SQL exacto antes de aplicarlo.

**Espacio c t** genera una plantilla de procedimiento. Revísala y usa **Espacio c A** para aplicarla; una aplicación correcta actualiza el catálogo. Si guardas el archivo antes de aplicar, la comparación conserva como referencia la definición leída del servidor.

En la barra superior, haz clic en el nombre de una pestaña para seleccionarla o en su **×** para cerrarla. El contexto de conexión queda a la derecha en la misma fila. Si falta espacio, la barra da prioridad a la pestaña activa y recorta el texto u oculta otras pestañas sin cerrarlas.

Para consultas libres, **Ctrl+N** o **Espacio f n** crea otra pestaña con conexión independiente. **F5** ejecuta la selección o el documento completo. Solo se ejecuta una sentencia a la vez por pestaña, mientras que otras pestañas pueden trabajar en paralelo.

## Editor y archivos SQL

### Modos y selección

El panel SQL usa un proceso **Neovim real por pestaña**, iniciado con `--embed --clean -i NONE -n`. No carga ni modifica tu configuración personal de LazyVim y no conserva swap, shada ni historial de deshacer en disco. Neovim controla los modos, movimientos, registros y deshacer; SQLTerm conserva las conexiones, resultados y las acciones de archivos y ejecución.

Controles principales:

- `i a I A o`: insertar.
- **Esc**: volver a NORMAL.
- `v`: iniciar selección VISUAL por caracteres.
- `V` (mayúscula): seleccionar la línea lógica completa, incluido su salto de línea si existe; `j` y `k` extienden la selección por líneas.
- `gg`: ir al inicio del archivo; `G`: ir al final. `ggVG` selecciona todo el archivo.
- `hjkl`, `w b`, `0 $`: mover el cursor.
- `yy` y `dd`: copiar o cortar una línea.
- `y` y `d`: copiar o cortar la selección y volver a NORMAL.
- `x`: borrar; `p`: pegar; `u`: deshacer.
- **Ctrl+R** en NORMAL: rehacer.
- `/`: buscar con vuelta al inicio.

La selección sigue la semántica nativa de Neovim: `v` incluye el carácter actual y `V` selecciona líneas completas. `y` escribe en el portapapeles del sistema y vuelve a NORMAL; Ctrl+C copia la selección al portapapeles sin cambiar el modo ni la selección. Usa Ctrl+S y Ctrl+Shift+S para guardar desde SQLTerm: el buffer de Neovim es temporal y no tiene una ruta propia.

Cada pestaña SQL es un Neovim aislado sin registros compartidos. Al copiar con `y` el texto va al portapapeles del sistema, y al activar una pestaña SQLTerm siembra su registro sin nombre desde ese portapapeles: `p` y Ctrl+V pegan lo copiado en otra pestaña.

Ir a la definición tiene tres caminos: Ctrl+., `gd` en modo NORMAL y Espacio s j. Usa `gd` cuando tu terminal no distinga Ctrl+.: algunos terminales y distribuciones de teclado entregan Ctrl+. como `:`, y entonces SQLTerm solo puede mostrar el aviso de comandos Ex desactivados.

En Windows Terminal, el backend actualizado usa pegado delimitado: Ctrl+V interceptado por la terminal llega como texto literal, no como comandos Vim, y no activa INSERT desde NORMAL. Cuando Ctrl+V llega como una tecla normal a Neovim, conserva su significado nativo de selección visual por bloques. La ejecución SQL no admite selecciones por bloques: al ejecutar o guardar con una, muestra un aviso y no ejecuta el documento ni sobrescribe el archivo.

Los atajos globales de SQLTerm (F1–F10, Ctrl+S, Ctrl+Shift+S, Ctrl+O, Ctrl+C, Ctrl+N, Alt+Z) mantienen prioridad. El inventario completo de controles —atajos globales, menú Espacio, teclas por panel, ratón y las incoherencias pendientes— está en `CONTROLS.md`. Con el editor en modo NORMAL, Espacio abre el menú jerárquico; pulsa las letras del grupo y la acción, o Esc para cerrar. En INSERT, Espacio sigue escribiendo espacios. F11 y Ctrl+P ya no abren acciones; Ctrl+P conserva su función nativa y de navegación en IntelliSense. Los demás comandos del editor los interpreta Neovim. La sesión está aislada de tu configuración, pero el editor integrado no es un sandbox.

Si falta `nvim`, el inicio falla con un error; no se sustituye silenciosamente por el editor emulado. Si el hijo termina, se conserva el último texto confirmado y se bloquean guardado y ejecución desde datos obsoletos. Los errores al cargar texto no cambian la ruta ni el estado de guardado.

**Alt+Z** activa o desactiva el ajuste visual de línea sin modificar el contenido. La barra inferior muestra el modo del editor y, después de iniciar una consulta, el tiempo de ejecución. Los avisos aparecen junto al modo del editor sin reemplazar los atajos de ayuda. La paleta permite mostrar u ocultar los números de línea. Estas preferencias se guardan y se aplican a todas las pestañas.

El resaltado distingue palabras reservadas, cadenas y números. Los delimitadores de identificadores no se colorean como cadenas. El dibujo respeta la selección y el ajuste de línea, y no modifica el SQL ni el historial de deshacer.

El editor integrado no abre la línea de comandos Ex con `:`. En INSERT, `:` se escribe normalmente; la búsqueda con `/` o `?` sigue disponible. Usa **F1** para la ayuda, **Espacio b d** para cerrar la pestaña y **Espacio q q** para salir.

### Selección y ejecución

**F5** ejecuta el texto seleccionado; si no hay selección, ejecuta el documento. Las acciones de comentar o copiar no ejecutan SQL.

Neovim alterna comentarios SQL con `--`: en NORMAL, `gcc` actúa sobre la línea actual y `gc` seguido de un movimiento actúa sobre un rango (por ejemplo, `gcj` incluye la línea siguiente). En VISUAL, selecciona texto y pulsa `gc` para alternar el comentario de las líneas seleccionadas. Usa `u` en NORMAL para deshacer.

Para alternar comentarios en todo el documento, selecciona todas las líneas con `ggVG` y pulsa `gc`.

Las líneas comentadas se muestran atenuadas, excepto marcadores dentro de cadenas o cuerpos con dollar quoting. El color es solo visual.

### Abrir, guardar y confirmar cambios

Al abrir un archivo SQL, los saltos CRLF de Windows se muestran como saltos normales, sin `^M`. Al guardar se conserva CRLF si el archivo usaba ese formato de manera uniforme; si mezclaba LF y CRLF, se guarda con LF.

**Ctrl+O** o **Espacio f e** abre el explorador integrado. **Enter** entra en carpetas o abre un archivo, `[..]` sube al nivel superior, Tab y Shift+Tab cambian de campo y **Esc** cancela. Se muestran todos los archivos para admitir scripts sin extensión `.sql`. La apertura admite archivos de hasta 8 MiB; si falla, conserva el documento actual.

**Ctrl+Shift+S** abre **Guardar SQL como / Save SQL as** cuando la terminal distingue la combinación. Algunas terminales pueden comunicarla como **Ctrl+S**; en ese caso se realiza el guardado normal. **Ctrl+S** guarda directamente cuando el archivo ya tiene ruta y abre el diálogo de guardado cuando todavía no la tiene.

El diálogo solicita confirmación antes de sobrescribir otro archivo. Cada guardado correcto recuerda la carpeta durante la sesión: el siguiente guardado como empieza allí y conserva el nombre de la pestaña, o propone `query.sql` para una pestaña nueva. La carpeta no se conserva entre sesiones. Si deja de existir, se usa la carpeta del archivo actual o el directorio de trabajo. El diálogo no crea carpetas.

Cerrar una pestaña o reemplazar SQL solicita confirmación cuando existen cambios sin guardar. Al salir normalmente con **Espacio q q**, SQLTerm conserva las pestañas SQL y cuál estaba activa, sin guardar los archivos `.sql` ni restablecer conexiones. Los borradores siguen marcados como no guardados. El caché `<config>.workspace.json` queda junto a la configuración y contiene texto SQL, que puede incluir datos sensibles. El caché no se actualiza si se termina el proceso abruptamente. Las operaciones que generan una plantilla también confirman antes de reemplazar SQL modificado.

### Copiar SQL

Con foco en el editor, selecciona texto y pulsa **Ctrl+C** para copiarlo literalmente al portapapeles del sistema, conservando Unicode y saltos de línea. No añade cabeceras, formato TSV ni protección para hojas de cálculo; tampoco modifica el documento, la selección, el historial o el estado de guardado, ni ejecuta SQL.

Sin selección, se muestra un aviso y no se sobrescribe el portapapeles. Un carácter NUL se representa como `\0` solo en la copia y genera un aviso. Los errores se muestran en la barra de estado. La copia se procesa fuera del bucle de interfaz y no inicia otra copia SQL mientras la anterior sigue activa.

El acceso al portapapeles requiere un backend compatible con el sistema y la sesión gráfica o de terminal utilizada. En sesiones basadas en X11 puede requerirse `xclip` o `xsel`.

## Conexiones, perfiles y bases de datos

### Perfiles y prueba de conexión

Los perfiles incluyen motor, servidor, puerto, base, usuario, entorno, carpeta lógica y opciones de cifrado. El formulario muestra el puerto predeterminado del motor y lo actualiza al cambiar de motor si estaba vacío o conservaba el valor habitual; un puerto personalizado se mantiene. Un puerto `0` usa 1433, 3306 o 5432 según el motor.

**Test connection** no guarda cambios. La prueba puede cancelarse y siempre cierra su conexión temporal. Al editar nombre, carpeta o base, una contraseña vacía conserva la credencial guardada; al cambiar el endpoint efectivo se exige introducirla otra vez para impedir que se reutilice con otro destino.

### Base de datos opcional

Un perfil puede tener **Database** vacío. Al conectar, el explorador muestra las bases disponibles para ese usuario. **Enter** selecciona una y carga sus objetos; **F4** o **Espacio d b** permiten cambiarla después.

La selección pertenece a la pestaña y no modifica el perfil. Cada cambio abre una conexión nueva, mantiene el SQL y limpia resultados y metadatos de la base anterior. Si la nueva conexión falla, se mantiene la sesión previa. El estado transaccional no se conserva entre conexiones.

Hasta elegir una base no se permite ejecutar SQL, aplicar definiciones ni invocar rutinas. SQL Server usa `master` para enumerar bases, PostgreSQL necesita una conexión inicial a `postgres` y MySQL puede conectarse sin base. El usuario necesita acceso a la base inicial y permisos para enumerar las disponibles; si no los tiene, configura una base explícita.

### Carpetas y favoritos

**F2** organiza perfiles en carpetas lógicas, inicialmente DEV, QA y PROD. Admiten subcarpetas como `DEV/Ventas`; no son directorios del sistema. Los perfiles sin carpeta permanecen en la raíz.

Con foco en el árbol:

| Tecla | Acción |
| --- | --- |
| Enter | Conectar o expandir/contraer una carpeta (sin atajos con ←/→ ni Space) |
| a | Añadir un perfil en la carpeta seleccionada |
| n | Crear una carpeta o subcarpeta |
| e | Editar el perfil o la carpeta seleccionada |
| r | Abrir el mismo editor de carpetas |
| d | Eliminar una carpeta sin conexiones y sus subcarpetas vacías |
| / | Buscar por nombre, carpeta, motor, servidor o base |
| Tab / Shift+Tab | Recorrer búsqueda, árbol y botones |

Usa **Nombre**, **Grupo padre** y **Color** para crear o editar una carpeta. Elige **(Raíz)** para una carpeta de nivel superior. Al renombrar o mover una carpeta se conservan sus descendientes y las conexiones abiertas. **Predeterminado** conserva el acento del tema en el árbol y el indicador rojo anaranjado de PROD en el espacio de trabajo, salvo que se haya elegido un color de carpeta. En el espacio de trabajo se usa el color configurado más cercano. El color no afecta a las confirmaciones: la política de producción sigue usando el nombre de la carpeta de nivel superior, por lo que mover una conexión dentro o fuera de PROD puede cambiar si se pide confirmación.

Para mover un perfil, cambia **Folder**; dejarlo vacío lo devuelve a la raíz. Se permite el mismo nombre en distintas carpetas. Las credenciales conservan su referencia al mover o renombrar y la carpeta nunca cambia la base real de una sesión.

Pulsa `f` o **★ Favorito** para alternar un perfil favorito. Los favoritos se muestran en una sección superior, conservan su carpeta original y persisten entre sesiones.

## Catálogo, tablas y rutinas

El catálogo agrupa objetos por esquema y tipo. La búsqueda usa nombre, esquema y tipo y se conserva por pestaña. La paleta puede cambiar a lista plana, insertar el nombre con las comillas del motor, generar un `SELECT` para tablas o vistas e invocar una rutina. Un `SELECT` generado no se ejecuta automáticamente.

### Tablas

**Espacio c T** pide un nombre y prepara un `CREATE TABLE` sin ejecutarlo. Incluye una clave primaria `id` autogenerada y una columna `name`, adaptadas al motor. Usa `dbo` en SQL Server, `public` en PostgreSQL y la base seleccionada en MySQL. Requiere conexión y, para MySQL, una base activa.

Un clic o **Enter** sobre una tabla abre una definición `CREATE TABLE` para inspección. MySQL usa `SHOW CREATE TABLE`; SQL Server y PostgreSQL reconstruyen columnas, restricciones e índices desde los metadatos visibles.

Estas definiciones no son copias de seguridad ni migraciones completas: no incluyen permisos, triggers ni todas las opciones físicas. PostgreSQL no reconstruye tablas particionadas, heredadas o externas. SQL Server no reconstruye opciones especiales como tablas temporales del sistema, índices columnstore o particionado. **Aplicar definición** no modifica tablas; no ejecutes el `CREATE TABLE` sobre una tabla existente.

Los `SELECT` generados no añaden un límite fijo; usan la recepción incremental y respetan el esquema y las comillas del motor.

### Procedimientos y funciones

**F9** invoca el objeto seleccionado. Los valores se envían mediante el driver:

- SQL Server declara variables con longitud, precisión y escala del catálogo y devuelve salidas y `RETURN_STATUS` como conjunto adicional.
- PostgreSQL usa tipos explícitos para resolver sobrecargas y distingue `CALL` de funciones.
- MySQL usa variables de sesión para `OUT` e `INOUT` y las consulta al finalizar `CALL`.

**Espacio c A** revisa la diferencia y el SQL exacto antes de aplicar una rutina. SQL Server usa `ALTER` para objetos abiertos. PostgreSQL usa `CREATE OR REPLACE`; cambiar tipos de entrada puede crear otra sobrecarga y conservar la original. MySQL necesita `DROP` y `CREATE`: la revisión advierte que no es atómico y que quizá sea necesario restaurar permisos. Si falla `CREATE`, el editor conserva el código para corregirlo.

Actualizar el catálogo con **Espacio d r** permite encontrar objetos recién creados y limpia la caché de columnas cuando cambia el esquema.

## Ejecución y confirmaciones

### Comandos y estado

**F5** ejecuta SQL, **F9** invoca una rutina y **F10** cancela la operación activa. El destino permanece en la barra superior. El encabezado de Resultados avisa si quedaron filas parciales tras un error o una cancelación, o si las filas corresponden al SQL anterior.

La paleta ofrece **Execution confirmations**:

- Desactivadas, que es el valor predeterminado.
- Confirmación de escrituras probables en PROD.
- Confirmación en cada ejecución con F5.

La detección de escrituras es heurística: no garantiza seguridad, solo lectura ni identificación perfecta de efectos secundarios. Revisa siempre el SQL y los permisos de la cuenta.

### Recepción incremental

La lectura es continua y no requiere desplazarse para pedir más filas. Mientras se ejecuta, la grilla permanece en las primeras filas y muestra el contador de filas recibidas y el tiempo transcurrido. Al terminar se pueden recorrer todos los resultados. **F10** cancela la lectura y conserva las filas que ya llegaron; copiar, ordenar o exportar requiere que la ejecución haya terminado.

## Resultados, copia y exportación

### Navegación y selección

En resultados:

- Haz clic en una celda de datos para enfocarla. Pulsa **Enter** para marcar la celda, columna o fila enfocada; hacer clic en una cabecera de columna o en el número de fila también la marca. **Ctrl+C** o **y** copia sin cabeceras ni números de fila.
- `/` busca.
- `s` y `S` ordenan localmente la columna en sentido ascendente o descendente.
- `m` muestra mensajes.
- `[` y `]` cambian de conjunto.
- `e` abre la exportación.

La ordenación es léxica, coloca `NULL` primero al ascender y solo actúa sobre las filas recibidas. La exportación conserva el orden original del servidor.

En SQL Server, los valores `uniqueidentifier` se muestran como GUID legibles, también en resultados de rutinas. Otras columnas binarias no se interpretan como GUID solo por tener 16 bytes. Una longitud binaria inválida produce un error de lectura en lugar de texto ilegible.

### Copia segura y literal

| Tecla | Acción |
| --- | --- |
| Ctrl+C / y | Copiar la celda, fila o columna marcada |
| Y | Copiar con cabeceras la selección o la celda, fila o columna enfocada |
| r / R | Copiar la fila sin / con cabeceras |
| c | Copiar la celda |
| v | Iniciar o quitar una selección de filas |
| + / - | Ampliar o reducir la columna activa |

Pulsa **Espacio** en la grilla enfocada para abrir Resultados directamente, o **Espacio r** desde el editor en modo NORMAL. En ambos menús, **Y** copia con cabeceras, **h** copia solo las cabeceras y **v** inicia o quita un rango de filas completas. Usa las flechas en la grilla para ampliar el rango.

El modo seguro es el predeterminado. Antepone `'` al texto cuyo primer carácter significativo sea `=`, `+`, `-` o `@`, tanto en cabeceras como en valores, para reducir la ejecución de fórmulas al pegar en una hoja de cálculo. También protege valores como `-42`. Usa **Literal** solo si necesitas el texto exacto y confías en los datos.

La transformación afecta únicamente a la salida. `NULL` se representa como `\N` y NUL como `\0`. Los fallos del portapapeles se muestran sin cerrar la aplicación.

### Exportación y almacenamiento

Usa **Shift+flechas** o arrastra para marcar un rectángulo. Pulsa **`e`** para exportar: el alcance predeterminado es **Selección** si hay una selección activa o **Resultado completo** si no la hay. Si hay una selección activa, puedes cambiar al resultado completo antes de guardar. La exportación respeta el orden visible. Elige **CSV seguro**, **CSV literal**, **JSON** o **Excel (.xlsx)**, con independencia del sufijo del archivo. Luego abre el mismo navegador de archivos de Abrir y Guardar para elegir carpeta y nombre. Recuerda la carpeta de la última exportación exitosa incluso tras reiniciar, sin modificar la carpeta usada para guardar SQL. La exportación exige un archivo nuevo, no sobrescribe uno existente y elimina la salida parcial de una exportación cancelada.

Ambos modos de CSV exportados desde Resultados comienzan con una marca de orden de bytes (BOM) UTF-8 para que Excel muestre correctamente los acentos y otros caracteres especiales al abrir el archivo directamente. CSV seguro aplica la protección para hojas de cálculo a cabeceras y celdas. CSV literal conserva el texto y advierte sobre datos no confiables. Ambos usan `\N` para SQL NULL y escapan textos que comienzan con `\` para distinguir NULL, cadena vacía y el texto literal `\N`.

JSON usa `{"columns":[...],"rows":[[...]]}`, conserva nombres repetidos, representa SQL NULL como `null` y los demás valores como texto.

Cada conjunto se almacena en una carpeta temporal privada con un índice de offsets. La cuadrícula carga páginas de hasta 128 filas. Cambiar de consulta, cerrar una pestaña o salir normalmente elimina estos archivos; un cierre forzado puede dejar carpetas `sqlterm-results-*` en el directorio temporal del sistema. La ordenación mantiene en memoria solo índices y la exportación recorre el conjunto sin cargarlo completo.

## IntelliSense

Al iniciar, SQLTerm muestra su bienvenida en la barra de estado y mantiene el SQL vacío; no muestra la introducción de Neovim. Actualmente no restaura pestañas ni archivos de una ejecución anterior. Abre tus archivos con **Ctrl+O**.

Con el cursor sobre el nombre de una tabla, procedimiento, función o vista, **Ctrl+.** abre su definición en otra pestaña conectada a la misma base. No se ejecuta el SQL del editor ni se cambia la pestaña original. La búsqueda usa el catálogo de la base actual; si el nombre coincide en varios esquemas, usa `esquema.objeto`. Si tu terminal no reconoce **Ctrl+.**, usa **Espacio s j** en NORMAL.

En INSERT aparecen sugerencias después de escribir dos caracteres o un punto. **Ctrl+Space** las abre manualmente. Las flechas o **Ctrl+N/P** recorren la lista; **Tab** o **Enter** aceptan y **Esc** la cierra y vuelve a NORMAL.

Se sugieren palabras del dialecto, esquemas, tablas, vistas y rutinas con firma. Sin conexión solo hay palabras SQL. Los objetos y columnas requieren catálogo. SQLTerm reconoce referencias y alias simples en `FROM`, `JOIN`, `UPDATE` e `INTO`, y obtiene columnas cuando son necesarias.

En SQL Server, después de `EXEC procedimiento `, con un espacio final, sugiere parámetros nombrados. Tras una coma vuelve a ofrecerlos. Escribir `@` o un prefijo filtra y aceptar inserta `@parametro = `. La lista no se abre automáticamente en un valor vacío después de `=`. El procedimiento debe estar en el catálogo activo; actualízalo con **Espacio d r**.

Las sugerencias no ejecutan el SQL. No constituyen un servidor de lenguaje ni un analizador semántico completo: no infieren columnas de CTE o subconsultas complejas ni ofrecen diagnósticos equivalentes a una herramienta especializada.

## Interfaz, temas y carpetas

La barra superior muestra entorno, conexión, base y estado. PROD se destaca con texto y color. **Espacio w** cambia la distribución, ajusta proporciones, oculta el catálogo o maximiza paneles; la distribución se guarda. En terminales pequeñas se muestra un panel a la vez y **F6**, **F7** y **F8** cambian entre objetos, editor y resultados.

**Tab** recorre los controles visibles: editor → resultados → búsqueda del catálogo → tipo → objetos → editor. **Shift+Tab** va en sentido inverso. Se omiten los paneles ocultos; usa **F6**, **F7** o **F8** para mostrarlos. En el editor en modo INSERT, Tab conserva su función de edición o IntelliSense.

**F1** abre ayuda contextual con secciones y búsqueda. Los selectores de conexiones, temas y bases se cancelan con un clic fuera, **Esc** o **Ctrl+C**. Cambiar de panel los cierra. Cancelar el selector de temas revierte la vista previa.

### Temas

**F3** o **Espacio u C** abre el selector de temas. **Espacio c t** sigue reservado para la plantilla de procedimientos. Las flechas muestran una vista previa y **Enter** guarda. El selector muestra una consulta de ejemplo con los colores del tema resaltado, sin ejecutarla ni modificar el editor. Cerrar sin guardar restaura el tema anterior.

**F2**, **F3** y **F4** abren con el foco en la lista. Pulsa **/** para filtrar; **Enter** elige el elemento resaltado. **Esc** desde la búsqueda limpia el filtro y vuelve a la lista; desde la lista cierra el selector.

Se incluyen Tokyo Night, Rosé Pine, Nord, Gruvbox, Light, Classic, Dracula, Solarized Light, Catppuccin Mocha y Everforest. El tema cambia paneles, editor, resultados, formularios y diálogos sin desconectar ni reemplazar SQL. La elección persiste. El campo JSON `theme` acepta `tokyo-night`, `rose-pine`, `nord`, `gruvbox`, `light`, `classic`, `dracula`, `solarized-light`, `catppuccin-mocha` o `everforest`; un valor desconocido usa Tokyo Night.

La forma del cursor intenta cambiar de bloque en NORMAL y VISUAL a barra en INSERT, pero depende del soporte del terminal. El indicador de modo y el borde permanecen visibles. No se requieren iconos ni una fuente especial.

### Idioma

**Espacio u i** ofrece **Language / Idioma**. Los mensajes técnicos del motor, el SQL, los identificadores y los valores no se traducen.

## Atajos

| Tecla | Acción |
| --- | --- |
| F1 / F2 | Ayuda / conexiones |
| F3 / Espacio u C | Temas con vista previa |
| F4 | Seleccionar o cambiar base |
| F5 / F9 / F10 | Ejecutar / invocar / cancelar |
| F6 / F7 / F8 | Objetos / editor / resultados |
| Tab / Shift+Tab | Siguiente / anterior control visible (excepto en el editor en modo INSERT) |
| Espacio (editor en NORMAL) | Menú jerárquico de acciones |
| Ctrl+Space | Abrir IntelliSense |
| Ctrl+. / Espacio s j en NORMAL | Ir a la definición del objeto bajo el cursor en otra pestaña |
| Alt+Z | Alternar ajuste de línea |
| `gcc` / `gc` con movimiento / `gc` en VISUAL | Alternar comentarios en la línea actual / rango / selección |
| Ctrl+O / Ctrl+S / Ctrl+N | Abrir / guardar / nueva pestaña |
| Ctrl+Shift+S | Guardar como |
| Ctrl+C | Copiar texto seleccionado o resultado marcado |
| Espacio b d | Cerrar la pestaña actual (confirma si hay cambios sin guardar) |
| Espacio q q | Salir y conservar los borradores |
| `Shift+H` / `Shift+L` en NORMAL | Pestaña anterior / siguiente (navegación circular) |

### Menú de Espacio

Con el editor enfocado en NORMAL, pulsa **Espacio**, el grupo y la acción. Cada prefijo muestra las siguientes teclas disponibles en un panel a la derecha, sin abrir un diálogo modal ni quitar el foco al editor. El panel no cambia el SQL ni el cursor y desaparece al ejecutar una acción o cancelar. Las mayúsculas distinguen acciones. **Esc** cancela; **Retroceso** vuelve al grupo anterior. En INSERT, Espacio sigue escribiendo espacios. F11 y Ctrl+P no abren menús; Ctrl+P conserva la navegación de sugerencias.

| Grupo | Acciones después de Espacio |
| --- | --- |
| `f` Archivos | `e` explorar archivos · `n` nueva sesión · `s` guardar · `S` guardar como |
| `b` Pestañas | `d` cerrar pestaña |
| `c` Código | `x` ejecutar · `A` revisar/aplicar definición · `p` invocar rutina · `t` plantilla de rutina · `T` plantilla de tabla · `i` insertar nombre de objeto · `q` generar SELECT |
| `d` Conexiones | `c` perfiles · `b` cambiar base · `d` desconectar · `r` actualizar catálogo · `e` confirmaciones |
| `s` Explorar | `o` buscar objetos · `d` ver definición · `g` catálogo agrupado/plano · `h` historial |
| `r` Resultados | `y` copiar · `Y` copiar con cabeceras · `h` copiar solo cabeceras · `v` alternar rango de filas · `e` exportar · `m` mensajes técnicos |
| `u` Preferencias | `w` ajuste de línea · `l` números · `C` tema · `i` idioma |
| `w` Distribución | `b` equilibrada · `e` edición · `d` exploración · `m` maximizar editor · `r` maximizar resultados · `c` mostrar/ocultar catálogo · `>` / `<` ancho del catálogo ±4 columnas · `+` / `-` dar espacio al editor/resultados ±10 puntos porcentuales |
| Generales | `?` ayuda · `x` cancelar operación · `q q` salir |

**Espacio w b** restaura la vista equilibrada tras maximizar.

`keys` permite alias globales con nombres de teclas especiales de tcell, por ejemplo `"run": "Ctrl-E"` o `"apply": "F12"`. Las acciones admitidas son `run`, `connect`, `invoke`, `cancel`, `help`, `save`, `open`, `new`, `apply`, `refresh`, `theme`, `database` y `complete`. F4 queda reservado para bases. F11 y Ctrl-P no se admiten como alias de acciones. Los alias tienen prioridad y los atajos predeterminados restantes continúan activos.

## Configuración y credenciales

La configuración predeterminada se encuentra en:

```text
os.UserConfigDir()/sqlterm/config.json
```

Para usar otro archivo con la instalación recomendada:

```sh
sqlterm --config examples/config.json
```

La ruta relativa `examples/config.json` funciona al ejecutar el comando desde la copia del repositorio. Desde otra carpeta, proporciona la ruta absoluta o una ruta relativa válida al archivo que quieras usar. El ejemplo contiene perfiles locales; los motores se identifican como `sqlserver`, `mysql` y `postgres`.

### Cifrado y certificados

El formulario contiene **Encrypt connection** y **Trust server certificate**. El cifrado está activado de forma predeterminada; confiar en el certificado es una decisión independiente. En JSON se guardan `encrypt` y `trust_server_certificate`.

Si aparece `x509: certificate signed by unknown authority`, el servidor presenta un certificado cuya autoridad no reconoce el sistema:

- Si verificaste que es el servidor esperado, puedes activar **Trust server certificate** manteniendo **Encrypt connection**. La conexión sigue cifrada, pero el certificado no se valida.
- Para validar sin esa opción, instala la autoridad certificadora correspondiente en el almacén de confianza del sistema.

SQLTerm nunca activa automáticamente la confianza. Edita el perfil, revisa el endpoint y vuelve a conectar. Confiar en un certificado sin validar reduce la protección frente a suplantación.

### Almacén de credenciales

Las contraseñas se guardan mediante el almacén de credenciales del sistema. El JSON contiene un `credential_id`, no la contraseña. Eliminar un perfil elimina también su credencial. Si el almacén no está disponible, la aplicación informa el error y no guarda la contraseña en texto plano.

La disponibilidad y configuración del almacén dependen del sistema y de la sesión; algunos entornos requieren un servicio compatible como Secret Service. Los perfiles antiguos continúan siendo compatibles y `password_env` se admite en archivos existentes.

Los errores de conexión ocultan la contraseña conocida, incluso cuando aparece codificada dentro de una URL o DSN. Cambiar motor, servidor, puerto efectivo o usuario invalida la asociación anterior y exige volver a introducir la contraseña.

## Registro de errores e historial

### Registro de errores

Los errores técnicos completos se anexan a `sqlterm-errors.log`, junto al archivo de configuración seleccionado, incluso al usar `--config`. El archivo se crea solo cuando ocurre un error y SQLTerm no lo rota. El usuario debe eliminarlo manualmente cuando ya no sea necesario.

SQLTerm redacta contraseñas conocidas y sus formas codificadas. No agrega por separado SQL, resultados, configuración o DSN, pero el texto devuelto por un servidor puede contener fragmentos de SQL o datos. Revisa el archivo antes de compartirlo y elimínalo si contiene información sensible.

### Historial opcional

El historial está desactivado por defecto. **Espacio s h** permite activarlo; se guarda como `history.json` junto a los datos del perfil y conserva como máximo 200 consultas.

El historial puede incluir literales sensibles escritos en SQL. Los valores del formulario de invocación se excluyen. Las actualizaciones reemplazan el archivo de forma atómica y se coordinan entre procesos que comparten la misma ruta. Desactivar el historial conserva lo existente; **Clear history** lo elimina. El contenido del editor no se guarda automáticamente al salir.

## Scripts y comportamiento por motor

- SQL Server conserva el lote y reconoce `GO` y `GO n`, hasta 1000, en líneas independientes fuera de cadenas y comentarios.
- MySQL reconoce `DELIMITER` al crear rutinas. Aplicar una definición envía el cuerpo completo sin necesitar esa directiva.
- PostgreSQL reconoce cuerpos dollar-quoted, comentarios anidados y cadenas `E''`.
- El separador no se implementa con un simple `strings.Split(";")`.

Las transacciones siguen las reglas del servidor. Usa `BEGIN`, `COMMIT` y `ROLLBACK` explícitamente. Cambiar de base abre otra conexión y pierde el estado temporal de la anterior. No existen reintentos automáticos de escrituras.

Los parámetros del formulario son texto o `NULL` y el servidor realiza la conversión. Los parámetros tabulares de SQL Server y tipos compuestos que requieren carga especial deben invocarse mediante SQL. Los arrays de PostgreSQL se introducen en representación textual y los cursores devueltos requieren `FETCH` explícito.

## Pruebas

Las pruebas de Neovim usan procesos aislados y se omiten si `nvim` no está instalado; esa omisión no acredita la integración real. Con Neovim instalado, `go test ./internal/nvim ./internal/editor ./internal/ui -count=1` cubre el motor y su integración.

Para comprobar el transporte nativo en Windows Terminal, ejecuta `./scripts/verify-windows-terminal.ps1` desde PowerShell y sigue sus indicaciones de pegado, teclas, mouse y redimensionado. Es una comprobación interactiva opcional; las pruebas automáticas del parser no sustituyen esa evidencia ni prueban la restauración real de consola.

Para las comprobaciones habituales:

```sh
go test ./...
go vet ./...
```

Si el entorno y las dependencias lo permiten, también puede usarse:

```sh
go test -race ./...
```

Las pruebas de integración se omiten salvo que se configuren bases desechables. Crean y eliminan procedimientos y tablas con nombres únicos: **no uses servidores ni bases de producción**.

Cada motor se activa con variables de entorno independientes:

- `SQLTERM_TEST_POSTGRES_PROFILE` y `SQLTERM_TEST_POSTGRES_PASSWORD`.
- `SQLTERM_TEST_SQLSERVER_PROFILE` y `SQLTERM_TEST_SQLSERVER_PASSWORD`.
- `SQLTERM_TEST_MYSQL_PROFILE` y `SQLTERM_TEST_MYSQL_PASSWORD`.

Configura la variable `*_PROFILE` con un objeto JSON que incluya el host, puerto, base desechable, usuario y opciones de conexión que correspondan. Configura `*_PASSWORD` por separado. Usa los mecanismos de variables de entorno de tu terminal y evita persistir credenciales en el repositorio.

La automatización del repositorio ejecuta pruebas de Go en varios entornos y proporciona servicios desechables para los tres motores. Esto verifica la orientación de compilación y el flujo automatizado; no demuestra por sí solo la compatibilidad real con cada terminal, almacén de credenciales, dependencia nativa, red o servidor existente.

## Límites conocidos

- El alcance se orienta a SQL Server, MySQL 8.0+ y PostgreSQL 14+.
- La integración automatizada usa versiones concretas; otras versiones necesitan validación real.
- La autenticación disponible es usuario y contraseña.
- El usuario conectado solo puede ver y operar objetos permitidos por sus privilegios. Las definiciones cifradas o sin permiso se muestran como inaccesibles.
- El editor ofrece modos Vim básicos, no una implementación completa de Neovim.
- IntelliSense depende del catálogo y no realiza análisis semántico avanzado ni búsqueda dentro de todas las definiciones.
- La compatibilidad SQL depende del dialecto y de los modos del servidor. El lexer no se adapta a `NO_BACKSLASH_ESCAPES` ni a `standard_conforming_strings=off`.
- Los cuerpos de rutinas PostgreSQL deben usar dollar quoting o cadenas. Los cuerpos SQL `BEGIN ATOMIC` sin comillas se aplican como definición completa con **Espacio c A**, no como documento separado por F5.
- Las vistas materializadas PostgreSQL no tienen flujo de edición dedicado.
- Las instancias de SQL Server accesibles por nombre deben configurarse con su host y puerto TCP efectivos.
- La compatibilidad completa con versiones anteriores de SQL Server requiere validación real, aunque la construcción de firmas no depende de `STRING_AGG`.
- La edición de datos en cuadrícula, diseñadores, comparación de esquemas, profiler, backup y restore no forman parte del alcance actual.
- La disponibilidad del portapapeles, el cursor, los colores, el almacén de credenciales y otros servicios depende del entorno.

## Estructura del repositorio

- `cmd/sqlterm`: entrada y flags.
- `internal/db`: adaptadores, metadatos, scripts, invocación y eventos de ejecución.
- `internal/editor`: controles Vim sobre un buffer tview.
- `internal/ui`: paneles, formularios y coordinación de sesiones.
- `internal/result`: almacenamiento paginado y exportación.
- `internal/config` e `internal/history`: persistencia local.
- `examples`: archivos de configuración de ejemplo.
- `scripts`: automatización de comprobaciones y compilación.
