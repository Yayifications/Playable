# Administración de Playable

Este documento define el alcance acordado del administrador privado de Playable. Es una especificación de producto y seguridad; el panel todavía no está implementado.

## Propósito

Playable no tendrá cuentas, perfiles ni autenticación para participantes públicos. La administración existe exclusivamente como control de calidad y operación: revisar datos externos, publicar un catálogo confiable, resolver casos ambiguos, moderar contenido oculto y supervisar los procesos automáticos.

El administrador no convierte a Playable en un CMS general ni sustituye el consenso comunitario de mecánicas. Su alcance inicial debe ser pequeño, privado y auditable.

## Principios

- El acceso administrativo será independiente de la cookie de participación anónima.
- No existirá registro público ni una forma de convertir una identidad anónima en administrador.
- Ningún resultado de un proveedor o del worker se publicará automáticamente.
- Las acciones sensibles se ejecutarán en el API de Go y dentro de transacciones cuando afecten varias tablas.
- Cada cambio administrativo importante conservará actor, fecha, motivo y valores anterior y nuevo.
- El panel no mostrará ni intentará identificar a las personas detrás de cookies, direcciones IP o votos públicos.
- La primera versión favorecerá una sola función administrativa bien protegida antes que un sistema complejo de roles.

## Pantallas iniciales

### 1. Borradores pendientes

Una cola mostrará juegos creados manualmente o descubiertos por importaciones y por el worker diario. Permitirá filtrar por proveedor, fecha, trabajo de importación y estado, y destacará datos faltantes, coincidencias por identificador externo y posibles duplicados por nombre, fecha, plataformas o edición.

La cola no aparecerá en la aplicación pública y los registros `draft` no participarán en búsquedas, rankings ni recomendaciones.

### 2. Revisión de un juego

La vista de detalle presentará:

- Metadata normalizada: nombre, descripción, fecha, desarrollador, publisher y plataformas.
- Portada, screenshots, fuente, atribución y condiciones conocidas de uso.
- Snapshot original del proveedor y momento de recuperación.
- Advertencias de campos faltantes o inválidos.
- Posibles duplicados, ediciones, remakes, remasters, expansiones o DLC.
- Diferencias frente a un registro local cuando corresponda.

El administrador podrá:

- Corregir un borrador sin publicarlo.
- Aprobarlo y publicarlo mediante una operación transaccional.
- Rechazarlo indicando un motivo.
- Mantenerlo pendiente.
- Vincularlo como duplicado de otro juego sin fusionar automáticamente datos ambiguos.
- Clasificarlo como edición, remake, remaster, expansión o DLC cuando exista una política acordada para esos casos.

### 3. Importaciones y worker

Una vista operativa mostrará:

- Última ejecución, próxima ejecución y estado del worker.
- Candidatos recibidos, insertados, actualizados u omitidos.
- Requests, bytes, errores, reintentos y consumo de cuota disponible.
- Trabajos en curso, completados, fallidos o abandonados.
- Acción explícita para reintentar un trabajo fallido sin permitir dos ejecuciones concurrentes.

## Gestión del catálogo

El administrador podrá crear un juego manualmente y corregir metadata, plataformas, portada y galería. También podrá retirar un juego de la vista pública sin borrar de inmediato sus recomendaciones, votos, procedencia o historial. La eliminación permanente será excepcional, requerirá confirmación adicional y no formará parte del flujo normal inicial.

Actualizar un juego publicado desde un proveedor requerirá mostrar un diff y aprobarlo. El worker diario podrá refrescar borradores, pero nunca sobrescribirá ni degradará automáticamente un juego publicado.

La administración no agregará ni retirará silenciosamente mecánicas confirmadas para evadir las reglas de consenso. Las intervenciones sobre tags quedarán limitadas a moderación, restauración, rechazo y bloqueo de contenido problemático, con auditoría.

## Moderación

El panel incluirá una cola para propuestas de mecánicas ocultas por reportes. El administrador podrá:

- Restaurar una propuesta válida.
- Rechazarla y conservar el motivo.
- Bloquear el término cuando sea spoiler, inapropiado o una fuente repetida de abuso.
- Consultar los motivos y cantidades agregadas de reportes sin crear perfiles de participantes.

La lista de términos bloqueados se convertirá en una política moderable y auditable. Las decisiones administrativas no borrarán silenciosamente su historial.

## Auditoría

Las acciones administrativas conservarán como mínimo:

- Identidad administrativa autenticada.
- Tipo de acción y recurso afectado.
- Fecha y hora.
- Motivo cuando se rechace, retire, bloquee o fuerce una operación.
- Valores anterior y nuevo para cambios de metadata o estado.
- Proveedor, identificador externo y trabajo de importación relacionados.

El historial será append-only desde la aplicación normal. Las respuestas públicas nunca expondrán datos internos de auditoría.

## Autenticación y seguridad

La autenticación concreta sigue pendiente. La opción preferida es utilizar un proveedor externo confiable para una o pocas identidades administrativas, con MFA, sin registro abierto y sin implementar recuperación de contraseña propia.

Independientemente del proveedor, el panel deberá usar:

- Sesión segura, `HttpOnly`, `Secure` y con expiración limitada.
- Protección CSRF y validación estricta de origen.
- Autorización en cada endpoint administrativo, no solo ocultamiento de la interfaz.
- Rate limits, logs de eventos de seguridad y revocación de sesiones.
- MFA y secretos fuera del repositorio.
- Protección adicional en el edge cuando el proveedor de despliegue la permita.

Una URL secreta, un header compartido o la cookie anónima no serán mecanismos administrativos aceptables.

## Fuera del alcance inicial

- Cuentas o perfiles para el público.
- Un sistema general de roles y permisos configurables.
- Publicación automática desde IGDB u otro proveedor.
- Analítica de negocio completa o acceso directo a PostgreSQL desde el navegador.
- Edición arbitraria de recomendaciones o votos de participantes.
- Exposición de credenciales del proveedor al frontend.

## Orden de implementación recomendado

1. Elegir el mecanismo de autenticación administrativa y registrar la decisión en arquitectura.
2. Crear las tablas de identidad administrativa, auditoría, revisión y rechazo que resulten necesarias.
3. Proteger un espacio administrativo privado y sus endpoints.
4. Implementar la cola de borradores y el detalle para corregir, aprobar, rechazar o marcar duplicados.
5. Implementar la vista de trabajos, errores y reintentos del worker.
6. Implementar la cola de moderación de propuestas ocultas y términos bloqueados.
7. Añadir pruebas de autorización, concurrencia, auditoría y transiciones de estado antes de habilitar el panel en producción.

## Decisiones pendientes

- Proveedor y mecanismo exactos de autenticación administrativa.
- Si la primera versión admite una o varias identidades administrativas.
- Política final de imágenes, atribución y eliminación.
- Tratamiento definitivo de ediciones, remakes, remasters, expansiones y DLC.
- Reglas para retirar y volver a publicar juegos con participación existente.
- Retención y acceso al historial de auditoría.
