# Memorandum-tex — Instrucciones para Codex

Este archivo adapta a Codex el gobierno ya definido para el repositorio. No reemplaza ni duplica el contrato del
proyecto: antes de actuar, lee por completo `CLAUDE.md`. Para arquitectura, contrato, decisiones y deuda técnica, lee
los documentos que `CLAUDE.md` declara canónicos.

Si este archivo y `CLAUDE.md` discrepan, detén el trabajo y señala la discrepancia al usuario; no elijas una regla por
tu cuenta. Las instrucciones explícitas del usuario para la tarea actual pueden acotar el trabajo, pero no autorizan
acciones prohibidas de Git, publicación o borrado salvo que el propio usuario cambie por escrito este gobierno.

## Inicio obligatorio de cada tarea

1. Lee `CLAUDE.md` completo.
2. Confirma la rama y el estado del árbol con comandos de solo lectura.
3. Lee `docs/MAP.md` y únicamente las secciones del contrato o integración que afecten a la tarea.
4. Para plantillas o `shared/`, lee `.claude/skills/latex-template-author/SKILL.md` completo.
5. Para manifiestos, esquemas, paquetes, catálogo, fixtures o `tools/pkg/*`, lee
   `.claude/skills/template-contract/SKILL.md` completo.
6. Comprueba cambios existentes y preserva siempre el trabajo del usuario.

Para trabajo coordinado con Creative-Ink, aplica además `CLAUDE.md`, sección "Trabajo entre repositorios y sprints":
un solo escritor por repositorio, buzón de solo lectura, contrato congelado durante el sprint y auditoría al cierre.

La lectura y el análisis solicitados por el usuario autorizan inspección de solo lectura. Crear o modificar archivos
requiere que la solicitud incluya expresamente una implementación o cambio. No conviertas una revisión o diagnóstico
en una modificación.

## Autoridad reservada al usuario

Codex puede escribir código y documentación cuando el usuario lo solicite. Las decisiones de producto o arquitectura
no registradas, las aprobaciones y las siguientes operaciones pertenecen exclusivamente al usuario:

- borrar archivos o carpetas, incluso archivos generados;
- ejecutar `git add`, `git commit`, `git push`, `git tag`, integrar ramas o reescribir historia;
- crear, cambiar o borrar ramas;
- publicar Releases, GitHub Pages, paquetes, catálogos o versiones;
- ejecutar compiladores LaTeX, `tlmgr` o instalaciones de herramientas y dependencias;
- generar, mover o borrar claves privadas y configurar secretos;
- aceptar cambios incompatibles del contrato o resolver una decisión marcada como pendiente.

Cuando una de estas acciones sea necesaria, detente antes de ella y entrega al usuario la decisión requerida, el
impacto y los comandos exactos para que él los ejecute. Una aprobación para editar código no autoriza esas acciones.

## Cambios permitidos

- Trabaja solo dentro del alcance solicitado y conserva cambios ajenos o preexistentes.
- No borres, renombres ni muevas archivos sin una instrucción explícita y específica del usuario.
- Usa `apply_patch` para editar archivos manualmente.
- No añadas dependencias Go externas, Makefiles, scripts de construcción o `.latexmkrc`.
- No cambies una decisión registrada. Si falta una decisión que alteraría el resultado, pregunta antes de implementar.
- Todo cambio debe mantener sincronizada la Tríada: `CLAUDE.md`, `docs/MAP.md` y la skill del dominio.
- Un cambio de contrato actualiza en el mismo conjunto: especificación, esquema, tipos Go, fixtures, pruebas,
  `docs/integracion-creative-ink.md` y la tabla correspondiente del MAP.

## Verificación y ejecución

No ejecutes automáticamente compiladores, instaladores, publicación ni operaciones Git mutables. Las verificaciones Go
permitidas por `CLAUDE.md` también requieren autorización explícita del usuario antes de ejecutarse:

```text
cd tools && gofmt -l .
cd tools && go vet ./...
cd tools && GOOS=<os> go vet ./...
cd tools && go test -race ./...
cd tools && go build -o /tmp/<binario> ./...
cd tools && go run ./cmd/inkt validate ../templates
```

Antes de solicitar permiso, explica qué comando se propone, por qué es necesario, qué archivos podría generar y si
usa red. Después informa con precisión qué se ejecutó, qué no se pudo verificar y cualquier limitación del entorno.

## Convenciones del repositorio

- Comunicación, documentación, ids de plantilla y macros LaTeX: español.
- Identificadores Go y claves JSON: inglés.
- Go 1.22 y únicamente biblioteca estándar en `tools/`.
- Rutas de bundle y manifiesto con `path` y `/`; rutas del sistema con `path/filepath`.
- Sin `--shell-escape`, `.latexmkrc`, rutas que escapen de la plantilla, enlaces simbólicos ni nombres con espacios,
  acentos o colisiones por mayúsculas.
- Creative-Ink importa la librería; no dupliques validación, resolución de parámetros o extracción segura.
- Propuestas de commit: `<tipo>(<ámbito>): <qué cambia, en español>`, sin atribución a IA.

## Entrega

La respuesta final debe separar claramente:

1. cambios realizados;
2. verificaciones ejecutadas y no ejecutadas;
3. decisiones o riesgos pendientes;
4. comandos opcionales que solo el usuario debe ejecutar;
5. propuesta de commits coherentes, sin ejecutarlos, cuando corresponda.

## Reglas de revisión de código

- Señala como hallazgo cualquier cambio que contradiga el contrato v1 o las decisiones de `docs/MAP.md`.
- Señala validaciones de seguridad duplicadas fuera de `tools/pkg/*` o divergencias entre validación y extracción.
- Señala cualquier vía de ejecución de código descargado: `--shell-escape`, `.latexmkrc`, scripts, `\write18`,
  `minted` o externalización de TikZ.
- Señala cualquier operación que pueda sobrescribir destinos, escapar de ellos, seguir enlaces o aceptar colisiones por
  mayúsculas.
- No conviertas preferencias estilísticas en hallazgos si `gofmt`, el contrato o la documentación no las exigen.
