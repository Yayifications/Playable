# Arquitectura de Playable

Playable se construirá como una aplicación web sencilla cuya interacción principal consiste en recomendar un videojuego mediante una de dos opciones: **Playable** o **Unplayable**. La arquitectura debe mantener simple esa experiencia y, al mismo tiempo, permitir búsquedas, filtros, consenso comunitario de tags, recomendaciones basadas en la actividad y tarjetas visuales para compartir el veredicto comunitario.

La primera versión será un monolito modular con un frontend independiente y una API backend. No se utilizarán microservicios mientras el tamaño o la operación del producto no lo justifiquen.

## Stack principal

| Área | Tecnología |
| --- | --- |
| Frontend | Next.js con App Router y TypeScript |
| Interfaz | React y Tailwind CSS |
| Backend | Go con Gin |
| Contrato de API | REST documentada con OpenAPI |
| Base de datos | PostgreSQL |
| Acceso a datos | pgx y sqlc |
| Migraciones | Goose |
| Búsqueda | PostgreSQL Full Text Search y pg_trgm |
| Imágenes | Almacenamiento compatible con S3 |
| Desarrollo local | Docker Compose |
| Integración continua | GitHub Actions |
| Pruebas | go test, Vitest y Playwright |

Se usarán versiones estables y compatibles de las herramientas cuando comience la implementación. Las versiones concretas se registrarán en los archivos de configuración del proyecto.

## Vista general del sistema

```text
Navegador
   │
   ▼
Next.js y TypeScript
   │ REST
   ▼
API Go con Gin
   ├── Identidad y prevención de abuso
   ├── Catálogo de juegos
   ├── Playable y Unplayable
   ├── Tags y propuestas
   ├── Búsqueda y filtros
   ├── Rankings y recomendaciones
   └── Tarjetas visuales compartibles
          │
          ▼
      PostgreSQL

Portadas, capturas y tarjetas persistidas ──► almacenamiento compatible con S3
```

Next.js será responsable de la presentación, navegación y estado interactivo del navegador. La API Go contendrá las reglas de negocio y será la única capa que escriba directamente en PostgreSQL. El almacenamiento de imágenes conservará los archivos, mientras PostgreSQL guardará sus metadatos y ubicaciones.

## Organización del repositorio

```text
playable/
├── apps/
│   ├── web/                 # Next.js y TypeScript
│   └── api/                 # Go y Gin
├── database/
│   ├── migrations/          # Migraciones de PostgreSQL
│   └── queries/             # Consultas procesadas por sqlc
├── infrastructure/
│   └── compose.yaml         # Servicios locales
├── documents-sp/            # Documentación en español
├── documents-en/            # Documentación en inglés
├── AGENTS.md
└── README.md
```

La estructura se creará gradualmente. No es necesario añadir carpetas vacías antes de que exista código que las utilice.

## Módulos del backend

La API se dividirá por capacidades del producto:

- **Identidad:** identidad anónima persistente para recomendaciones y apoyo de propuestas, sin cuentas públicas.
- **Prevención de abuso:** límites por identidad, dirección de red y endpoint, señales de automatización y desafíos selectivos.
- **Juegos:** información, desarrolladores, publishers, fechas de lanzamiento, plataformas e imágenes.
- **Importación:** adaptadores de proveedores, preview, deduplicación, lotes, aprobación y auditoría administrativa.
- **Recomendaciones:** selección guardada de Playable o Unplayable por identidad de participación y juego.
- **Tags:** catálogo de mecánicas y características confirmadas.
- **Propuestas de tags:** sugerencias para agregar tags y votación continua antes y después de su confirmación.
- **Búsqueda:** texto, filtros combinables y ordenamiento.
- **Descubrimiento:** tendencias, actividad reciente, tops y recomendaciones.
- **Contenido compartible:** veredicto comunitario, metadatos sociales y generación de tarjetas visuales.

