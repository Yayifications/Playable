# Progreso de Playable

Este archivo registra el estado real de implementación. La visión del producto vive en `README.md`, y las decisiones técnicas duraderas en los documentos de arquitectura.

Última actualización: 7 de diciembre de 2026.

## Estado actual

Playable tiene un catálogo local de 5,000 juegos reales importados desde IGDB, una página principal con autocomplete y cuatro tablas de actividad comunitaria, y una búsqueda avanzada que combina texto, fecha, plataforma, veredicto y tags incluidos o excluidos. La página de juego permite elegir **Playable** o **Unplayable**, conserva una única selección por identidad anónima, presenta el veredicto comunitario y genera tarjetas visuales para compartir.

La participación pública ya no requiere cuentas ni headers de desarrollo. El API asigna una identidad anónima opaca mediante una cookie firmada al realizar la primera escritura. Los participantes pueden proponer mecánicas, opinar sobre propuestas y mecánicas confirmadas, volver a neutral y reportar propuestas problemáticas. La carga IGDB inicial y el descubrimiento incremental diario ya funcionan; preview y aprobación administrativa continúan pendientes.

## Trabajo completado

### Proyecto y arquitectura

- [x] Next.js, React y TypeScript para la web; Go y Gin para el API; PostgreSQL, pgx, sqlc y Goose para persistencia.
- [x] Entorno local con Docker Compose y health checks en `http://localhost:8080/` y `/health`.
- [x] Documentación equivalente en español e inglés para arquitectura, importación y escalamiento/cache.
- [x] Alcance administrativo acordado y documentado en español e inglés: panel privado mínimo, cola de borradores, revisión, estado del worker, moderación, auditoría, seguridad y límites de privacidad. El panel todavía no está implementado.
- [x] README con puesta en marcha local paso a paso y tres rutas explícitas para poblar PostgreSQL: seed mínimo, bootstrap real desde IGDB o importación de un artefacto JSON revisado.
- [x] README público bilingüe con la presentación completa en inglés primero y español después.
- [x] Repositorio Git local inicializado sobre `main`, con archivos locales, dependencias, builds, resultados de pruebas y transferencias de catálogo excluidos; credenciales reales verificadas fuera del índice.
- [x] Repositorio público publicado en `Yayifications/Playable` bajo licencia MIT, con `main` como rama predeterminada y `Yayifications` como único colaborador con permisos de escritura.
- [x] Contrato OpenAPI para búsqueda de catálogo, juegos, recomendaciones, propuestas, votos y reportes.
- [x] Swagger UI disponible en `http://localhost:8080/docs` y contrato YAML embebido en `http://localhost:8080/openapi.yaml`.
- [x] Regla de enlazar este archivo al terminar trabajo de implementación registrada en `AGENTS.md`.

### Juego y recomendación binaria

- [x] Página adaptable con nombre, descripción, portada, screenshots, fecha de lanzamiento, desarrollador, publisher, plataformas y mecánicas confirmadas.
- [x] Selección **Playable** o **Unplayable**, reemplazable sin duplicar registros.
- [x] Veredicto comunitario binario sin estrellas, porcentajes ni notas numéricas.
- [x] Tarjetas cuadrada, vertical y Open Graph con logo, juego y veredicto; descarga, copia de enlace y Web Share API con fallback.
- [x] Portada y screenshots abren un visor ampliado y adaptable; permite recorrer cualquier cantidad de imágenes, cerrar con control, fondo o `Escape` y usar teclado. En móvil vertical u horizontal la imagen ocupa el área principal, la navegación se realiza únicamente con gestos horizontales y no se muestran botones anterior/siguiente.

### Catálogo real y búsqueda

