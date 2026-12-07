# Importación de juegos y fuentes externas

Playable necesita poblar y mantener su catálogo sin depender de que cada juego se escriba manualmente. La dirección propuesta es una importación administrada: una API externa aporta metadata e imágenes, el sistema normaliza y detecta duplicados, y un administrador revisa el resultado antes de publicarlo. Los participantes públicos no podrán crear, sugerir ni importar juegos; su contribución al catálogo se limita a las propuestas de tags en juegos existentes.

El proveedor definitivo no está decidido. La integración deberá permitir cambiar o combinar fuentes sin mezclar sus formatos con el modelo interno de Playable.

Investigación de límites y condiciones revisada el 3 de diciembre de 2026. Deberá repetirse antes de contratar o desplegar una integración.

## Formas de agregar juegos

El panel administrativo podrá ofrecer cuatro flujos:

1. **Creación manual:** formulario completo para juegos que no existan en una fuente externa.
2. **Importación asistida:** buscar un título en un proveedor, previsualizar sus datos y aprobar un juego.
3. **Importación masiva:** procesar una lista de identificadores externos, un archivo CSV o una búsqueda definida por el administrador.
4. **Actualización controlada:** consultar cambios de juegos ya vinculados y mostrar un diff antes de reemplazar datos locales.

Una futura sugerencia de la comunidad podrá crear una solicitud de revisión, pero no publicará automáticamente un juego.

## Flujo de importación

1. El administrador selecciona una fuente y busca juegos o entrega una lista.
2. El backend consulta la API con credenciales mantenidas fuera del navegador.
3. Se conserva una copia temporal de la respuesta y su procedencia.
4. Un adaptador transforma los campos externos al modelo interno.
5. El sistema busca duplicados mediante el identificador externo y coincidencias de nombre, fecha, plataforma y edición.
6. El panel muestra una previsualización, advertencias y diferencias con registros existentes.
7. El administrador aprueba, corrige o rechaza cada elemento.
8. La API guarda el juego, sus relaciones y la auditoría dentro de una transacción.
9. Las imágenes se descargan o referencian solamente según los términos y licencias de la fuente.

La importación masiva utilizará trabajos persistidos en PostgreSQL con estados como `pending`, `processing`, `needs_review`, `approved`, `rejected`, `failed` y `published`. No se necesita Redis ni otro sistema de colas para la primera versión.

## Normalización y duplicados

Cada proveedor tendrá un adaptador con operaciones equivalentes para buscar, obtener detalles, consultar imágenes y, cuando sea posible, detectar actualizaciones. El adaptador no escribirá directamente en las tablas principales.

La primera defensa contra duplicados será una restricción única por proveedor e identificador externo. También se buscarán coincidencias por:

- Nombre normalizado y nombres alternativos.
- Fecha o año de lanzamiento.
- Plataformas.
- Desarrollador y publisher.
- Tipo de versión, edición, remake o remaster.

Una coincidencia incierta quedará en revisión. El sistema no fusionará automáticamente ediciones o juegos con nombres similares.

## Procedencia de los datos

Playable conservará, como mínimo:

- Proveedor e identificador externo.
- URL de la fuente.
- Fecha de consulta y fecha de actualización informada por el proveedor.
- Campos importados y hash de la respuesta relevante.
- Atribución y condiciones conocidas de uso.
- Administrador que aprobó la importación.
- Historial de cambios y errores.

La procedencia permite actualizar datos, cumplir atribuciones, resolver conflictos y retirar contenido si cambia una licencia.

## Obtención de imágenes

Portadas y screenshots requieren una política más estricta que la metadata. Para cada imagen se guardarán la fuente, el identificador externo, la atribución, la URL original y las condiciones conocidas de uso.

Cuando el proveedor permita conservar archivos, el backend podrá descargarlos, validar MIME y extensión, limitar bytes y dimensiones, rechazar archivos peligrosos y crear variantes en el almacenamiento compatible con S3. Cuando no lo permita, Playable deberá usar la URL autorizada o solicitar una carga manual con derechos suficientes.

No se asumirá que una imagen encontrada en una API, Wikipedia o una página pública puede reutilizarse libremente. Cada archivo de Wikimedia Commons tiene su propia licencia; una imagen de Wikipedia bajo fair use no equivale a una imagen reutilizable.

## Fuentes candidatas

