# Configuración de Codex

Esta carpeta complementa, sin reemplazar, el gobierno existente en `CLAUDE.md` y `.claude/`.

- `config.toml`: mantiene escritura limitada al workspace y dirige todas las aprobaciones al usuario.
- `rules/project.rules`: bloquea operaciones que el usuario se reservó y solicita revisión para comandos ambiguos.
- `../AGENTS.md`: instrucciones persistentes que Codex carga antes de trabajar.
- `tasks/` y `reports/`: encargos e informes locales de cada sprint; están ignorados por git.

Codex solo carga la configuración y las reglas locales cuando el repositorio está marcado como confiable. Después de
modificar estos archivos debe iniciarse una sesión nueva para reconstruir la cadena de instrucciones.

Las reglas son defensa adicional, no sustituyen el criterio ni `AGENTS.md`: una ruta absoluta al ejecutable, una
herramienta diferente o una superficie externa podrían no coincidir con un prefijo. Ante cualquier duda se aplica la
restricción más conservadora y se entrega la acción al usuario.

No guardes aquí credenciales, claves privadas, tokens ni secretos de publicación.