- [x] Cliente IGDB server-to-server con token OAuth reutilizable, renovación anticipada y reintento con token nuevo ante `401`.
- [x] Bootstrap explícito, reanudable e idempotente por `IGDB + ID`, con objetivo total, segmentos recientes/clásicos/populares, límite interno de tres requests por segundo y publicación solo mediante `-publish`.
- [x] Procedencia, checksum, snapshot JSON, aliases y trabajos de importación auditables persistidos en PostgreSQL.
- [x] Métricas persistidas por request de IGDB: bytes de respuesta, juegos recibidos, insertados, actualizados u omitidos y crecimiento observado de PostgreSQL.
- [x] Carga local aprobada de 5,000 juegos reales, 10,710 nombres alternativos y 14,784 screenshots; incluye 1,522 juegos desde 2023, 2,425 anteriores a 2016 y 1,053 del periodo intermedio.
- [x] Regla de bootstrap de producción mediante exportación revisada solo de metadata: nunca copiar la base de desarrollo completa ni reconstruir el catálogo en cada despliegue.
- [x] Worker incremental diario para lanzamientos recientes de IGDB: ventana, límite y hora UTC configurables; ejecución idempotente por día, exclusión mutua, recuperación de trabajos abandonados y reintento horario después de errores.
- [x] Los resultados nuevos del worker quedan como `draft`; los borradores existentes pueden refrescarse, pero los juegos publicados se omiten sin modificar metadata ni estado.
- [x] Exportación/importación JSON reproducible de los 5,000 juegos publicados y su procedencia, con SHA-256 estable, validación estricta, `dry-run`, carga transaccional e idempotencia sin transportar participación pública.
- [x] Búsqueda por nombre/alias con hasta 24 resultados, coincidencia parcial mediante `pg_trgm`, debounce y autocomplete.
- [x] Búsqueda avanzada paginada por nombre, alias, descripción, desarrollador, publisher, rango de fecha, plataformas, veredicto y tags confirmados; permite exigir todos los tags seleccionados y excluir juegos que tengan cualquiera de los tags rechazados.
- [x] Acceso a la búsqueda avanzada presentado como un botón inequívoco en el encabezado, sin texto decorativo que pueda confundirse con otra acción.
- [x] La página principal comunica que no se necesita cuenta y muestra actividad reciente, Top 10 Playable, Top 10 Unplayable y los diez juegos con más interacciones del mes, con portada, enlace y veredicto binario.
- [x] Historial de interacciones de recomendación para rankings: registra selecciones nuevas y cambios reales, ignora repeticiones de la misma opción y calcula el mes calendario actual en UTC.
- [x] Detalles reales con portada, screenshots, fecha, plataformas, desarrolladores y publishers servidos desde la copia local de PostgreSQL.

### Identidad anónima y límites iniciales

- [x] Tabla `participation_identities` sin correo, alias, perfil, IP ni fingerprint.
- [x] Cookie `playable_identity` firmada, `HttpOnly`, `SameSite=Lax`, con duración de un año y renovación al participar; `Secure` se activa fuera del desarrollo HTTP local.
- [x] La cookie se conserva correctamente a través del proxy de Next.js hacia el API de Go.
- [x] Una recomendación por identidad y juego mediante restricción de PostgreSQL.
- [x] Límites iniciales en memoria de 10 recomendaciones y 10 acciones de tags por minuto, tanto por identidad como por la IP observada por el API.
- [x] Respuesta `429` con `Retry-After` al exceder el límite.
- [x] Cuerpos de escritura limitados a 64 KiB, incluida la lectura por streaming, con respuesta JSON `413` documentada en OpenAPI.
- [x] CORS restringido al origen web configurado; los orígenes distintos reciben `403` y los rechazos se registran sin guardar identidad ni IP en el evento.
- [x] Headers de seguridad en web y API: CSP, protección contra iframes, `nosniff`, políticas de referrer y permisos, más HSTS fuera del desarrollo local.
- [x] Timeouts HTTP de headers, lectura, escritura e inactividad, límite de headers y apagado ordenado del API.
- [x] El API rechaza configuraciones no seguras fuera de desarrollo: el secreto de identidad debe tener al menos 32 caracteres y `WEB_ORIGIN` debe ser un origen HTTPS sin ruta, query, fragmento ni credenciales.
- [x] Atribución opcional por país aproximado para recomendaciones y votos de tags: conserva solo el código de dos letras observado al cambiar realmente una selección, no guarda IP y deja como desconocidos los datos históricos o sin señal GeoIP válida.
- [x] Propagación interna protegida entre Next.js y Go mediante HMAC con marca de tiempo de cinco minutos; un país ausente, vencido o manipulado se descarta sin impedir la participación.
- [x] Historial geográfico de recomendaciones, propuestas y mecánicas confirmadas, incluidos cambios a neutral; repetir el mismo voto no crea un evento ni sobrescribe el país anterior.