Los módulos vivirán dentro de una sola aplicación Go, pero sus reglas, servicios y consultas deberán mantenerse separados.

## Modelo de dominio inicial

Las entidades principales serán:

- **ParticipationIdentity:** identidad anónima que puede realizar una recomendación y apoyar propuestas de tags desde un navegador.
- **Game:** nombre, descripción, release date, desarrollador y publisher.
- **GameImage:** portada o imagen de galería asociada a un juego.
- **Platform:** consola, sistema o dispositivo en el que está disponible un juego.
- **GamePlatform:** relación entre un juego y una plataforma.
- **Tag:** género, mecánica o característica reutilizable.
- **GameTag:** tag confirmado para un juego.
- **GameTagVote:** opinión de una identidad sobre si un tag confirmado encaja (`+1`) o no encaja (`-1`); la ausencia de voto es neutral.
- **GameRecommendation:** elección Playable o Unplayable de una identidad de participación para un juego.
- **ExternalGameSource:** vínculo entre un juego y su identificador, procedencia y atribución en un proveedor externo.
- **ImportJob:** ejecución individual o masiva con estado, errores y administrador responsable.
- **ImportItem:** candidato normalizado que espera revisión, aprobación o rechazo.
- **TagProposal:** propuesta para agregar un tag.
- **TagProposalVote:** apoyo (`+1`) u oposición (`-1`) de una identidad de participación a una propuesta; la ausencia de voto es neutral.
- **TagProposalReport:** un reporte por spoiler o contenido inapropiado por identidad y propuesta.

PostgreSQL deberá imponer las reglas que protegen la consistencia de los datos. Entre ellas:

- Solo existirá una recomendación activa por identidad de participación y juego.
- Un juego no repetirá la misma plataforma.
- Un juego no repetirá el mismo tag confirmado.
- Una identidad de participación solo podrá guardar un voto por propuesta y un voto por tag confirmado de cada juego.
- Una propuesta no podrá aplicarse dos veces.

## Flujo de Playable y Unplayable

1. El usuario abre la página de un juego.
2. La API devuelve el juego y, si existe, la elección guardada del usuario.
3. El usuario pulsa Playable o Unplayable.
4. La API crea o actualiza su recomendación dentro de una operación atómica.
5. La interfaz marca la opción activa.
6. La interacción queda disponible para rankings y recomendaciones.

La elección siempre se presentará como Playable o Unplayable. No se mostrarán estrellas, notas ni rates numéricos.

## Identidad anónima y prevención de abuso

La participación pública utiliza exclusivamente una identidad anónima. No se implementan cuentas públicas, registro, inicio de sesión, alias, avatar ni perfiles. El API crea un identificador aleatorio en la primera escritura y lo devuelve en una cookie firmada, `HttpOnly`, `SameSite=Lax`, con duración de un año y renovación al participar. En producción la cookie usa `Secure`; el desarrollo local por HTTP lo omite. PostgreSQL impone una sola recomendación por identidad y juego y un solo voto de tag por identidad y propuesta.

Cada cambio real de recomendación, voto de propuesta o voto de tag confirmado guarda además el código de país aproximado de la conexión en ese momento, cuando el despliegue puede obtenerlo de un edge o CDN confiable. Es ubicación observada, no nacionalidad ni residencia: una VPN o proxy produce el país de salida. No se persiste la IP. Las interacciones antiguas y aquellas sin una señal válida conservan país desconocido; repetir la misma selección no cambia su atribución ni crea otro evento. Los cambios a neutral sí quedan en el historial de votos de tags.

Next.js lee únicamente el header configurado en `EDGE_COUNTRY_HEADER`, normaliza un código de dos letras y lo firma con `INTERNAL_PROXY_SECRET` antes de enviarlo al API. La firma incluye una marca de tiempo y expira después de cinco minutos. La infraestructura pública debe sobrescribir o eliminar cualquier valor de ese header enviado por el cliente y evitar acceso directo al API; una firma inválida nunca bloquea la participación, solo descarta el país.

