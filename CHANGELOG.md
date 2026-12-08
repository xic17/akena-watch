# Changelog

Todos los cambios notables de **Akena Watch — Siempre en Guardia**.

El formato sigue [Keep a Changelog](https://keepachangelog.com/es/1.1.0/) y el
proyecto usa versionado [SemVer](https://semver.org/lang/es/).

## [1.5.1] — 2026-12-08

### Dependencias

- `modernc.org/sqlite` 1.63 → 1.64, el motor SQLite embebido del binario.

### Corregido

- **Limitador de login**: con el mapa de intentos lleno se desaloja la entrada
  no bloqueada más antigua en lugar de dejar de registrar claves nuevas; inundar
  con usuarios o IPs inventados ya no degrada el bloqueo.
- **WHOIS**: el dominio se valida (etiquetas, longitud y caracteres) antes de
  consultarlo, lo que cierra la inyección por CRLF, y se limitan a 4 las
  consultas simultáneas para no acumular goroutines si el registro tarda.

## [1.5.0] — 2026-12-01

### Seguridad

- **WebSocket solo desde el mismo origen**: `CheckOrigin` compara el `Origin`
  con el host de la petición y se elimina el respaldo `?token=`, que dejaba la
  sesión en la URL (logs de proxy e historiales). La autenticación va solo por
  cookie.
- **CSRF reforzado**: las rutas que leen JSON exigen `Content-Type:
  application/json`; un formulario HTML no puede enviarlo, así que el cuerpo
  JSON con `text/plain` deja de ser una vía.
- **Secretos fuera del alcance de los viewers**: quien no puede editar un
  monitor ya no recibe el cuerpo de la petición ni las credenciales embebidas en
  la URL (solo los editores).
- **Límite en las herramientas de red**: 30 peticiones/minuto por usuario y,
  para el escaneo de puertos, 3/minuto con un máximo de 2 simultáneos.

### Corregido

- Imagen Docker: `tigrisfs` fijado a la versión 1.2.4 con checksum SHA256 por
  arquitectura, y la etapa de compilación usa Go 1.26 (la misma que `go.mod`).

## [1.4.1] — 2026-12-01

### Seguridad

- **El ping ICMP respeta la política de red**: la IP se revalida en cada
  paquete con `netguard.Permitido`. Antes bastaba con que la comprobación
  inicial viera una IP pública: un DNS de TTL bajo (o un nombre con registros
  públicos e internos) podía desviar los pings a loopback, rangos privados o
  los metadatos del cloud.
- **El correo SMTP también pasa por `netguard`**: la conexión usa el dialer de
  la política de red, como los webhooks y Telegram. En modo estricto un relay
  interno ya no es un bypass silencioso.
- **Login sin enumeración por tiempo**: con un usuario inexistente se compara
  igualmente contra un hash bcrypt dummy, así que el coste es el mismo que con
  una cuenta real.

### Corregido

- `Cache-Control: no-store` en páginas y API; los estáticos siguen cacheables.
- `X-Forwarded-Proto` solo se acepta desde un proxy local (afecta al flag
  `Secure` de la cookie).
- El JSON público de la página de estado ya no expone el error técnico del
  monitor, que podía revelar IP o hostnames internos; muestra «sin conexión».
- Compartir un monitor con un cuerpo JSON inválido devuelve 400 en lugar de
  ignorar el error.

## [1.4.0] — 2026-12-01

### Añadido

- **Cabeceras de seguridad** en todas las respuestas, también en la API, los
  estáticos y los errores: CSP estricta (`default-src 'self'`, `script-src
  'self'`, `object-src 'none'`, `base-uri 'none'`, `form-action 'self'` y
  `frame-ancestors 'none'`), `X-Content-Type-Options: nosniff`,
  `X-Frame-Options: DENY`, `Referrer-Policy`, `Permissions-Policy`,
  `Cross-Origin-Opener-Policy`, `Cross-Origin-Resource-Policy` y
  `Strict-Transport-Security`.

### Cambiado

- **La interfaz ya no usa manejadores en línea**: los botones generados por el
  frontend declaran su acción en `data-accion` y una única escucha delegada la
  despacha. Así `script-src` se queda en `'self'` sin `'unsafe-inline'`.

## [1.3.3] — 2026-12-01

### Corregido

- **Versión duplicada en el pie de página**: el pie añadía una «v» a una versión
  que ya la incluye (`git describe`), así que se veía «vv1.3.2». Ahora se muestra
  tal cual.

## [1.3.2] — 2026-12-01

### Corregido

- **Arranque con monitores sin historial**: al iniciar, el planificador leía el
  último heartbeat de cada monitor y desreferenciaba el resultado aunque no
  hubiera ninguno, lo que abortaba el proceso. En modo demo —que recrea los
  datos al arrancar— era fácil de reproducir. Ahora un monitor sin historial
  empieza sencillamente sin estado previo.
- **Orden de arranque en modo demo**: el planificador se inicia después de
  sembrar los datos de la demo, así no lee la base de datos en mitad del
  reinicio ni ejecuta checks de monitores que se están borrando.

## [1.3.1] — 2026-12-01

### Dependencias

- `golang.org/x/net` 0.62 → 0.63, la única que entra en el binario: es la que
  resuelve el dominio público de los monitores.
- Worker de Cloudflare (no forma parte del binario publicado): `wrangler`
  4.166 → 4.169.

## [1.3.0] — 2026-11-26

### Añadido

- **Modo demostración** (`AKENA_DEMO_MIN`): convierte la instancia en una demo
  pública que se limpia sola. Cada N minutos borra usuarios, monitores, canales,
  historial y sesiones, y vuelve a crear el administrador y tres monitores de
  ejemplo; el estado del planificador también se descarta, así que no quedan
  monitores zombis. Silencia las alertas (nadie envía mensajes desde la
  infraestructura del anfitrión), activa la política de red estricta y muestra un
  aviso con el intervalo de reinicio. Credenciales configurables con
  `AKENA_DEMO_USER` y `AKENA_DEMO_PASS`.
- **Política de red (anti-SSRF)**: todas las salidas —monitores HTTP/TCP, DNS de
  certificado, inspección HTTP, certificado TLS, escaneo de puertos, ping y
  canales de alerta— pasan por el mismo guardián. Link-local (incluidos los
  metadatos del cloud, `169.254.169.254`), direcciones no especificadas y
  multicast se rechazan siempre; con `AKENA_SOLO_PUBLICO=1` (o en modo demo)
  también loopback, rangos privados y CGNAT. La comprobación se hace al conectar
  con la IP ya resuelta, así que una redirección o un DNS que cambie de IP no la
  esquivan.
- **El sitio muestra las cifras del repositorio**: estrellas, forks y personas
  observando, tomadas de la API pública de GitHub y enlazadas a su página. Se
  hornean en el HTML (siempre hay algo visible) y se refrescan en el navegador con
  una caché de 10 minutos para respetar el límite de la API sin autenticar.

## [1.2.1] — 2026-11-26

### Dependencias

- `golang.org/x/crypto` 0.55 → 0.59, `golang.org/x/net` 0.57 → 0.62 y
  `modernc.org/sqlite` 1.57 → 1.63 (este último eleva el mínimo de Go a 1.26).
- Acciones de GitHub al día: `checkout@v7`, `setup-go@v7`, `configure-pages@v6`,
  `upload-pages-artifact@v5` y `deploy-pages@v5`.
- Dependabot configurado para los módulos Go, las acciones y el worker de
  Cloudflare.

### Corregido

- **CI toma la versión de Go de `go.mod`** (`go-version-file`). Antes el flujo
  fijaba una versión a mano; cuando una dependencia subió el mínimo a 1.26 el
  build se rompió. Ahora no puede desincronizarse.
- **El instalador de la release detecta bien el repositorio**: si `AKENA_REPO` no
  está definido y el remoto de git no es un repo `akena-watch`, usa el oficial.
  Antes, al ejecutarlo con `curl | sh` desde otro proyecto, cogía el remoto de
  ese proyecto. El `install.sh` que se adjunta a esta release ya lo incluye.

## [1.2.0] — 2026-10-03

### Añadido

- **Aviso de vencimiento de dominio**: los monitores pueden vigilar cuándo caduca
  el registro de su dominio y avisar cuando queden menos días que el umbral
  configurado. El dominio se deduce del destino del monitor, así que vale para
  HTTP, TCP y DNS. Se consulta una vez al día por **RDAP** (estructurado) y, si el
  registro no publica la fecha por esa vía, por **WHOIS**; la última fecha
  conocida se guarda con el monitor para verla en su ficha sin repetir la
  consulta. La alerta 🗓️ es única y se rearma si el dominio se renueva, y no se
  envía durante la ventana de mantenimiento. Si el registro no publica la fecha
  (`.de`, por ejemplo) no se inventa nada y no se alerta.
- **Herramienta «Dominio»** en la sesión de Herramientas: la misma consulta a
  demanda, sobre un dominio o una URL (`GET /api/domain?domain=...`), mostrando
  dominio registrable, registrador, fecha de vencimiento, días restantes y la
  fuente usada (RDAP o WHOIS).
- **Protección contra fuerza bruta en el acceso**: tras `AKENA_LOGIN_INTENTOS`
  fallos (5 por defecto) el acceso se bloquea para esa cuenta y esa IP, con
  espera que se dobla en cada fallo adicional hasta un tope de 10 minutos. Un
  acceso correcto borra el historial, y reiniciar Akena Watch perdona los
  bloqueos (algo que quien ataca no puede provocar desde fuera). La respuesta
  bloqueada es `429` con `Retry-After` y un mensaje claro, y no llega a comprobar
  la contraseña, así que tampoco gasta bcrypt. El contador por usuario no se
  puede esquivar falsificando cabeceras; detrás de un proxy en la misma máquina
  (el nginx de CloudPanel) se usa la IP real que este informa en `X-Real-IP` o
  `X-Forwarded-For`, y solo desde loopback. Los fallos se registran en el log con
  usuario e IP, nunca con la contraseña probada. Se ajusta con
  `AKENA_LOGIN_INTENTOS`, `AKENA_LOGIN_BLOQUEO_SEG` y `AKENA_LOGIN_MEMORIA_MIN`.

### Corregido

- **La instalación inicial es atómica**: completar el asistente dos veces a la
  vez ya no puede crear dos administradores. La comprobación y la inserción son
  una sola sentencia SQL, así que solo una petición gana y la otra recibe «la
  instalación ya fue completada».

## [1.1.1] — 2026-09-15

### Seguridad

Revisión de seguridad completa del código y del historial. Los arreglos no
cambian la forma de usar Akena Watch.

- **Cookie de sesión `Secure` en HTTPS**: la cookie se marca `Secure` cuando la
  petición llega por HTTPS (conexión directa o cabecera `X-Forwarded-Proto` de un
  proxy inverso), para que no viaje por canales sin cifrar. En HTTP local (por
  ejemplo `http://127.0.0.1:8080`) se mantiene sin `Secure`, de modo que el
  acceso directo sigue funcionando.
- **La lista de usuarios ya no expone datos personales**: `GET /api/users`
  devolvía el correo y el ID de Telegram de todas las personas a cualquier
  usuario autenticado. Ahora la ficha completa (correo, Telegram, grupos y
  accesos) la recibe solo un administrador; el resto obtiene únicamente id,
  nombre de usuario y rol —lo necesario para compartir monitores—.
- **Se descartan los canales de alerta ajenos**: al crear o editar un monitor
  solo se asocian canales que pertenecen al usuario que edita o al propietario
  del monitor. Antes, un colaborador con permiso de edición podía asociar el bot
  de Telegram o el webhook de otra persona y hacer que sus propias alertas
  salieran por la cuenta ajena.
- **`GET /api/groups` requiere rol de administrador**: antes, cualquier usuario
  autenticado podía enumerar los nombres de todos los grupos del sistema.
- **El instalador verifica el checksum de forma obligatoria**: `scripts/install.sh`
  usa `curl -fsSL` (una respuesta 404 ya no se instala como si fuera el binario)
  y aborta si no puede descargar o validar `SHA256SUMS`.

### Corregido

- **CI de nuevo en verde**: tres archivos (`internal/store/monitors.go`,
  `internal/server/handlers_monitors.go` y
  `internal/server/handlers_httpcheck.go`) incumplían `gofmt`, así que el flujo
  de CI estaba en rojo. Solo cambia el formato: no hay cambios de
  comportamiento.
- **El instalador se adjunta a cada release**: el comando de una línea del
  README descargaba `install.sh` desde los assets de la release, pero el flujo
  de publicación no lo incluía (devolvía 404).

## [1.1.0] — 2026-09-15

### Añadido

#### Herramientas

- **Inspección HTTP** (nueva pestaña): lanza una petición desde el servidor, como
  `curl`, y muestra tiempos desglosados (DNS, conexión, TLS, TTFB y total), la
  cadena de redirecciones, las cabeceras de respuesta, el certificado TLS y una
  vista previa del cuerpo. Permite elegir método, cabeceras adicionales y cuerpo
  JSON para probar APIs.
- **Certificado TLS** (nueva pestaña): inspecciona el certificado de un servidor
  —validez, emisor, SANs, número de serie, algoritmos de firma y clave, cadena y
  días restantes— con puerto configurable.
- **Escaneo de puertos** (nueva pestaña): comprueba qué puertos TCP aceptan
  conexión, con perfiles predefinidos (comunes, web, bases de datos) o rango
  personalizado, mostrando el servicio asociado y la latencia de cada puerto.

#### Monitores

- **Umbral de lentitud**: además de «arriba/caído», los monitores detectan
  degradación. Se configura un umbral de latencia y cuántos checks consecutivos
  deben superarlo para avisar. El monitor muestra el estado «lento» (indicador
  ámbar en el dashboard y en la página de estado) y envía una alerta única que se
  rearma al normalizarse.
- **Aviso de expiración de certificado**: en monitores HTTP(S) se puede avisar
  cuando al certificado le quedan menos días que el umbral configurado. El
  certificado se comprueba una vez al día (señal de evolución lenta) y la alerta
  🟠 se envía una sola vez por ciclo, con mensajes específicos si expira hoy o si
  ya ha expirado.
- **Ventana de mantenimiento semanal**: define día y franja horaria en la que no
  se envían alertas, con soporte de franjas que cruzan la medianoche. Los checks
  y el historial se mantienen intactos —el uptime sigue siendo honesto— y si el
  monitor sigue caído al terminar la ventana, la alerta se dispara en el
  siguiente check.
- **Duplicar monitor**: clona la configuración completa (incluidos canales) con
  el sufijo «(copia)». Las comparticiones no se copian: el clon pertenece al
  mismo propietario.

#### Desarrollo

- `scripts/dev.sh` (y `make dev`): arranque en modo desarrollo con datos de
  prueba. Recompila, reinicia la instancia anterior y escucha solo en
  `127.0.0.1`. El directorio de datos se toma de `AKENA_TEST_DATA_DIR`, de
  `TEST_DATA_DIR` en `Makefile.local` (config personal gitignoreada) o de
  `./.test-data`.

#### Interfaz

- Enlace al sitio web oficial (`akenawatch.com`) en la página «Acerca de».

### Cambiado

- El modal de crear/editar monitor es más ancho (720 px) para que el formulario
  de configuración no quede comprimido.
- El formulario de Inspección HTTP se muestra apilado a ancho completo en lugar
  de repartido en columnas.
- En «Certificado TLS» los textos (emisor, protocolo, cifrado) pasan a la tabla
  de detalles; las tarjetas grandes quedan reservadas a valores numéricos.
- Los formularios de herramientas que contienen listas y cuerpos de texto ya no
  heredan la rejilla compacta de los formularios cortos.

### Corregido

- **Ventana de mantenimiento**: el cálculo del cruce de medianoche usaba el día
  siguiente en vez del anterior, por lo que la franja posterior a medianoche no
  se reconocía.
- **Inspección HTTP**: las URLs y los valores de cabeceras largos desbordaban el
  margen derecho del panel; ahora se parten en varias líneas.
- **Inspección HTTP**: márgenes inconsistentes entre las secciones del resultado
  (cabeceras y cuerpo).

### Notas de actualización

Las columnas nuevas (`latency_threshold_ms`, `slow_retries`, `cert_alert_days`,
`maint_enabled`, `maint_weekday`, `maint_start`, `maint_end`) se añaden
automáticamente a las bases de datos existentes al arrancar esta versión. No hay
migración manual ni pérdida de datos: monitores, historial, usuarios y canales
se conservan.

## [1.0.7] — 2026-08-27

### Corregido

- **Ping ICMP (herramienta)**: en Linux el kernel reescribe el identificador del
  `echo request` con el puerto local del socket (`inet_num`) en los ping sockets,
  de modo que la respuesta llegaba con otro identificador y se descartaba,
  mostrando «sin respuesta». Ahora se espera el identificador correcto según el
  tipo de socket (`udp4` o crudo).

## [1.0.6] — 2026-08-27

### Añadido

- **ICMP sin configuración manual**: `scripts/install.sh` concede `cap_net_raw`
  al binario cuando se ejecuta con permisos de root y el servicio systemd
  incluido declara `AmbientCapabilities=CAP_NET_RAW`.

### Cambiado

- El motor de ping intenta el socket crudo (`ip4:icmp`) cuando el kernel deniega
  el ping socket sin privilegios (`udp4`), lo que habilita ICMP también en
  entornos que corren como root (Docker, Cloudflare Containers).

## [1.0.5] — 2026-08-27

### Corregido

- **Ping ICMP (herramienta)**: se enviaba a un `*net.IPAddr` cuando el socket
  `udp4` exige `*net.UDPAddr`, lo que producía `write udp …: invalid argument`.
  Además, la comparación del origen de la respuesta se hace únicamente por IP.

## [1.0.4] — 2026-08-26

### Añadido

- **Pausar y reanudar monitores**: nuevo endpoint
  `PUT /api/monitors/{id}/active`, icono de pausa/reproducción en el listado,
  fila atenuada con la marca «pausado» y el mismo estado en la página pública.
  Un monitor pausado no se comprueba ni genera alertas.

## [1.0.3] — 2026-08-26

### Corregido

- Los botones implementados como enlace (`<a class="btn">`) ya no se subrayan al
  pasar el ratón por encima.

## [1.0.2] — 2026-08-26

### Corregido

- **Botón «Perfil»**: fallaba en las páginas de Herramientas y «Acerca de»
  porque el contenedor de modales (`#modal-root`) no existía en esas plantillas.
  Ahora `openModal()` crea el contenedor si falta, de modo que funciona en
  cualquier página.

### Cambiado

- Los estáticos (`app.js`, `app.css`) se sirven con la versión en la URL para
  evitar que el navegador use copias en caché tras una actualización.

## [1.0.1] — 2026-08-26

### Corregido

- **Inicio de sesión**: el formulario enviaba `email` y `telegram_id` en
  cualquier formulario de autenticación y el servidor rechazaba campos
  desconocidos («solicitud inválida»). Ahora solo se envían los campos presentes
  en cada formulario.

## [1.0.0] — 2026-08-25

### Añadido

- Primera versión pública: monitor de disponibilidad en **un solo binario
  estático** (Go, SQLite embebida y frontend embebido, sin dependencias de
  runtime).
- Asistente de primer arranque para crear la cuenta administradora.
- Multi-usuario con roles (administrador y colaborador), grupos de monitores y
  accesos por grupo o mediante asignación manual.
- Monitores **HTTP** (método, cabeceras, cuerpo JSON, estado esperado y palabra
  clave, con opción de invertirla), **TCP** y **DNS**, con intervalo, timeout,
  reintentos y agrupación.
- Canales de alerta: **webhook** (cuerpo JSON personalizable con variables),
  **Telegram** y **SMTP**, con notificación de caída y de recuperación, más
  aviso directo al propietario por su Telegram.
- Página de estado pública por usuario, con título, descripción y refresco
  automático.
- Herramientas: **ping en tiempo real** por WebSocket (TCP e ICMP), **Whois** y
  **DNS Lookup**.
- Dashboard con resumen estadístico, sparklines de latencia, uptime de 24 h/7
  días/30 días y percentil 95 por monitor.
- Despliegue documentado en Linux (systemd), **CloudPanel 2** (reverse proxy),
  **Cloudflare Containers** y Docker.

[1.5.1]: https://github.com/xic17/akena-watch/compare/v1.5.0...v1.5.1
[1.5.0]: https://github.com/xic17/akena-watch/compare/v1.4.1...v1.5.0
[1.4.1]: https://github.com/xic17/akena-watch/compare/v1.4.0...v1.4.1
[1.4.0]: https://github.com/xic17/akena-watch/compare/v1.3.3...v1.4.0
[1.3.3]: https://github.com/xic17/akena-watch/compare/v1.3.2...v1.3.3
[1.3.2]: https://github.com/xic17/akena-watch/compare/v1.3.1...v1.3.2
[1.3.1]: https://github.com/xic17/akena-watch/compare/v1.3.0...v1.3.1
[1.3.0]: https://github.com/xic17/akena-watch/compare/v1.2.1...v1.3.0
[1.2.1]: https://github.com/xic17/akena-watch/compare/v1.2.0...v1.2.1
[1.2.0]: https://github.com/xic17/akena-watch/compare/v1.1.1...v1.2.0
[1.1.1]: https://github.com/xic17/akena-watch/compare/v1.1.0...v1.1.1
[1.1.0]: https://github.com/xic17/akena-watch/compare/v1.0.7...v1.1.0
[1.0.7]: https://github.com/xic17/akena-watch/compare/v1.0.6...v1.0.7
[1.0.6]: https://github.com/xic17/akena-watch/compare/v1.0.5...v1.0.6
[1.0.5]: https://github.com/xic17/akena-watch/compare/v1.0.4...v1.0.5
[1.0.4]: https://github.com/xic17/akena-watch/compare/v1.0.3...v1.0.4
[1.0.3]: https://github.com/xic17/akena-watch/compare/v1.0.2...v1.0.3
[1.0.2]: https://github.com/xic17/akena-watch/compare/v1.0.1...v1.0.2
[1.0.1]: https://github.com/xic17/akena-watch/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/xic17/akena-watch/releases/tag/v1.0.0