### Consenso y moderación de mecánicas

- [x] Propuesta de una mecánica con apoyo inicial del autor.
- [x] Un voto por identidad y mecánica: aprobación, oposición o neutral; ambos lados se cuentan por separado y cambiar la opción reemplaza el voto anterior.
- [x] Confirmación automática cuando aprobaciones menos oposiciones es mayor que `5`; una diferencia exacta de `5` todavía permanece pendiente.
- [x] Los votos acumulados se transfieren al tag confirmado y continúan contando después de su aprobación.
- [x] Una propuesta pendiente sale del flujo si la oposición se vuelve mayoría; una mecánica confirmada se retira si sus oposiciones superan sus aprobaciones.
- [x] Las propuestas pendientes con 14 días sin confirmación se eliminan al consultar o proponer mecánicas para ese juego.
- [x] Cambio de voto, cálculo, confirmación y retirada protegidos mediante bloqueo transaccional.
- [x] Validación de 2–40 caracteres, máximo cinco palabras, letras o números Unicode, espacios y guiones.
- [x] Normalización de espacios, Unicode y equivalencia entre espacios y guiones para evitar duplicados obvios.
- [x] Rechazo de URLs, emojis y una lista inicial de términos inapropiados en el servidor.
- [x] Un reporte por identidad y propuesta con motivos `spoiler` o `inappropriate`.
- [x] Ocultamiento automático de una propuesta pendiente al recibir tres reportes únicos.
- [x] Interfaz sin puntajes públicos para apoyar, oponerse, volver a neutral y reportar.
- [x] Vista normal simplificada: solo muestra mecánicas confirmadas y un engranaje que abre el panel de gestión.
- [x] Panel compacto con un selector `sin voto`, `encaja` o `no encaja` para propuestas y mecánicas confirmadas.
- [x] Persistencia continua de un voto por identidad anónima, juego y mecánica, antes y después de la confirmación.

### Verificación realizada