El análisis geográfico queda deliberadamente en espera mientras se acumulan datos. No se crearán endpoints, filtros, rankings, exclusiones por país ni reportes administrativos geográficos hasta tomar una nueva decisión explícita basada en una muestra suficiente y acordar umbrales mínimos de privacidad y calidad. La captura actual no implica que esos datos sean públicos.

La identidad pertenece al navegador y puede perderse al borrar datos o cambiar de dispositivo. No pretende demostrar una persona única. La dirección IP no se utilizará como identidad principal y el fingerprinting no deberá tratarse como prueba de una persona única.

La protección contra automatización será independiente del modelo de cuenta y combinará:

- Límites de frecuencia por identidad, IP, rango de red y endpoint.
- Límites más estrictos para recomendar y apoyar propuestas que para leer el catálogo.
- Tamaños máximos de request, timeouts y límites de concurrencia.
- CDN, WAF y mitigación DDoS en el edge para absorber ataques volumétricos.
- Desafíos anti-bot únicamente ante señales sospechosas, con validación del token en el servidor.
- Registro de eventos, métricas y alertas para detectar picos y patrones coordinados.
- Restricciones temporales o menor influencia interna para identidades nuevas cuando exista evidencia de manipulación.

La capa de aplicación ya limita a 64 KiB el cuerpo de las escrituras, aplica timeouts de lectura, escritura e inactividad, restringe CORS al origen web configurado y registra rechazos de origen y excesos de frecuencia sin incluir la identidad ni la IP en el evento. La web y el API envían CSP, protección contra iframes, `nosniff`, políticas de referrer y permisos; en producción también envían HSTS. El API rechaza el arranque fuera de desarrollo si el secreto de identidad tiene menos de 32 caracteres o si el origen web no es un origen HTTPS sin ruta. Estos controles no sustituyen los límites de concurrencia, proxies de confianza, rate limiting distribuido, WAF ni mitigación DDoS que deberá proporcionar o configurar el entorno de despliegue.

Ninguna de estas señales demostrará por sí sola que una interacción corresponde a una persona única. La meta es aumentar el costo del abuso sin perjudicar el flujo de un clic.