| Fuente | Utilidad posible | Condiciones y riesgos actuales |
| --- | --- | --- |
| [IGDB](https://api-docs.igdb.com/) | Metadata amplia, portadas, screenshots, plataformas, compañías y fechas | Requiere credenciales de aplicación de Twitch y consultas desde backend. Permite almacenar datos localmente y publica condiciones de atribución y asociación comercial que deben revisarse antes del lanzamiento. |
| [RAWG](https://rawg.io/apidocs) | Catálogo amplio, búsqueda, descripciones, fechas, plataformas, tags, publishers y screenshots | Requiere API key. Sus planes incluyen límites, atribución, backlinks y condiciones comerciales; deben confirmarse de nuevo al elegirlo. No permite redistribuir su base como producto independiente. |
| [Wikidata](https://www.wikidata.org/wiki/Help:Queries) y Wikimedia Commons | Identificadores abiertos y metadata complementaria; imágenes libres cuando el archivo lo permite | Wikidata publica datos estructurados bajo CC0, pero su cobertura de juegos es irregular. Commons exige respetar la licencia y atribución de cada archivo. |
| [Giant Bomb](https://giantbomb.com/api) | Históricamente ofrecía datos de juegos | Su documentación indica que las APIs de juegos no están disponibles actualmente, por lo que no debe ser dependencia inicial. |

IGDB parece el candidato inicial más directo para una prueba técnica porque permite cachear datos, ofrece imágenes y requiere una integración backend compatible con la arquitectura actual. RAWG deberá probarse en paralelo para comparar cobertura, calidad, costo y atribución. Esta es una hipótesis de evaluación, no una selección final.

## Límites y condiciones de IGDB

La documentación oficial vigente indica:

- Límite de **4 requests por segundo**; al superarlo responde `429 Too Many Requests`.
- Máximo de **8 requests abiertos simultáneamente**.
- Límite normal de hasta **500 registros por request**.
- Multi-Query permite agrupar hasta **10 consultas** en una request.
- Requiere una aplicación confidencial de Twitch y OAuth2 con `client_credentials`.
- El access token dura **60 días** y una aplicación puede tener hasta **25 tokens activos**. Playable deberá reutilizar y renovar un token compartido, no crear uno por request.
- No permite consultas directas desde el navegador por CORS y por el riesgo de exponer el token.
- Los webhooks pueden notificar altas, cambios y eliminaciones, lo que reduce polling.
- Los dumps CSV actualizados diariamente existen, pero son exclusivos para Data Partners.

IGDB autoriza guardar y cachear sus datos localmente y declara que prefiere que las aplicaciones sirvan su propia copia a los usuarios. También indica que los datos obtenidos pueden conservarse si termina una asociación. Para uso comercial solicita contactar su programa de partners y espera atribución visible.

La autorización para realmacenar y redistribuir portadas o screenshots deberá confirmarse expresamente durante el acuerdo. Que IGDB proporcione URLs y transformaciones de imagen no se tratará automáticamente como permiso ilimitado para copiar archivos.

## Límites y condiciones de RAWG

Las páginas oficiales publican estas cuotas:

| Plan | Requests mensuales | Promedio aproximado si se distribuye en 30 días |
| --- | ---: | ---: |
| Free | 20,000 | 667 por día o 28 por hora |
| Business | 50,000 | 1,667 por día o 69 por hora |
| Enterprise | 1,000,000 | 33,333 por día o 1,389 por hora |

El plan Business aparece publicado a **USD 149 por mes**. Cada request requiere una API key. RAWG no publica en las páginas revisadas un límite oficial por segundo, por lo que Playable deberá asumir que puede existir un límite adicional, usar concurrencia conservadora y manejar respuestas `429`.

RAWG exige atribución y backlinks en las páginas que utilizan sus datos o imágenes y prohíbe redistribuir o clonar su base. El endpoint de detalle incluye una fecha de actualización útil para sincronización incremental, mientras screenshots y otros recursos pueden requerir requests adicionales.

Existe una inconsistencia que impide elegir RAWG sin confirmación escrita: la página de planes describe Free como no comercial, pero los términos específicos de la API dicen que puede ser comercial dentro de 20,000 requests mensuales y mientras el proyecto no exceda 100,000 usuarios activos mensuales o 500,000 páginas vistas. Los términos generales del sitio también contienen restricciones más amplias. Antes de guardar metadata o imágenes de RAWG en Playable se solicitará confirmación escrita sobre:

- Uso comercial aplicable.
- Persistencia y duración permitida del caché.
- Rehosting y transformación de imágenes.
- Forma exacta de atribución y backlinks.
- Consecuencias de cancelar o cambiar de plan.

## Estrategia obligatoria de caché

Las visitas de usuarios nunca llamarán IGDB o RAWG. PostgreSQL será la fuente de lectura de Playable y las APIs externas solo participarán en importaciones o sincronizaciones controladas.

```text
IGDB o RAWG
     │
     ▼
Adaptador backend con límite de requests
     │
     ├── snapshot y procedencia
     ├── normalización y deduplicación
     └── revisión administrativa
              │
              ▼
      PostgreSQL y almacenamiento de imágenes
              │
              ▼
       API de Playable ──► usuarios
```

La implementación deberá incluir:

- Datos normalizados y timestamps `fetched_at`, `source_updated_at` y `next_refresh_at`.
- Snapshot JSON de la respuesta relevante para auditoría y reprocesamiento, sujeto a los términos del proveedor.
- Un único trabajo en vuelo por proveedor e identificador para evitar cache stampedes.
- Rate limiter central en la API, reintentos con backoff y jitter, respeto de `Retry-After` y circuit breaker.
- Contadores diarios y mensuales por proveedor con alertas antes de consumir la cuota.
- Importaciones en lotes, selección exclusiva de campos necesarios y uso de Multi-Query en IGDB cuando reduzca requests.
- Actualización prioritaria de juegos sin lanzar o recientemente publicados; los juegos antiguos podrán refrescarse con mucha menor frecuencia.
- Refresh manual desde el panel y webhooks de IGDB cuando sean apropiados.
- Respuesta desde datos locales aunque el proveedor esté caído o se agote la cuota.

Para IGDB se propone un límite interno inicial de **3 requests por segundo** y **4 simultáneos**, dejando margen bajo sus límites publicados. Para RAWG se impondrá además un presupuesto mensual interno menor que el plan contratado; por ejemplo, reservar parte de la cuota para operaciones manuales y detener sincronizaciones no esenciales antes de llegar al máximo.

Las imágenes usarán URLs versionadas y caché de larga duración únicamente cuando la licencia y el acuerdo lo permitan. Si no existe permiso de almacenamiento, se mantendrá la referencia autorizada y un placeholder local para fallos, sin convertir la carga de una página en una llamada a la API de metadata.

## Diseño técnico propuesto

El monolito modular añadirá un módulo de importación con:

- Adaptadores por proveedor.
- Casos de uso para búsqueda, preview, importación individual, lote y actualización.
- Tablas `external_game_sources`, `import_jobs`, `import_items` y registros de auditoría.
- Procesamiento idempotente con reintentos limitados y respeto de los rate limits del proveedor.
- Panel administrativo para revisar diferencias y errores.
- Allowlist de hosts externos para reducir riesgo de SSRF.
- Credenciales en variables de entorno o un gestor de secretos.

La API externa nunca será consultada directamente desde el navegador y sus credenciales nunca aparecerán en JavaScript público.

### Estado de la prueba IGDB

El adaptador IGDB y el comando de bootstrap ya están implementados. Autentican con credenciales de aplicación de Twitch, reutilizan el token hasta acercarse a su vencimiento, lo renuevan ante un `401` y limitan las consultas a tres por segundo. La carga aprobada completó 5,000 juegos publicados: 1,522 recientes desde 2023, 2,425 clásicos anteriores a 2016 y 1,053 del periodo intermedio. El catálogo contiene 10,710 nombres alternativos y 14,784 screenshots referenciados.

Los trabajos quedan registrados en `catalog_import_jobs`; `game_sources` conserva ID externo, URL, checksum, fecha y snapshot JSON. La ejecución es idempotente por `provider + external_id`, continúa hasta un objetivo total y la tabla `catalog_import_requests` conserva las mediciones de cada página externa. La publicación requiere la bandera explícita `--publish`; el comando `playable-catalog-bootstrap` no se ejecuta al iniciar la aplicación ni al desplegar.

El comando `playable-catalog-sync-worker` implementa la sincronización incremental de lanzamientos recientes. Por defecto revisa diariamente los últimos 30 días, hasta 1,000 candidatos, a las 04:00 UTC. Cada request se audita con el mismo esquema de métricas del bootstrap. Los nuevos resultados quedan como borradores invisibles para el público y los borradores ya conocidos pueden actualizarse idempotentemente. Si el ID de IGDB ya corresponde a un juego publicado, el worker lo omite sin alterar metadata ni estado. Un índice parcial evita dos sincronizaciones simultáneas; el worker no repite un trabajo completado el mismo día UTC, recupera trabajos abandonados y reintenta fallos transitorios una hora después.

Los comandos `playable-catalog-export` y `playable-catalog-import` transportan el catálogo aprobado a producción sin copiar la base completa. El JSON versión 1 contiene `games`, `game_sources`, `game_aliases`, `game_images`, las plataformas referenciadas y `game_platforms`. Solo selecciona juegos publicados que tengan procedencia. El archivo ordenado tiene SHA-256 reproducible y la importación ofrece `-dry-run`, valida el documento completo y rechaza conflictos de metadata dentro de una transacción. No incluye `users`, identidades, recomendaciones, tags comunitarios, propuestas, votos, reportes, `catalog_import_jobs` ni `catalog_import_requests`.

Aún faltan preview y aprobación administrativa, reintentos por elemento, presupuesto y alertas de cuota, almacenamiento propio de imágenes y confirmación final de sus condiciones de uso. La cola, las acciones de revisión y la auditoría acordadas se especifican en [administración de Playable](administracion.md).

## Prueba técnica antes de elegir proveedor

La evaluación de IGDB y RAWG deberá importar una muestra que incluya juegos recientes, antiguos, independientes, títulos con varias plataformas y juegos con ediciones similares. Se comparará:

- Cobertura y precisión de los campos que usa Playable.
- Calidad y disponibilidad de portadas y screenshots.
- Capacidad de distinguir ediciones, remakes y remasters.
- Facilidad para detectar actualizaciones.
- Límites, costo, atribución y derecho de almacenamiento.
- Latencia, estabilidad y experiencia de desarrollo.

La selección final se registrará en ambas arquitecturas y en `AGENTS.md` antes de construir una dependencia permanente.

Antes de decidir se solicitará confirmación escrita a ambos proveedores sobre uso comercial, atribución, persistencia de metadata e imágenes y límites que no aparezcan públicamente.