- [x] Configuración de Docker Compose validada después de documentar el arranque, seed local y rutas de carga del catálogo.
- [x] `go test ./apps/api/...`.
- [x] Rutas de documentación verificadas con respuestas HTTP 200, tipos de contenido correctos y pruebas automatizadas.
- [x] Prueba de firma válida y rechazo de cookies anónimas manipuladas o malformadas.
- [x] Prueba HTTP de creación y renovación de la cookie: conserva la identidad y verifica `HttpOnly`, `Secure`, `SameSite=Lax`, `Max-Age`, ruta y expiración aproximada de un año.
- [x] Pruebas HTTP de headers de seguridad, CORS permitido/rechazado y límite de cuerpo con longitud conocida o streaming.
- [x] Pruebas de configuración para secreto corto, origen HTTP o con ruta en producción y compatibilidad con HTTP local en desarrollo.
- [x] Vitest: 5 archivos y 11 pruebas aprobadas, incluido el visor dinámico de imágenes, la desaparición inmediata de una mecánica retirada y dashboards sin puntajes numéricos.
- [x] Playwright con Brave: 7 flujos aprobados, incluidos autocomplete real, dashboard con cuatro rankings y veredicto mensual, buscador avanzado con URL reproducible, recomendación persistente, propuesta de mecánica, tarjeta compartible y galería móvil.
- [x] ESLint aprobado.
- [x] Build de producción de Next.js aprobado.
- [x] `go vet ./...`, `govulncheck` y `npm audit --omit=dev` aprobados sin vulnerabilidades alcanzables; `quic-go` se actualizó de `0.59.0` a `0.59.1` para corregir `GO-2026-5676`.
- [x] Configuración de Docker Compose revalidada con `docker compose config --quiet` después del endurecimiento.
- [x] Imágenes Docker de API y web reconstruidas correctamente con el endurecimiento; ambos contenedores ejecutan como usuario no privilegiado.
- [x] Stack reconstruido verificado por HTTP: API y web respondieron `200`, un origen no autorizado recibió `403`, los headers de seguridad aparecieron en ambos servicios y Next.js no expuso `X-Powered-By`.
- [x] Migración Goose 10 aplicada y worker verificado contra IGDB: revisó 25 candidatos de los últimos 30 días, insertó 24 borradores, omitió un duplicado, registró el trabajo y conservó los 5,000 juegos publicados.
- [x] Servicio `catalog-sync-worker` activo mediante el perfil `catalog-sync`; detectó la ejecución ya completada del día y programó la siguiente para el 8 de diciembre de 2026 a las 04:00 UTC.
- [x] Migraciones Goose aplicadas hasta la versión 11 en PostgreSQL local; la última se verificó además en una base temporal con ciclo completo `up`, `down`, `up`.
- [x] Respuesta real del API verificada con cuatro mecánicas confirmadas y el voto personal neutral; el flujo E2E persistió un voto contrario en `game_tag_votes`.
- [x] Flujo real por HTTP verificado: Next.js entrega la cookie, Go recupera la recomendación guardada y conserva el voto de la propuesta.
- [x] Margen estricto verificado en PostgreSQL: con diferencia `5` la propuesta siguió pendiente; con `6` quedó aplicada y transfirió sus seis votos.
- [x] Retirada verificada por HTTP con datos temporales: estados `confirmed`, `confirmed`, `removed` y eliminación de `game_tags` al pasar de dos aprobaciones a tres oposiciones.
- [x] Caducidad verificada con una propuesta temporal de 15 días: desapareció al cargar el juego.
- [x] Tres reportes únicos verificados dentro de una transacción revertida: la propuesta quedó `hidden`.
- [x] Configuración de Docker Compose validada después de añadir las variables opcionales de IGDB; ningún secreto real fue escrito en el repositorio.
- [x] API y proxy web verificados por HTTP: búsquedas de Zelda y Minecraft devolvieron juegos reales, la home respondió 200 y un detalle importado entregó imágenes y plataformas.
- [x] Bootstrap IGDB verificado contra la API real: 4,900 inserciones nuevas, 51 actualizaciones y 1,949 omisiones idempotentes en 15 requests; 26 MB recibidos y 31 MB de crecimiento observado, con promedio de 2,103 kB por request.
- [x] Catálogo final verificado directamente en PostgreSQL: 5,000 juegos IGDB publicados y base completa de 41 MB.
- [x] Reanudación verificada con una segunda ejecución al mismo objetivo: cero requests a IGDB y cero inserciones, actualizaciones u omisiones.
- [x] Calidad mínima verificada: ningún juego publicado quedó sin descripción, portada o plataforma; 52 conservan desarrollador desconocido y 65 publisher desconocido por ausencia del dato en IGDB.
- [x] API reconstruida y verificada por HTTP después de la carga: health 200 y búsqueda local de Zelda con resultados clásicos y recientes sin consultar IGDB.
- [x] Transferencia de catálogo verificada de extremo a extremo: 5,000 juegos, 14,784 imágenes, 129 plataformas referenciadas, 19,175 relaciones, 10,710 aliases y 5,000 fuentes se exportaron, pasaron `dry-run`, se importaron en PostgreSQL vacío y produjeron nuevamente el mismo SHA-256 `cab375b7fb9d440e4fed9b9077875fbdae16fe42b45504a3cf5548eabb82016f`.
- [x] Reimportación del mismo artefacto verificada sin duplicados; un conflicto deliberado fue rechazado sin sobrescribir el destino y todas las tablas de usuarios, identidades, recomendaciones, tags, propuestas, votos, reportes y auditoría de importación permanecieron vacías.
- [x] Filtros de tags incluidos/excluidos y eventos de recomendación verificados dentro de una transacción revertida contra PostgreSQL real; repetir Playable no creó otro evento y cambiar a Unplayable sí lo creó.
- [x] Atribución por país verificada en PostgreSQL real dentro de una transacción revertida para recomendaciones, votos de propuestas y mecánicas confirmadas: conservó el país original ante repeticiones y registró el nuevo país al cambiar o volver a neutral.
- [x] Firma geográfica válida, firma alterada y expiración verificadas con pruebas unitarias; `go test ./...`, ESLint, 5 archivos/11 pruebas Vitest y builds Docker de API/web aprobados con la migración 11.
- [x] Endpoints reales de filtros, dashboard y búsqueda combinada respondieron 200 sobre el catálogo de 5,000 juegos; `/` y `/search` respondieron 200 después del build y despliegue local.