La implementación se guiará por la documentación de [gestión de bots y automatización de OWASP](https://cheatsheetseries.owasp.org/cheatsheets/Bot_Management_and_Anti-Automation_Cheat_Sheet.html), la [guía de denegación de servicio de OWASP](https://cheatsheetseries.owasp.org/cheatsheets/Denial_of_Service_Cheat_Sheet.html) y la [validación de tokens de Cloudflare Turnstile](https://developers.cloudflare.com/turnstile/turnstile-analytics/challenge-outcomes/).

## Flujo de consenso para tags

Los tags confirmados describen las mecánicas y características que la comunidad reconoce en un juego. Ningún usuario podrá agregarlos o retirarlos directamente.

1. Un usuario propone un nombre corto de mecánica; quien propone comienza apoyándola.
2. El API normaliza nombres equivalentes y solo acepta de 2 a 40 caracteres, un máximo de cinco palabras, letras o números Unicode, espacios y guiones. Rechaza URLs, emojis y términos inapropiados bloqueados.
3. Cada identidad puede aprobar, oponerse o volver a neutral. Ambos lados cuentan votos positivos separados; cambiar la opción reemplaza el voto anterior.
4. Cuando aprobaciones menos oposiciones es mayor que `5`, una transacción adjunta el tag y marca la propuesta como aplicada.
5. Los votos anteriores se transfieren al tag confirmado y continúan contando junto con los votos posteriores. Si las oposiciones superan a las aprobaciones, la misma operación transaccional retira el tag del juego.
6. Mientras sigue pendiente, la propuesta se elimina inmediatamente si las oposiciones superan a las aprobaciones. También se elimina al cumplir 14 días sin alcanzar la confirmación.
7. Cada identidad puede reportar una propuesta pendiente una vez por spoiler o contenido inapropiado. Tres reportes únicos la ocultan para revisión.

El margen de confirmación se configura con valor inicial `5`; la condición es estrictamente mayor. PostgreSQL bloquea la propuesta o la relación del tag mientras cambia un voto, calcula ambos conteos, confirma o retira el tag y conserva una sola selección por identidad, evitando resultados inconsistentes ante actualizaciones simultáneas. La limpieza de 14 días se ejecuta al consultar o proponer mecánicas; un proceso periódico podrá garantizarla aun cuando un juego no reciba visitas.

La interfaz muestra normalmente solo los tags confirmados y un control de engranaje. Ese control abre un panel compacto para proponer mecánicas y elegir `encaja`, `no encaja` o neutral tanto en propuestas como en tags confirmados. Si un voto provoca una mayoría contraria sobre un tag confirmado, este desaparece de la lista inmediatamente.

## Búsqueda y filtros

PostgreSQL resuelve la búsqueda pública sin consultar IGDB. El autocomplete usa nombre y aliases con coincidencia parcial y similitud de `pg_trgm`. La búsqueda avanzada también consulta descripción, desarrollador y publisher, y combina rango de fecha, plataformas, veredicto y tags confirmados.

Los filtros estructurados implementados incluyen:

- Playable o Unplayable.
- Tags y mecánicas.
- Desarrollador.
- Publisher.
- Release date.
- Plataformas, consolas y dispositivos.

Los filtros pueden combinarse. Las plataformas usan coincidencia con cualquiera de las seleccionadas; los tags incluidos deben estar todos presentes y cualquier tag excluido elimina el juego del resultado. Los resultados están paginados. No se añadirá Elasticsearch mientras PostgreSQL responda correctamente al volumen y a los requisitos del producto.

## Rankings y recomendaciones

La primera versión utiliza consultas y agregaciones en PostgreSQL para mostrar:

- Juegos con más interacción reciente.
- Top 10 Playable.
- Top 10 Unplayable.
- Los diez juegos con más interacciones del mes calendario actual en UTC.
- Juegos relacionados por tags.
- Juegos recomendados por patrones compartidos entre usuarios.

Una interacción de ranking es una recomendación binaria nueva o un cambio real entre Playable y Unplayable. Repetir la misma selección no crea un evento. `game_recommendation_events` conserva este historial; al introducirse, cada recomendación existente aportó únicamente su última actividad conocida porque no es posible reconstruir cambios anteriores. Los conteos ordenan internamente, pero las tablas públicas muestran portada, nombre y veredicto binario actual, nunca una nota numérica.

No se necesita machine learning para la primera versión. Las reglas deberán ser comprensibles, comprobables y fáciles de ajustar conforme exista más información real.

## Tarjetas visuales y distribución social

La página de cada juego podrá generar una tarjeta visual con la portada o una imagen seleccionada, el nombre del juego y el veredicto comunitario **Playable** o **Unplayable**. No se mostrarán estrellas, calificaciones ni porcentajes como sustituto del veredicto binario.

La primera versión utilizará plantillas para formatos cuadrados y verticales reutilizables en Instagram, TikTok y otras redes. La aplicación ofrecerá:

- Descarga de la tarjeta como imagen.
- Copia del enlace canónico del juego.
- Web Share API para abrir el menú nativo cuando sea compatible.
- Metadatos Open Graph con una imagen social generada para la vista previa del enlace.
- Una alternativa de descarga y copia cuando el navegador no pueda compartir archivos directamente.

Next.js renderiza actualmente PNG cuadrados de 1080 × 1080, verticales de 1080 × 1920 y Open Graph de 1200 × 630 a partir de datos obtenidos desde la API. La ruta de generación incorpora el logo de Playable, la imagen y el nombre del juego, y el veredicto agregado calculado por el backend. La vista previa se actualiza cuando cambia el veredicto durante la sesión.

Las respuestas se sirven temporalmente con `Cache-Control: no-store` para no conservar un resultado anterior. Antes de habilitar caché se deberá definir expiración o invalidación ligada a cambios del veredicto. Una imagen ya descargada representa el veredicto al momento de su generación.

La publicación directa mediante APIs específicas de redes sociales queda fuera de la primera versión. Se evaluará después de conocer sus requisitos, permisos y restricciones. También deberá definirse la política de uso de portadas y capturas antes de publicar contenido generado a escala.

## API y validación

La comunicación entre frontend y backend utilizará JSON sobre HTTP. Los endpoints se documentarán con OpenAPI.

La API deberá:

- Validar las entradas en los límites del sistema.
- Devolver errores consistentes.
- Paginar colecciones potencialmente grandes.
- Proteger las operaciones de escritura según su identidad y nivel de riesgo.
- Evitar que el frontend dependa de detalles internos de PostgreSQL.
- Mantener idempotentes las operaciones que puedan repetirse de forma segura.

## Acceso administrativo

Los participantes públicos no se autenticarán. La autorización del panel administrativo será independiente de la identidad anónima y deberá proteger la creación manual, importación, revisión, publicación, moderación y supervisión operativa. La primera versión será un panel privado pequeño con cola de borradores, revisión de juegos y estado de importaciones/worker; no será un sistema de cuentas públicas ni un CMS general. Todas las acciones sensibles se autorizarán en el API y conservarán auditoría. El mecanismo concreto de autenticación continúa pendiente de decisión. El alcance completo está en [administración de Playable](administracion.md).

## Imágenes

Las portadas, galerías y tarjetas compartibles que deban persistirse se almacenarán fuera de PostgreSQL en un servicio compatible con S3. PostgreSQL guardará la referencia, el tipo de imagen y sus metadatos.

Las subidas deberán validar formato y tamaño. Las imágenes se servirán en tamaños adecuados para evitar transferir archivos originales innecesariamente.

## Importación del catálogo

Los juegos podrán crearse manualmente o importarse desde proveedores externos únicamente mediante un flujo administrativo y un módulo de backend independiente de cada proveedor. Los participantes no podrán crear, sugerir ni importar juegos. El navegador público no llamará estas APIs directamente ni recibirá sus credenciales. Las páginas públicas leerán exclusivamente la copia normalizada en PostgreSQL; una visita nunca esperará una respuesta de IGDB, RAWG u otra fuente.

La importación individual y masiva seguirá un flujo de búsqueda, normalización, detección de duplicados, preview, aprobación administrativa y publicación transaccional. Los lotes se persistirán en PostgreSQL y deberán ser idempotentes, reintentables y auditables. Ningún resultado externo se publicará automáticamente en el catálogo inicial.

El adaptador IGDB obtiene y renueva tokens OAuth exclusivamente en el backend y limita las consultas a tres por segundo. El comando de bootstrap completa un objetivo total mediante segmentos de juegos recientes, clásicos y populares; es reanudable e idempotente, conserva el snapshot JSON y la procedencia `IGDB + ID`, y registra por request los bytes recibidos, filas insertadas o actualizadas y el crecimiento observado de PostgreSQL. La carga local aprobada contiene 5,000 juegos reales; las visitas leen únicamente PostgreSQL.

Un worker incremental de IGDB consulta diariamente una ventana configurable de lanzamientos recientes, con 30 días, 1,000 candidatos y las 04:00 UTC como valores predeterminados. Se ejecuta al iniciar y luego a la hora configurada, pero PostgreSQL impide más de una ejecución completada por día UTC y más de un trabajo simultáneo. Los trabajos abandonados durante más de 30 minutos se marcan como fallidos y los errores se reintentan una hora después. Los juegos nuevos se guardan como `draft`; los borradores existentes pueden refrescarse, pero un juego `published` nunca se modifica ni se degrada por este worker. La publicación continúa requiriendo revisión y aprobación administrativa.

Producción se inicializará con una exportación JSON revisada y versionada que contenga solo juegos publicados con procedencia, sus aliases, imágenes, plataformas, relaciones y snapshots de proveedor. El exportador lee las seis tablas permitidas en un snapshot repetible y ordenado. Excluye usuarios, identidades, recomendaciones, tags comunitarios, propuestas, votos, reportes y la auditoría operativa de los trabajos de importación.

El importador valida completamente el formato, versión, tamaño, UUID, fechas, claves únicas y referencias antes de escribir. La carga ocurre bajo un bloqueo y una única transacción; reimportar el mismo artefacto es idempotente y cualquier metadata divergente en el destino aborta sin sobrescribir ni eliminar datos. Los despliegues aplicarán migraciones, pero no volverán a descargar ni reconstruirán el catálogo completo; después del bootstrap, las altas y actualizaciones serán incrementales.

Cada juego e imagen importados conservarán su fuente, identificador externo, fecha de consulta, atribución y condiciones conocidas de uso. Las portadas y screenshots solo se descargarán o referenciarán cuando los términos del proveedor lo permitan.

IGDB y RAWG son candidatos para una prueba técnica; Wikidata y Wikimedia Commons pueden complementar metadata e imágenes con licencias verificables. Giant Bomb no es candidato actual porque su API de juegos no está disponible. La comparación y el diseño detallado están en [importación de juegos y fuentes externas](importacion-de-juegos.md).

## Pruebas

Las pruebas se concentrarán en las reglas que pueden afectar la confianza de la comunidad:

- Crear y cambiar una recomendación sin duplicarla.
- Recuperar la elección guardada de la identidad de participación.
- Impedir apoyos duplicados en propuestas de tags.
- Aplicar una propuesta exactamente una vez al alcanzar el threshold.
- Mantener consistencia cuando varios usuarios apoyan al mismo tiempo.
- Combinar búsqueda y filtros correctamente.
- Proteger rutas administrativas.
- Mantener una sola recomendación por identidad anónima.
- Aplicar correctamente límites de frecuencia y desafíos anti-bot.
- Generar tarjetas compartibles con el juego y el veredicto vigentes.
- Ofrecer descarga o copia como alternativa cuando no exista soporte para compartir archivos.

Go utilizará pruebas unitarias y de integración. El frontend tendrá pruebas de componentes y Playwright cubrirá los flujos principales de extremo a extremo.

## Desarrollo y entrega

Docker Compose levantará los servicios necesarios en desarrollo. GitHub Actions verificará formato, análisis estático, pruebas y compilación antes de integrar cambios.

Cada cambio en la base de datos deberá realizarse mediante una migración versionada. Los datos sensibles se proporcionarán mediante variables de entorno y nunca se incluirán en el repositorio.

## Decisiones pendientes

- Umbrales de activación de desafíos anti-bot y política de rate limiting en el edge de producción.
- Formatos finales de las tarjetas compartibles y política de uso de imágenes de juegos.
- Necesidad futura de integraciones directas con redes sociales.
- Proveedor o combinación de proveedores para importar juegos.
- Reglas de autorización del administrador y aprobación de lotes.
- Política de procedencia, atribución, almacenamiento y retiro de imágenes importadas.
- Proveedor de almacenamiento compatible con S3.
- Proveedor de despliegue.
- Fórmulas exactas para tendencias y recomendaciones.
- Reglas para juegos con múltiples fechas de lanzamiento según plataforma o región.
- Política para ediciones, remakes y remasters.

Estas decisiones deberán documentarse antes de que su implementación haga difícil cambiarlas.
