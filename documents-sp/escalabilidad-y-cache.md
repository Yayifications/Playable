# Escalabilidad, caché y capacidad

Playable debe crecer a partir de una arquitectura pequeña y medible. Para la primera etapa, el caché no requiere Redis ni una red de microservicios: PostgreSQL mantiene la metadata y los resultados calculados, mientras un almacenamiento de objetos y una CDN entregan imágenes. Las APIs de proveedores externos participan únicamente en trabajos de importación y sincronización; una visita nunca depende de IGDB, RAWG u otro proveedor.

Las cantidades y tamaños de este documento son supuestos iniciales de planificación, no capacidad garantizada. Se ajustarán con métricas reales de tráfico, latencia, almacenamiento y costo.

## Flujo de datos

```text
IGDB o RAWG
     |
     v
Worker de importación ---> PostgreSQL (metadata normalizada)
     |
     +-------------------> almacenamiento de objetos
                                    |
                                    v
                                   CDN
                                    |
Usuario ---> aplicación web ---> API de Playable ---> PostgreSQL
```

El worker controla credenciales, cuotas, reintentos, deduplicación y actualizaciones. La API pública lee los datos locales. Las imágenes se realmacenan y transforman solamente cuando los términos del proveedor y sus licencias lo permitan; de lo contrario, Playable conservará una referencia autorizada y un recurso local de respaldo.

## Servicios necesarios para la primera versión

| Servicio | Cantidad inicial | Responsabilidad |
| --- | ---: | --- |
| Aplicación web Next.js | 1 instancia | Páginas, navegación e interfaz interactiva |
| API Go | 1 instancia | Catálogo, recomendaciones, tags, búsqueda y administración |
| Worker Go | 1 instancia pequeña | Importaciones, sincronizaciones y procesamiento de imágenes |
| PostgreSQL | 1 instancia administrada | Metadata, participación, trabajos y resultados agregados |
| Almacenamiento de objetos | 1 bucket | Portadas, screenshots y tarjetas compartibles autorizadas |
| CDN | 1 distribución | Entrega y caché de imágenes y otros recursos públicos |
| Scheduler | 1 programación administrada | Iniciar sincronizaciones, mantenimiento y reintentos |

El worker puede ser el mismo binario Go que la API ejecutado con otro comando. El scheduler puede ser una función del proveedor de despliegue y no necesita una máquina dedicada. En desarrollo local bastan `web`, `api`, `worker` y `postgres`; MinIO puede simular el almacenamiento compatible con S3 cuando sea útil.

## Qué se considera caché

- **Metadata del catálogo:** filas normalizadas en PostgreSQL, con procedencia y fechas de actualización.
- **Respuestas de lectura:** encabezados HTTP y caché de CDN para contenido público que tolere una pequeña demora.
- **Imágenes:** variantes WebP o AVIF en almacenamiento de objetos, entregadas por CDN con URLs versionadas.
- **Rankings y veredictos:** resultados agregados guardados en PostgreSQL y recalculados al escribir o mediante trabajos breves.
- **Snapshots del proveedor:** respuestas relevantes para auditoría y reprocesamiento, solo si sus términos permiten conservarlas.

Redis no es necesario al inicio. PostgreSQL puede manejar trabajos persistidos, bloqueos para evitar importaciones duplicadas, agregados, búsqueda inicial y rate limiting básico. Redis se evaluará únicamente cuando varias instancias necesiten coordinación distribuida, las colas tengan alto volumen o las métricas demuestren que una consulta caliente no puede resolverse eficientemente con PostgreSQL y CDN.

## Estimación inicial de almacenamiento

Como supuesto conservador por juego:

| Contenido | Estimación por juego |
| --- | ---: |
| Metadata normalizada | 10 a 50 KB |
| Snapshot relevante del proveedor | 20 a 100 KB |
| Portada optimizada | 150 a 400 KB |
| Hasta cinco screenshots optimizados | 1 a 3 MB |
| Tarjetas sociales generadas | 200 a 600 KB |

El total orientativo es de **2 a 4 MB por juego** cuando se conservan imágenes. La metadata ocupa mucho menos que los screenshots y su transferencia.

| Catálogo | Imágenes y tarjetas | Metadata y snapshots |
| ---: | ---: | ---: |
| 10,000 juegos | 20 a 40 GB | Menos de 2 GB |
| 50,000 juegos | 100 a 200 GB | 3 a 8 GB |
| 100,000 juegos | 200 a 400 GB | 6 a 15 GB |