## Trabajo pendiente prioritario

### Identidad y prevención de abuso

- [ ] Sustituir el limitador en memoria o coordinarlo cuando el API use varias instancias.
- [ ] Definir proxies de confianza para conservar la IP real en producción sin aceptar headers falsificados.
- [ ] Añadir CDN, WAF, mitigación DDoS, métricas y alertas antes de abrir el sitio públicamente.
- [ ] Integrar un desafío anti-bot selectivo con validación en servidor solo cuando existan señales sospechosas.
- [ ] Retirar en una migración posterior la tabla y columnas heredadas de `users`; ya no intervienen en la participación pública, pero se conservaron temporalmente para migrar datos de desarrollo sin pérdida.
- [ ] Configurar `EDGE_COUNTRY_HEADER` según el proveedor de despliegue y garantizar en el edge que el header se sobrescriba o elimine, sin permitir acceso público directo al API.
- [ ] Backburner deliberado: no implementar ni exponer consultas, endpoints, filtros o reportes geográficos hasta contar con datos suficientes y tomar una nueva decisión explícita sobre los umbrales mínimos de privacidad y calidad. El alcance futuro contempla Top 10 por país, consenso de tags y exclusión de países.

### Mecánicas y moderación

- [ ] Añadir un proceso periódico para garantizar la caducidad a los 14 días aunque un juego no reciba visitas ni nuevas propuestas.
- [ ] Añadir una prueba de concurrencia real con varias conexiones votando la misma propuesta.
- [ ] Añadir paginación cuando la cantidad de propuestas pendientes pueda crecer.

### Catálogo e importación administrativa

- [x] Variables `IGDB_CLIENT_ID` e `IGDB_CLIENT_SECRET` preparadas para el API en `.env.example` y Docker Compose, con configuración segura documentada en el README.
- [ ] Elegir e implementar autenticación administrativa separada, con MFA, sesiones revocables y autorización en cada endpoint.
- [ ] Implementar las tres pantallas iniciales acordadas: borradores pendientes, revisión de juego y estado de importaciones/worker.
- [ ] Implementar creación manual, preview, corrección, deduplicación, rechazo y aprobación transaccional del catálogo con auditoría.
- [ ] Implementar la cola administrativa de propuestas ocultas, restauración/rechazo y política auditable de términos bloqueados.
- [x] Implementar el intercambio server-to-server de credenciales IGDB por un token OAuth, su reutilización y renovación automática.
- [ ] Añadir reintentos por elemento, presupuesto de cuota y alertas para complementar el worker incremental diario.
- [x] Crear una exportación/importación reproducible que transporte a producción únicamente tablas y relaciones de metadata del catálogo.
- [ ] Confirmar por escrito atribución y derechos de rehosting de imágenes antes de copiar archivos a almacenamiento propio o lanzar públicamente.
- [x] Mantener IGDB fuera del camino de lectura público y servir metadata desde PostgreSQL.

### Descubrimiento y operación

- [x] Búsqueda inicial y autocomplete por nombre y nombres alternativos.
- [x] Ampliar búsqueda a descripción, fecha, plataforma, veredicto, mecánicas, desarrollador y publisher.
- [x] Dashboard, Top 10 Playable, Top 10 Unplayable, actividad reciente y Top 10 por interacciones del mes.
- [ ] Elegir almacenamiento S3, despliegue, backups, restauración, observabilidad y CI con GitHub Actions.
- [ ] Definir invalidación de cache para tarjetas compartibles cuando cambia el veredicto.
- [ ] Definir si vuelve la etiqueta visual `Community Pick` y, antes de mostrarla, acordar el mínimo de votos Playable, el margen frente a Unplayable y la estabilidad temporal requerida. Actualmente no se muestra.

## Siguiente paso recomendado

Elegir el proveedor y mecanismo de autenticación administrativa. Después, implementar el primer vertical privado: proteger endpoints, listar los borradores creados por el worker y permitir revisar, corregir, rechazar o aprobar un juego con auditoría.
