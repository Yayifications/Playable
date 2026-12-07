# Playable

[English](#english) | [Español](#español)

## English

Playable is a community-driven video game discovery and recommendation site built around one direct choice: **Playable** or **Unplayable**.

There are no stars, numeric scores, public accounts, profiles, or registration. Visitors can search the catalog, open a game, leave a binary recommendation, explore community-confirmed mechanics, and create a visual verdict card for sharing. A signed anonymous browser identity preserves one active recommendation per game and can be changed later.

Current status: [implementation progress](progress.md). Technical documentation: [architecture](documents-en/architecture.md), [administration](documents-en/administration.md), [game imports](documents-en/game-import.md), and [scaling and cache](documents-en/scaling-and-cache.md).

### Current features

- A local catalog of 5,000 real games imported from IGDB, served from PostgreSQL without calling IGDB in public read paths.
- Game pages with cover art, screenshots, description, release date, developer, publisher, platforms, and community-confirmed mechanics.
- One **Playable** or **Unplayable** recommendation per anonymous participation identity and game.
- A home dashboard with recent activity, Top 10 Playable, Top 10 Unplayable, and the ten most-interacted games in the current UTC month.
- Advanced search across names, aliases, descriptions, developer, publisher, release dates, platforms, binary verdict, required tags, and excluded tags.
- Community mechanic proposals with support, opposition, neutral voting, expiration, reporting, automatic confirmation, and removal rules.
- Square, vertical, and Open Graph verdict cards with preview, download, copy-link, and native sharing fallbacks.
- Responsive game galleries and mobile layouts.
- An OpenAPI contract and Swagger UI for the REST API.

### Product rules

- Public recommendations are always binary: **Playable** or **Unplayable**.
- Internal counts may power rankings and filters, but the UI does not expose stars, percentages, ten-point ratings, or other numeric scores.
- Public visitors cannot create or import games.
- Public participation uses a random identifier stored in a signed, `HttpOnly`, `SameSite` cookie. It is not treated as proof of a unique human.
- A visitor can have only one active recommendation per game and can replace it later.
- Repeating the same saved choice does not create another dashboard interaction; selecting for the first time or changing the choice does.
- A proposed mechanic becomes confirmed when approvals minus oppositions is greater than `5`. Confirmed mechanics are removed if oppositions become greater than approvals.
- Imported games are normalized, deduplicated, reviewed, and served from Playable's database.

### Technology

- Next.js App Router, React, TypeScript, and Tailwind CSS.
- Go and Gin REST API.
- PostgreSQL with pgx, sqlc, PostgreSQL Full Text Search, and `pg_trgm`.
- Goose database migrations.
- Docker Compose for local services.
- OpenAPI and Swagger UI.
- Go tests, Vitest, and Playwright with Brave.

The application is a modular monolith. The frontend never writes directly to PostgreSQL, and external game providers are isolated behind backend adapters.

### Run locally

Requirements:

- Docker Desktop with Docker Compose v2.
- Ports `3000`, `8080`, and `5432` available.
- PowerShell for the commands shown below.

Go and Node.js are only required when running tests or tools directly outside Docker.

From the repository root, create the local environment file:

```powershell
Copy-Item .env.example .env
```

Build and start PostgreSQL, the API, and the web application:

```powershell
docker compose --env-file .env -f infrastructure/compose.yaml up -d --build
```

Check the containers:

```powershell
docker compose --env-file .env -f infrastructure/compose.yaml ps
```

Services:

- Web application: [http://localhost:3000](http://localhost:3000)
- REST API: [http://localhost:8080](http://localhost:8080)
- Swagger UI: [http://localhost:8080/docs](http://localhost:8080/docs)
- PostgreSQL: `localhost:5432`

The API applies pending Goose migrations on startup. The default configuration creates an empty schema and never downloads games silently. PostgreSQL data persists in the `playable-postgres` Docker volume.

Follow the application logs with:

```powershell
docker compose --env-file .env -f infrastructure/compose.yaml logs -f api web
```

Stop the services without deleting the database:

```powershell
docker compose --env-file .env -f infrastructure/compose.yaml down
```

### Populate the database

Choose one of the following methods.

#### A. Minimal development seed

Set this value in `.env`:

```dotenv
SEED_DEVELOPMENT_DATA=true
```

Recreate the API:

```powershell
docker compose --env-file .env -f infrastructure/compose.yaml up -d --force-recreate api
```

The idempotent seed adds one fictional game named `Echoes of Aster`, local images, platforms, and four confirmed mechanics. It does not generate Playable or Unplayable recommendations. After the seed runs, the setting can be returned to `false` without deleting the inserted data.

#### B. Real games from IGDB

Create a confidential application in the [Twitch Developer Console](https://dev.twitch.tv/console/apps), then set its credentials only in your ignored local `.env` file:

```dotenv
IGDB_CLIENT_ID=your-client-id
IGDB_CLIENT_SECRET=your-client-secret
```

Never commit or expose the client secret. The browser never receives these credentials; OAuth and importing run only in the Go backend.

Import and publish a small catalog of 100 games:

```powershell
docker compose --env-file .env -f infrastructure/compose.yaml run --rm --entrypoint playable-catalog-bootstrap api -target 100 -publish
```

Populate up to 5,000 published games:

```powershell
docker compose --env-file .env -f infrastructure/compose.yaml run --rm --entrypoint playable-catalog-bootstrap api -target 5000 -publish
```

The bootstrap is explicit, resumable, and idempotent by IGDB ID. It runs only when invoked, continues from the existing published IGDB catalog, and requires `-publish` for games to appear publicly.

To check for recent releases every day, configure the optional worker settings in `.env` and start its Compose profile:

```dotenv
CATALOG_SYNC_LOOKBACK_DAYS=30
CATALOG_SYNC_LIMIT=1000
CATALOG_SYNC_HOUR_UTC=4
```

```powershell
docker compose --profile catalog-sync --env-file .env -f infrastructure/compose.yaml up -d catalog-sync-worker
docker compose --profile catalog-sync --env-file .env -f infrastructure/compose.yaml logs -f catalog-sync-worker
```

The worker runs once when it starts and then daily at the configured UTC hour. It checks at most once per UTC day, retries failures after one hour, and saves newly discovered games as `draft`. It never publishes or modifies an already published game. A hosting scheduler can instead invoke a single due run with `playable-catalog-sync-worker -once`; `-force` is reserved for an intentional same-day rerun.

Verify the published game count when using the default PostgreSQL credentials:

```powershell
docker compose --env-file .env -f infrastructure/compose.yaml exec database psql -U playable -d playable -c "SELECT count(*) AS published_games FROM games WHERE catalog_status = 'published';"
```

#### C. Reviewed catalog JSON

Export published catalog metadata without public identities, recommendations, proposals, votes, reports, or development records:

```powershell
New-Item -ItemType Directory -Force catalog-transfer
docker compose --env-file .env -f infrastructure/compose.yaml run --rm -v "${PWD}/catalog-transfer:/transfer" --entrypoint playable-catalog-export api -output /transfer/catalog-v1.json
```

Validate and import the artifact in the destination environment:

```powershell
docker compose --env-file .env -f infrastructure/compose.yaml run --rm -v "${PWD}/catalog-transfer:/transfer" --entrypoint playable-catalog-import api -input /transfer/catalog-v1.json -dry-run
docker compose --env-file .env -f infrastructure/compose.yaml run --rm -v "${PWD}/catalog-transfer:/transfer" --entrypoint playable-catalog-import api -input /transfer/catalog-v1.json
```

To completely delete the local database and start again, remove the Docker volume. This is destructive and deletes all local catalog and participation data:

```powershell
docker compose --env-file .env -f infrastructure/compose.yaml down --volumes
```

### Tests

Run API tests from the repository root:

```powershell
go test ./...
go vet ./apps/api/...
```

Run web tests, linting, and the production build:

```powershell
cd apps/web
npm ci
npm run test:run
npm run lint
npm run build
```

Browser tests require the Docker services to be running and use the local Brave installation:

```powershell
npm run test:e2e
```

If Brave is installed elsewhere:

```powershell
$env:BRAVE_EXECUTABLE_PATH = "C:\path\to\brave.exe"
npm run test:e2e
```

### License

Playable is available under the [MIT License](LICENSE). Anyone may inspect, copy, modify, and redistribute their own copy under its terms. Only authorized collaborators can write to this repository.

---

## Español

Estado actual: [progreso de implementación](progress.md). Documentación técnica: [arquitectura en español](documents-sp/arquitectura.md), [administración](documents-sp/administracion.md), [importación de juegos](documents-sp/importacion-de-juegos.md), [escalabilidad y caché](documents-sp/escalabilidad-y-cache.md), [architecture in English](documents-en/architecture.md) y [administration in English](documents-en/administration.md).

Playable será un sitio web sencillo para descubrir videojuegos, recomendarlos con una decisión directa —**Playable** o **Unplayable**— y compartir visualmente el veredicto de la comunidad.

No habrá estrellas, notas, escalas ni puntuaciones numéricas. Una persona buscará un juego, llegará mediante un enlace o lo encontrará en una recomendación, abrirá su página y pulsará uno de los dos botones. Esa interacción será la base de toda la plataforma.

## Experiencia principal

El flujo principal tendrá pocos pasos:

1. La persona encuentra un videojuego.
2. Abre la página del juego.
3. Pulsa **Playable** o **Unplayable**.
4. Playable guarda la elección mediante una identidad anónima persistente en ese navegador.
5. La plataforma utiliza esa interacción para mejorar sus filtros, rankings y recomendaciones.
6. La persona puede compartir una tarjeta visual del juego y el veredicto comunitario.

La interfaz debe mantener esta acción simple y visible. La información adicional del juego ayudará a decidir, pero no deberá distraer de los dos botones principales.

## Recomendación de la comunidad

Cada identidad de participación podrá tener una sola elección activa por juego:

- **Playable:** la persona recomienda jugarlo.
- **Unplayable:** la persona no recomienda jugarlo.

La persona podrá cambiar su elección. Al hacerlo, la nueva respuesta reemplazará la anterior.

La elección quedará guardada para que, al volver a la página, la persona pueda ver qué opción seleccionó. Los botones deberán mostrar claramente cuál es su elección activa.

La recomendación general de un juego también será Playable o Unplayable. La plataforma analizará las respuestas de la comunidad, pero no transformará el resultado en una nota de estrellas, una escala de diez puntos ni otro rate numérico.

## Visualización y contenido compartible

Cada juego tendrá una tarjeta visual compartible que combine:

- Portada o una imagen seleccionada del juego.
- Nombre del juego.
- Veredicto actual de la comunidad: **Playable** o **Unplayable**.
- Identidad visual y enlace de Playable para regresar a la página del juego.

La tarjeta estará pensada para compartirse en Instagram, TikTok y otras redes. La primera implementación deberá ofrecer formatos visuales reutilizables, descarga de imagen, copia de enlace y el menú nativo de compartir cuando el dispositivo lo permita. También se generará una imagen social para que los enlaces tengan una vista previa reconocible.

El vertical actual ya genera PNG cuadrados de 1080 × 1080, verticales de 1080 × 1920 e imágenes Open Graph de 1200 × 630 desde los datos vigentes del juego. La página permite previsualizar, descargar, copiar el enlace y abrir el menú nativo de compartir. Mientras se define una estrategia de invalidación, estas imágenes se sirven sin caché para evitar conservar un veredicto anterior.

El contenido compartido mantendrá la recomendación binaria. No necesita mostrar estrellas, porcentajes ni una calificación numérica. Como el veredicto puede cambiar con nuevas interacciones, la tarjeta deberá indicar que representa el estado de la comunidad al momento de generarse o abrirse.

## Identidad y participación

Playable no tiene cuentas públicas, registro, perfiles ni inicio de sesión. En la primera participación, el API crea una identidad anónima opaca y la guarda durante un año en una cookie firmada y `HttpOnly`. Esa identidad permite conservar una elección por juego y un voto por mecánica en ese navegador, tanto antes como después de su confirmación.

Cuando la infraestructura de despliegue entrega una señal GeoIP confiable, cada cambio real de recomendación o voto de tag conserva solamente el país aproximado de la conexión. No se guarda la IP y una VPN se interpreta como el país de salida. Los datos anteriores o sin señal válida quedan como desconocidos; repetir una selección idéntica no cambia el país histórico.

La identidad anónima evita duplicados accidentales dentro del mismo navegador, pero no demuestra que exista una sola persona detrás de cada interacción. Borrar cookies o cambiar de dispositivo permite obtener una identidad nueva. Por eso la integridad de la comunidad dependerá también de límites de frecuencia, detección de automatización y protección de infraestructura.

## Información de cada juego

Cada videojuego tendrá una página con:

- Nombre.
- Imagen de portada.
- Imágenes del juego.
- Descripción.
- Release date o fecha de lanzamiento.
- Plataformas, consolas y dispositivos en los que está disponible.
- Desarrollador.
- Publisher o distribuidor.
- Géneros, mecánicas, características y tags.
- Botón **Playable**.
- Botón **Unplayable**.
- Recomendación general de la comunidad.
- Botón para generar o compartir la tarjeta visual del juego.
- Sección de tags confirmados y propuestas de la comunidad.

## Géneros mecánicas y tags

Los juegos no dependerán únicamente de géneros generales como RPG, acción o JRPG. También podrán describirse mediante tags editables que representen mecánicas y características específicas, por ejemplo:

- Combate por turnos.
- Mundo abierto.
- Construcción de mazos.
- Decisiones con consecuencias.
- Cooperativo local.
- Muerte permanente.
- Exploración no lineal.
- Gestión de recursos.
- Progresión basada en equipo.

Estos tags podrán agregarse o quitarse para que el catálogo se adapte a nuevas mecánicas y permita encontrar juegos por lo que realmente ofrecen.

### Consenso comunitario de tags

Una persona no añadirá o eliminará un tag de forma inmediata. En su lugar, podrá:

- Sugerir un tag nuevo para el juego.
- Apoyar u oponerse a una sugerencia existente, o volver a una posición neutral.
- Seguir aprobando u oponiéndose cuando el tag ya está confirmado.

Las sugerencias aparecen en una sección propia de la página del juego. Cada identidad mantiene un único voto por mecánica: aprobación suma al conteo favorable, oposición al conteo contrario y neutral no aporta a ninguno. Quien crea una propuesta comienza aprobándola.

Quien propone una mecánica comienza con una aprobación. Cada identidad puede aprobarla, oponerse o volver a neutral. Cuando aprobaciones menos oposiciones es mayor que `5`, la mecánica se confirma automáticamente. Los votos acumulados no se reinician ni dejan de contar después de la confirmación. No se muestran esos puntos como una calificación pública del juego.

- Un tag sugerido pasará a formar parte de los tags confirmados del juego.
- Si las oposiciones superan a las aprobaciones, una mecánica confirmada se retira del juego.
- Una propuesta pendiente se elimina si la oposición pasa a ser mayoría o si cumple 14 días sin alcanzar la confirmación.

El API acepta nombres cortos de mecánicas, normaliza equivalencias y rechaza URLs, emojis y contenido inapropiado conocido. Cada identidad también puede reportar una propuesta una vez por spoiler o contenido inapropiado; tres reportes únicos la ocultan para revisión.

## Dashboard

El dashboard utiliza la actividad de recomendaciones para ayudar a descubrir juegos. Cada fila enlaza al juego y muestra su portada, nombre y veredicto binario actual.

### Juegos con más interacción del mes

Muestra los diez juegos con más selecciones nuevas o cambios reales entre Playable y Unplayable desde el inicio del mes calendario actual en UTC. Repetir la misma selección guardada no genera otra interacción.

### Top 10 Playable

Muestra los juegos con mayor cantidad actual de selecciones Playable.

### Top 10 Unplayable

Muestra los juegos con mayor cantidad actual de selecciones Unplayable.

### Actividad reciente

Muestra los juegos cuya recomendación cambió más recientemente para reflejar lo que la comunidad está jugando y recomendando en ese momento.

## Búsqueda y filtros

El buscador permitirá encontrar un juego usando toda la información disponible, incluyendo:

- Nombre.
- Release date o fecha de lanzamiento.
- Plataformas, consolas y dispositivos disponibles.
- Recomendación Playable o Unplayable.
- Géneros.
- Mecánicas y tags.
- Desarrollador.
- Publisher.
- Palabras de la descripción.

Los filtros se pueden combinar en la página de búsqueda avanzada. Los tags seleccionados como obligatorios deben estar todos presentes; si un tag se marca para exclusión, cualquier juego que lo tenga queda fuera. Por ejemplo, alguien puede buscar juegos con combate por turnos y decisiones con consecuencias, excluir permadeath y limitar el resultado al veredicto Playable.

## Recomendaciones y uso de la interacción

Las elecciones y demás interacciones servirán para entender qué interesa a la comunidad. Con esa información, Playable podrá:

- Recomendar juegos relacionados.
- Detectar títulos que están ganando atención.
- Crear filtros basados en el comportamiento de la comunidad.
- Mostrar tendencias recientes.
- Relacionar juegos por tags y patrones de interacción.
- Personalizar recomendaciones con el tiempo.

Estos procesos podrán utilizar datos internos para ordenar y relacionar contenido, pero la experiencia visible seguirá siendo una recomendación simple: Playable o Unplayable.

## Gestión del catálogo

Los participantes no podrán crear, sugerir ni importar juegos. Su contribución al contenido se limitará a proponer y apoyar cambios de tags en juegos existentes.

El administrador tendrá creación manual e importación asistida desde proveedores externos. También podrá iniciar importaciones masivas mediante una lista de identificadores, un CSV o una búsqueda controlada. Los datos se normalizarán y se mostrarán en una vista previa antes de publicarse; una API externa no publicará juegos directamente.

Portadas y screenshots podrán obtenerse junto con la metadata solamente cuando los términos del proveedor y la licencia de cada imagen lo permitan. Playable conservará la fuente, atribución y fecha de consulta. La estrategia y las APIs candidatas se describen en [importación de juegos y fuentes externas](documents-sp/importacion-de-juegos.md).

El alcance del panel privado, sus tres pantallas iniciales, acciones de catálogo, moderación, auditoría y requisitos de seguridad se define en [administración de Playable](documents-sp/administracion.md). El panel todavía no está implementado y su proveedor de autenticación continúa pendiente.

Un juego nuevo deberá incluir como mínimo:

- Nombre.
- Portada.
- Descripción.
- Release date o fecha de lanzamiento.
- Plataformas, consolas y dispositivos en los que está disponible.
- Desarrollador.
- Publisher.
- Al menos un género, una mecánica o un tag.

La creación y publicación de juegos pertenecerán exclusivamente al flujo administrativo.

## Alcance inicial

La primera versión incluirá:

- Una identidad anónima que permita limitar una selección activa por juego y navegador.
- Catálogo de videojuegos.
- Página individual para cada juego.
- Botones Playable y Unplayable.
- Creación manual e importación individual o masiva de juegos por un administrador.
- Portadas e imágenes del juego.
- Géneros, mecánicas y tags editables.
- Sugerencias y votación comunitaria continua para confirmar o retirar tags.
- Confirmación automática de cambios cuando alcancen el threshold establecido.
- Buscador y filtros.
- Dashboard con tendencias, tops y actividad reciente.
- Recomendaciones basadas en la información e interacción disponibles.
- Tarjetas visuales con el veredicto comunitario para compartir en Instagram, TikTok y otras redes.
- Descarga de imagen, copia de enlace, vista previa social y uso del menú nativo de compartir cuando esté disponible.
- Controles contra votos automatizados, spam y abuso de recursos.

Comentarios, seguidores, mensajería, integración con tiendas y otras funciones sociales no forman parte de la idea inicial.

## Principios del producto

- Recomendar un juego debe requerir un solo clic.
- La decisión siempre será Playable o Unplayable.
- No se mostrarán estrellas, notas ni rates numéricos.
- Cada identidad de participación tendrá una sola elección activa por juego.
- La elección quedará guardada y podrá cambiarse posteriormente.
- El resultado comunitario podrá convertirse en una tarjeta visual fácil de compartir.
- Compartir siempre conservará el lenguaje binario Playable o Unplayable.
- Las medidas contra bots y abuso funcionarán sin depender de cuentas públicas.
- La búsqueda y las recomendaciones aprovecharán todos los datos del catálogo.
- Los tags deberán ser flexibles y representar mecánicas concretas.
- Ningún usuario podrá agregar o quitar por sí solo un tag confirmado.
- Los cambios de tags dependerán del consenso de varios usuarios.
- La interfaz deberá ser sencilla y mantener el juego como protagonista.
- La actividad de la comunidad ayudará a descubrir contenido sin complicar la forma de recomendarlo.

## Tecnología

Playable se construye como un monolito modular con:

- Next.js, React, TypeScript y Tailwind CSS para la aplicación web.
- Go y Gin para la API REST.
- PostgreSQL como base de datos.
- pgx y sqlc para acceso a datos, y Goose para migraciones.
- OpenAPI para documentar el contrato de la API.
- Docker Compose para el entorno local.
- go test, Vitest y Playwright para las pruebas.

Las decisiones técnicas completas y sus límites están en la [arquitectura en español](documents-sp/arquitectura.md) y en su [versión en inglés](documents-en/architecture.md).

## Vertical funcional actual

El vertical actual permite abrir la página de un juego, consultar su información, elegir **Playable** o **Unplayable**, cambiar la elección y comprobar que queda guardada al recargar. La página muestra el veredicto comunitario resultante sin porcentajes ni puntuaciones. Si no hay votos o existe un empate, indica que todavía no hay veredicto.

Los tags confirmados aparecen separados de las propuestas pendientes. Una persona puede proponer una mecánica nueva; una propuesta equivalente reutiliza el mismo registro y cada identidad anónima puede aprobarla, oponerse o volver a neutral. Una diferencia mayor que `5` la confirma mediante una operación transaccional y sus votos continúan activos. La mayoría contraria elimina una propuesta pendiente o retira un tag confirmado; las propuestas que cumplen 14 días sin confirmarse también se eliminan. También se pueden reportar spoilers o contenido inapropiado. La cookie firmada conserva la identidad a través del proxy web sin pedir una cuenta.

## Ejecutar el proyecto localmente

### Requisitos

- Docker Desktop con Docker Compose v2.
- Puertos `3000`, `8080` y `5432` disponibles.
- PowerShell para usar los comandos tal como aparecen en esta guía.

Go y Node.js solo son necesarios si se ejecutarán pruebas o herramientas directamente fuera de Docker.

### Primera ejecución

Todos los comandos de esta sección se ejecutan desde la raíz del repositorio.

1. Crear la configuración local a partir del ejemplo:

```powershell
Copy-Item .env.example .env
```

2. Levantar PostgreSQL, el API y la aplicación web en segundo plano:

```powershell
docker compose --env-file .env -f infrastructure/compose.yaml up -d --build
```

3. Comprobar el estado de los contenedores:

```powershell
docker compose --env-file .env -f infrastructure/compose.yaml ps
```

La aplicación queda disponible en [http://localhost:3000](http://localhost:3000), la API en [http://localhost:8080](http://localhost:8080), Swagger UI en [http://localhost:8080/docs](http://localhost:8080/docs) y PostgreSQL en el puerto `5432`.

El API aplica automáticamente todas las migraciones Goose pendientes al arrancar. Por defecto crea el esquema vacío: no carga juegos de muestra ni descarga el catálogo de IGDB silenciosamente. La base se conserva en el volumen Docker `playable-postgres` al detener o reconstruir los servicios.

Para seguir los logs durante el arranque:

```powershell
docker compose --env-file .env -f infrastructure/compose.yaml logs -f api web
```

Después de cambiar código, se pueden reconstruir los servicios con el mismo comando `up -d --build`. Si no hubo cambios de código, basta con:

```powershell
docker compose --env-file .env -f infrastructure/compose.yaml up -d
```

## Poblar la base de datos

Hay tres formas distintas de obtener un catálogo local. Para una prueba rápida se puede usar el seed ficticio; para desarrollo con juegos reales se puede consultar IGDB; y para copiar un catálogo ya revisado entre entornos se debe usar el artefacto JSON.

### Opción A: datos mínimos de desarrollo

En `.env`, cambiar:

```dotenv
SEED_DEVELOPMENT_DATA=true
```

Recrear el API para que ejecute el seed:

```powershell
docker compose --env-file .env -f infrastructure/compose.yaml up -d --force-recreate api
```

Este seed es idempotente y agrega un juego ficticio llamado `Echoes of Aster`, sus imágenes locales, plataformas y cuatro mecánicas confirmadas. Sirve para probar la interfaz sin credenciales externas. No genera miles de juegos ni simula recomendaciones Playable o Unplayable.

Se puede devolver `SEED_DEVELOPMENT_DATA=false` después de cargarlo; los datos ya insertados permanecerán en PostgreSQL.

### Opción B: catálogo real desde IGDB

Esta opción necesita credenciales de una aplicación de Twitch y acceso a Internet. La importación administrativa utiliza la API de IGDB mediante credenciales server-to-server. Cada instalación que necesite importar juegos debe:

1. Crear una cuenta de Twitch y activar la autenticación de dos factores.
2. Registrar una aplicación de tipo **Confidential** en el [Twitch Developer Console](https://dev.twitch.tv/console/apps).
3. Completar estas variables únicamente en el archivo local `.env`:

```dotenv
IGDB_CLIENT_ID=tu-client-id
IGDB_CLIENT_SECRET=tu-client-secret
```

El Client Secret es una contraseña: no debe enviarse por chat, incluirse en capturas, exponerse al navegador ni guardarse en Git. El archivo `.env` está ignorado por el repositorio; `.env.example` contiene solamente nombres de variables y valores seguros de ejemplo.

El API de Go será responsable de intercambiar estas credenciales por un token OAuth de aplicación, conservarlo solo del lado del servidor y renovarlo antes de que expire. El navegador y la aplicación Next.js nunca recibirán el Client Secret ni llamarán IGDB directamente. La ausencia de credenciales no impedirá consultar el catálogo local ni votar; únicamente deshabilitará las operaciones administrativas que dependan de IGDB.

La autenticación OAuth y el importador se ejecutan únicamente en el backend. Para hacer una carga pequeña de 100 juegos publicados:

```powershell
docker compose --env-file .env -f infrastructure/compose.yaml run --rm --entrypoint playable-catalog-bootstrap api -target 100 -publish
```

Para completar explícitamente el catálogo local hasta 5,000 juegos publicados, distribuidos entre recientes, clásicos y populares:

```powershell
docker compose --env-file .env -f infrastructure/compose.yaml run --rm --entrypoint playable-catalog-bootstrap api -target 5000 -publish
```

El comando no corre al iniciar la aplicación ni durante un despliegue. Es idempotente por ID de IGDB, continúa desde la cantidad existente hasta alcanzar el objetivo, registra por request los bytes recibidos y el crecimiento observado de PostgreSQL, y solo hace públicos los resultados cuando se incluye `-publish`.

Para revisar lanzamientos recientes todos los días, se configuran las opciones del worker en `.env` y se activa su perfil de Compose:

```dotenv
CATALOG_SYNC_LOOKBACK_DAYS=30
CATALOG_SYNC_LIMIT=1000
CATALOG_SYNC_HOUR_UTC=4
```

```powershell
docker compose --profile catalog-sync --env-file .env -f infrastructure/compose.yaml up -d catalog-sync-worker
docker compose --profile catalog-sync --env-file .env -f infrastructure/compose.yaml logs -f catalog-sync-worker
```

El worker corre una vez al iniciar y luego diariamente a la hora UTC configurada. Revisa como máximo una vez por día UTC, reintenta los fallos una hora después y guarda los juegos nuevos como `draft`. Nunca publica ni modifica un juego ya publicado. Un scheduler del hosting también puede invocar una sola ejecución pendiente con `playable-catalog-sync-worker -once`; `-force` queda reservado para repetir intencionalmente el mismo día.

Se puede comprobar la cantidad de juegos publicados con las credenciales predeterminadas de PostgreSQL:

```powershell
docker compose --env-file .env -f infrastructure/compose.yaml exec database psql -U playable -d playable -c "SELECT count(*) AS published_games FROM games WHERE catalog_status = 'published';"
```

Si se cambiaron `POSTGRES_USER` o `POSTGRES_DB` en `.env`, hay que sustituir `playable` en ese comando.

### Opción C: importar un catálogo JSON revisado

La metadata inicial de producción se transporta mediante un JSON versionado que incluye exclusivamente juegos publicados con procedencia, aliases, imágenes referenciadas, plataformas y sus relaciones. No contiene identidades, recomendaciones, propuestas, votos, tags comunitarios ni la auditoría operativa del bootstrap. Para generar el artefacto sin sobrescribir uno existente:

```powershell
New-Item -ItemType Directory -Force catalog-transfer
docker compose --env-file .env -f infrastructure/compose.yaml run --rm -v "${PWD}/catalog-transfer:/transfer" --entrypoint playable-catalog-export api -output /transfer/catalog-v1.json
```

En el entorno destino, primero se puede validar el archivo y todos sus conflictos sin conservar cambios; después se ejecuta la importación real:

```powershell
docker compose --env-file .env -f infrastructure/compose.yaml run --rm -v "${PWD}/catalog-transfer:/transfer" --entrypoint playable-catalog-import api -input /transfer/catalog-v1.json -dry-run
docker compose --env-file .env -f infrastructure/compose.yaml run --rm -v "${PWD}/catalog-transfer:/transfer" --entrypoint playable-catalog-import api -input /transfer/catalog-v1.json
```

La exportación usa un snapshot consistente y ordenado, muestra su SHA-256 y rechaza archivos mayores de 512 MiB, campos desconocidos o relaciones inválidas. La importación aplica migraciones, toma un bloqueo transaccional y es idempotente para el mismo artefacto; si encuentra metadata diferente bajo una clave existente, aborta todo sin sobrescribirla. No se copiará la base de desarrollo completa ni se volverá a descargar todo IGDB en cada despliegue. Después del bootstrap, las altas y actualizaciones se harán mediante sincronización incremental.

Para detener los servicios sin borrar la base de datos:

```powershell
docker compose --env-file .env -f infrastructure/compose.yaml down
```

Para eliminar completamente la base local y comenzar desde cero se debe borrar también el volumen. Este comando es destructivo y elimina todo el catálogo, identidades, recomendaciones, votos y propuestas locales:

```powershell
docker compose --env-file .env -f infrastructure/compose.yaml down --volumes
```

## Ejecutar las pruebas

Pruebas de la API:

```powershell
go test ./...
```

Pruebas, análisis y build de la aplicación web:

```powershell
cd apps/web
npm run test:run
npm run lint
npm run build
```

La prueba de navegador usa la instalación local de Brave y requiere que los servicios estén activos:

```powershell
cd apps/web
npm run test:e2e
```

Si Brave está instalado en otra ubicación, se puede indicar antes de ejecutar la prueba:

```powershell
$env:BRAVE_EXECUTABLE_PATH = "C:\ruta\a\brave.exe"
npm run test:e2e
```

## Licencia

Playable se publica bajo la [Licencia MIT](LICENSE). Cualquier persona puede estudiar, copiar, modificar y redistribuir su propia copia respetando sus condiciones. Solo los colaboradores autorizados pueden escribir en este repositorio.