Estas cifras deben comprobarse con una muestra real antes de contratar capacidad. Se puede reducir el consumo limitando screenshots, generando tamaños derivados, deduplicando por hash y creando tarjetas sociales bajo demanda. La eliminación de originales solo será válida si no afecta la calidad necesaria, la auditoría ni las condiciones de la licencia.

## Cantidades por etapa

### Desarrollo y validación

- Una instancia de web, API y worker.
- Una instancia de PostgreSQL.
- Un bucket y una distribución CDN cuando comience el trabajo de imágenes.
- Backups diarios al manejar datos que no sean descartables.
- Sin Redis, réplica de lectura ni cola externa.

### Lanzamiento pequeño

Para cientos o pocos miles de usuarios diarios, el punto de partida propuesto es:

- Una o dos instancias web y una o dos instancias API.
- Un worker pequeño.
- PostgreSQL administrado con aproximadamente 2 CPU, 4 GB de memoria y 50 a 100 GB de disco inicial.
- Almacenamiento de objetos escalable, CDN, backups automáticos y monitoreo.

La segunda instancia aporta disponibilidad. No se agregará antes de que el proveedor, el riesgo de interrupción o las mediciones lo justifiquen.

### Crecimiento medido

Como referencia para decenas de miles de usuarios diarios, no como compromiso anticipado:

- Dos a cuatro instancias web y API con escalado horizontal.
- Dos o tres workers según el backlog y la duración de los trabajos.
- PostgreSQL con 4 a 8 CPU y 16 a 32 GB de memoria.
- Réplica de lectura únicamente si las lecturas lo justifican.
- Redis administrado o una cola externa únicamente ante una necesidad distribuida comprobada.

Las decisiones de escala se activarán por métricas: uso sostenido de CPU o memoria, latencia percentil 95, conexiones y consultas lentas de PostgreSQL, profundidad de la cola, errores, tasa de aciertos de CDN, almacenamiento y transferencia.

## Política inicial de frescura

| Contenido | Política inicial propuesta |
| --- | --- |
| Respuestas públicas de juegos | Caché de 5 a 15 minutos cuando no incluyan estado privado |
| Juegos sin lanzar | Sincronización diaria o cada pocos días |
| Juegos recientes | Sincronización cada 7 a 14 días |
| Juegos antiguos | Sincronización cada 30 a 90 días |
| Imágenes versionadas | De 30 días a 1 año |
| Voto Playable o Unplayable | Escritura inmediata en PostgreSQL |
| Veredicto comunitario | Actualización al votar o mediante agregación breve |

Las URLs de imágenes deben incluir versión o hash, por ejemplo `/games/1942/cover-v3.webp`. Así la CDN puede mantener una copia por mucho tiempo sin invalidaciones frecuentes. La política se ajustará según las condiciones del proveedor y la frecuencia real de cambios.

## Trabajo que conviene terminar antes de escalar

La infraestructura adicional no es el siguiente objetivo del producto. Antes de añadir Redis, réplicas, múltiples workers o automatización avanzada conviene completar:

1. Definir el modelo de identidad y la protección mínima contra abuso.
2. Implementar el veredicto comunitario compartible del siguiente vertical.
3. Construir búsqueda y filtros con PostgreSQL y medir sus consultas.
4. Hacer una prueba técnica de IGDB y RAWG y confirmar por escrito las condiciones de metadata e imágenes.
5. Diseñar el flujo administrativo de importación, preview, aprobación y deduplicación.
6. Seleccionar almacenamiento de objetos y despliegue solo cuando exista un flujo de imágenes para probar.
7. Añadir métricas, logs, alertas y backups antes de una publicación abierta.
8. Ejecutar una prueba de carga sencilla con objetivos explícitos antes de aumentar capacidad.

## Señales para incorporar infraestructura adicional

| Cambio posible | Señal que lo justifica |
| --- | --- |
| Segunda instancia web o API | Disponibilidad requerida o saturación sostenida |
| Más workers | La cola crece más rápido de lo que se procesa |
| Redis | Coordinación distribuida o consultas calientes medidas |
| Cola administrada | Volumen, reintentos o aislamiento que PostgreSQL ya no maneja cómodamente |
| Réplica de PostgreSQL | Lecturas comprobadas como cuello de botella después de optimizar índices y consultas |
| Motor de búsqueda separado | PostgreSQL no cumple objetivos medidos de relevancia o latencia |

Cada incorporación debe registrar el problema observado, la métrica que lo demuestra, el costo operativo y la forma de revertirla. Hasta entonces, el monolito modular, PostgreSQL, object storage y CDN son la ruta preferida.
